# Media Monitor — Scraper Service Design

## Overview

A media monitoring system targeting Indonesia's top 100+ online news outlets. Built in Go, deployed on a VPS, with PostgreSQL as the sole database — split into two tables: `articles` for metadata and `article_contents` for full text and future AI results.

The system is split into two binaries in one monorepo:

- **scraper** — discovers article titles and links via RSS, API, or HTML scraping
- **fetcher** — consumes the discovery queue, fetches full article content

This document covers the scraper service (stage 1). The fetcher is architecturally defined here for coherence but implemented later.

---

## Philosophy

**The core is a thin orchestrator. Plugins own everything.**

Each news site is fundamentally different — different structure, different ingestion method, different rate limits, different rendering requirements. Any attempt to abstract ingestion into a shared driver creates a leaky abstraction that fights you every time a site changes or a new site doesn't fit the mold.

Instead:

- The core handles scheduling, worker pooling, deduplication, storage, and failure tracking
- Plugins own 100% of fetch and parse logic — they pick their own tools (GoFeed, Colly, chromedp, raw `net/http`)
- The only contract between core and plugin is the `Plugin` interface

This means adding a new site is adding one Go package under `/internal/plugins/`, registering it in `main.go`, and never touching the core.

---

## Tech Stack

| Concern       | Choice              | Notes                                                         |
| ------------- | ------------------- | ------------------------------------------------------------- |
| Language      | Go                  | Single binary, low overhead, great concurrency primitives     |
| HTML scraping | Colly               | Simple sites, listing pages                                   |
| RSS/Atom      | GoFeed              | Native feed parsing                                           |
| JS rendering  | chromedp            | JS-heavy sites (Kompas, etc.) — expensive, use sparingly      |
| Scheduling    | robfig/cron         | One cron entry per plugin                                     |
| Database      | PostgreSQL          | All data — metadata, content, scrape logs, future AI results  |
| Queue         | Redis Streams       | Decouples scraper → fetcher; reused for AI queuing in stage 3 |
| Proxies       | Optional per-plugin | Designed in, not required at launch                           |

---

## Monorepo Structure

```
/
├── cmd/
│   ├── scraper/
│   │   └── main.go             # registers plugins, starts scheduler
│   └── fetcher/
│       └── main.go             # reads pending queue, fetches content
│
├── internal/
│   ├── plugin/
│   │   ├── plugin.go           # Plugin interface + Article/Source types
│   │   └── registry.go         # global plugin registry
│   │
│   ├── core/
│   │   ├── scheduler.go        # cron runner, dispatches jobs to worker pool
│   │   ├── worker.go           # semaphore-based goroutine pool
│   │   ├── browser.go          # shared chromedp pool (max 5 concurrent)
│   │   ├── http.go             # shared http.Transport, http.Client, GoFeed parser
│   │   ├── pipeline.go         # dedup + upsert + log after scrape
│   │   └── proxy.go            # proxy pool/rotator (optional, opt-in per plugin)
│   │
│   ├── storage/
│   │   ├── storage.go          # Repository interface
│   │   ├── postgres.go         # PostgreSQL implementation (articles + contents)
│   │   └── redis.go            # Redis Streams queue (publish by scraper, consumed by fetcher)
│   │
│   └── plugins/                # one package per source or media network
│       ├── kompas/
│       │   └── plugin.go
│       ├── detik/              # media network — one package, multiple plugins
│       │   ├── plugin.go       # shared base struct + common parsing helpers
│       │   ├── detiknews.go
│       │   ├── detikfinance.go
│       │   └── detikoto.go
│       ├── tempo/
│       │   └── plugin.go
│       ├── antara/
│       │   └── plugin.go
│       └── .../
│
├── migrations/
│   ├── 001_create_articles.sql
│   ├── 002_create_article_contents.sql
│   └── 003_create_scrape_logs.sql
│
├── config/
│   └── config.yaml
│
├── go.mod
├── go.sum
└── SCRAPER_DESIGN.md           # this file
```

---

## Plugin Interface

Every plugin must implement this interface. Nothing more is enforced by the core.

```go
// internal/plugin/plugin.go

package plugin

import (
    "context"
    "time"
)

// Article is the normalized output of every plugin's Scrape() call.
// Only Title and URL are required. All other fields are best-effort.
type Article struct {
    URL         string
    Title       string
    Author      string
    PublishedAt time.Time
    Metadata    map[string]any // arbitrary plugin-specific data, stored as JSONB
}

// Plugin is the only contract between the core and a source implementation.
// Each plugin is responsible for its own fetch strategy and parsing logic.
type Plugin interface {
    // Name returns a unique, stable identifier for this source.
    // Used as the primary key for scrape_logs and as the source column in articles.
    // Convention: lowercase, no spaces, e.g. "kompas", "detik", "cnn_indonesia"
    Name() string

    // Schedule returns a cron expression defining how often this plugin runs.
    // Each plugin sets its own cadence based on how frequently the source publishes.
    // Example: "*/15 * * * *" (every 15 minutes)
    Schedule() string

    // Scrape performs the full fetch and parse cycle for this source.
    // It returns a slice of discovered articles (title + link minimum).
    // The core handles deduplication and storage — Scrape() should not.
    // On partial failure (some articles retrieved, some failed), return what
    // you have plus a non-nil error. The core will log it as 'partial'.
    Scrape(ctx context.Context) ([]Article, error)

    // FetchContent fetches and returns the cleaned text content of a single
    // article URL. Used by the fetcher binary. Plugins that don't yet support
    // content fetching can return ("", ErrNotImplemented).
    FetchContent(ctx context.Context, url string) (string, error)
}

// ErrNotImplemented is returned by FetchContent on plugins that don't support it yet.
var ErrNotImplemented = errors.New("FetchContent not implemented for this source")
```

### Plugin Registry

Plugins self-register via an `init()` call. The registry is a global map read by the scheduler at startup.

```go
// internal/plugin/registry.go

package plugin

import "sync"

var (
    mu       sync.RWMutex
    registry = make(map[string]Plugin)
)

func Register(p Plugin) {
    mu.Lock()
    defer mu.Unlock()
    registry[p.Name()] = p
}

func All() []Plugin {
    mu.RLock()
    defer mu.RUnlock()
    out := make([]Plugin, 0, len(registry))
    for _, p := range registry {
        out = append(out, p)
    }
    return out
}
```

```go
// internal/plugins/antara/plugin.go — example RSS plugin

package antara

import (
    "context"
    "mediamonitor/internal/plugin"
    "github.com/mmcdole/gofeed"
)

func init() {
    plugin.Register(&Antara{})
}

type Antara struct{}

func (a *Antara) Name()     string { return "antara" }
func (a *Antara) Schedule() string { return "*/10 * * * *" }

func (a *Antara) Scrape(ctx context.Context) ([]plugin.Article, error) {
    fp := gofeed.NewParser()
    feed, err := fp.ParseURLWithContext("https://www.antaranews.com/rss/terkini.xml", ctx)
    if err != nil {
        return nil, err
    }
    articles := make([]plugin.Article, 0, len(feed.Items))
    for _, item := range feed.Items {
        articles = append(articles, plugin.Article{
            URL:         item.Link,
            Title:       item.Title,
            Author:      firstAuthor(item),
            PublishedAt: *item.PublishedParsed,
        })
    }
    return articles, nil
}

func (a *Antara) FetchContent(ctx context.Context, url string) (string, error) {
    return "", plugin.ErrNotImplemented
}
```

---

## Core Components

### Scheduler

```go
// internal/core/scheduler.go

// On startup, iterates all registered plugins and adds one cron job each.
// Each job acquires a worker slot before calling plugin.Scrape().
// This prevents all 100 plugins from firing simultaneously.

func Start(plugins []plugin.Plugin, pool *WorkerPool) {
    c := cron.New()
    for _, p := range plugins {
        p := p // capture
        c.AddFunc(p.Schedule(), func() {
            pool.Submit(func(ctx context.Context) {
                run(ctx, p)
            })
        })
    }
    c.Start()
}
```

### Worker Pool

Two separate semaphore pools:

```go
// internal/core/worker.go

type WorkerPool struct {
    general chan struct{} // max 20 concurrent goroutines
    browser chan struct{} // max 5 concurrent chromedp instances
}

func NewPool() *WorkerPool {
    return &WorkerPool{
        general: make(chan struct{}, 20),
        browser: make(chan struct{}, 5),
    }
}
```

Plugins that use chromedp acquire both slots. Plugins using Colly or GoFeed acquire only the general slot.

### Pipeline (post-scrape)

After `Scrape()` returns, the core does:

1. **Normalize URLs** — strip UTM params, tracking fragments, trailing slashes
2. **Deduplicate** — SHA-256 hash the normalized URL, check against `url_hash` index
3. **Bulk insert** — `INSERT ... ON CONFLICT (url_hash) DO NOTHING`
4. **Write scrape log** — status, count found, count new, any error message

```go
// internal/core/pipeline.go

func run(ctx context.Context, p plugin.Plugin) {
    log := &scrapeLog{Source: p.Name(), StartedAt: time.Now()}

    articles, err := p.Scrape(ctx)

    log.ArticlesFound = len(articles)
    log.Status = resolveStatus(articles, err)
    log.ErrorMsg = errString(err)

    newCount, storeErr := storage.BulkUpsert(ctx, p.Name(), articles)
    if storeErr != nil {
        log.Status = "failed"
        log.ErrorMsg = storeErr.Error()
    }

    log.ArticlesNew = newCount
    log.FinishedAt = time.Now()
    storage.WriteLog(ctx, log)
}
```

### Circuit Breaker

Tracked per source in memory (reset on restart) and in `scrape_logs`:

- 5 consecutive `status = 'failed'` → source is skipped for the next N cycles
- Logged clearly so the dashboard (stage 2) can surface dead sources
- No automated re-enable — manual config flag or restart

### Proxy Pool (opt-in)

```go
// internal/core/proxy.go

type ProxyPool struct {
    proxies []string
    mu      sync.Mutex
    idx     int
}

func (p *ProxyPool) Next() string {
    p.mu.Lock()
    defer p.mu.Unlock()
    proxy := p.proxies[p.idx%len(p.proxies)]
    p.idx++
    return proxy
}
```

Plugins opt in by calling `core.Proxies.Next()` inside their `Scrape()` implementation. The pool is nil if no proxies are configured — plugins should nil-check and fall back to direct requests. Do not invest in a proxy provider at launch; instrument `scrape_logs` for 429/403 errors per source first.

### Shared HTTP Transport and Feed Parser

GoFeed and Colly are **not** instantiated per-scrape. Rationale:

- **GoFeed** (`gofeed.Parser`) is stateless and concurrent-safe. One singleton shared across all RSS plugins means one shared `http.Transport`, which enables TCP connection reuse across plugins hitting the same hosting infrastructure. Each plugin instantiating its own parser would create isolated transport pools with no reuse.
- **Colly** (`colly.Collector`) is **not** concurrent-safe — it holds mutable per-scrape state (visited URLs, callbacks, limits). Each plugin must own its own `Collector`. However, all collectors share the same underlying `http.Transport` via `colly.WithTransport(...)`, so connection reuse still applies.
- **chromedp** is unaffected — it does not use `http.Transport`.

```go
// internal/core/http.go

package core

import (
    "net/http"
    "time"
    "github.com/mmcdole/gofeed"
)

// SharedTransport is the single http.Transport used across all plugins.
// Colly collectors and the GoFeed parser both reference this, enabling
// TCP connection reuse across concurrent scrape runs.
var SharedTransport = &http.Transport{
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
}

// SharedClient is a base http.Client wrapping the shared transport.
// Use directly for raw net/http calls in plugins.
var SharedClient = &http.Client{
    Transport: SharedTransport,
    Timeout:   30 * time.Second,
}

// FeedParser is the singleton GoFeed parser used by all RSS plugins.
// Concurrent-safe — call ParseURLWithContext directly.
var FeedParser = gofeed.NewParser()

func init() {
    FeedParser.Client = SharedClient
}
```

**RSS plugin usage:**

```go
// plugin calls the singleton directly — no instantiation
feed, err := core.FeedParser.ParseURLWithContext(url, ctx)
```

**Colly plugin usage:**

```go
// plugin owns its Collector but delegates transport to the shared pool
c := colly.NewCollector(
    colly.UserAgent("Mozilla/5.0 ..."),
    colly.WithTransport(core.SharedTransport),
)
```

---

## Database Schema

All data lives in PostgreSQL. Two core tables with a clean 1-to-1 relationship: `articles` (written by the scraper) and `article_contents` (written by the fetcher). They are separate to enforce the boundary between the two services and allow each to operate independently on their own table.

### articles — written by the scraper

```sql
-- migrations/001_create_articles.sql

CREATE TABLE articles (
    id                  BIGSERIAL    PRIMARY KEY,
    source              VARCHAR(100) NOT NULL,
    url                 TEXT         NOT NULL,
    url_hash            CHAR(64)     NOT NULL,       -- SHA-256 of normalized URL
    title               TEXT         NOT NULL,
    author              TEXT,
    published_at        TIMESTAMPTZ,
    scraped_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    content_status      VARCHAR(20)  NOT NULL DEFAULT 'pending',
    -- values: 'pending', 'processing', 'done', 'failed'
    content_fetched_at  TIMESTAMPTZ,                 -- filled by fetcher on completion
    metadata            JSONB                        -- plugin-specific extras
);

CREATE UNIQUE INDEX idx_articles_url_hash      ON articles(url_hash);
CREATE INDEX        idx_articles_source        ON articles(source);
CREATE INDEX        idx_articles_published_at  ON articles(published_at DESC);

-- partial index for the fetcher queue — only indexes rows that need work
CREATE INDEX        idx_articles_content_queue ON articles(scraped_at ASC)
    WHERE content_status = 'pending';
```

The scraper never touches `article_contents`. The fetcher never touches `articles` except to read the queue and update `content_status` + `content_fetched_at`.

### article_contents — written by the fetcher

```sql
-- migrations/002_create_article_contents.sql

CREATE TABLE article_contents (
    id           BIGSERIAL PRIMARY KEY,
    article_id   BIGINT      NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    content      TEXT        NOT NULL,               -- cleaned plain text, no HTML
    fetched_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- AI stage columns — null until stage 3, populated in-place
    keywords     TEXT[],
    sentiment    VARCHAR(20),                        -- e.g. 'positive', 'negative', 'neutral'
    summary      TEXT,
    ai_metadata  JSONB,                              -- catch-all for any other AI outputs

    -- full-text search index across title (from articles) + content
    -- populated via trigger so it stays in sync automatically
    search_vector TSVECTOR
);

CREATE UNIQUE INDEX idx_article_contents_article_id ON article_contents(article_id);
CREATE INDEX        idx_article_contents_fetched_at ON article_contents(fetched_at DESC);
CREATE INDEX        idx_article_contents_fts        ON article_contents USING GIN(search_vector);
```

#### Search Vector Trigger

The `search_vector` is kept current by a trigger that fires on insert or update. It combines the article title (fetched from the parent row) with the content body so a single index covers both.

```sql
CREATE OR REPLACE FUNCTION update_search_vector() RETURNS trigger AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('indonesian', coalesce(
            (SELECT title FROM articles WHERE id = NEW.article_id), ''
        )), 'A') ||
        setweight(to_tsvector('indonesian', coalesce(NEW.content, '')), 'B');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_article_contents_search_vector
    BEFORE INSERT OR UPDATE ON article_contents
    FOR EACH ROW EXECUTE FUNCTION update_search_vector();
```

Title is weighted `A` (higher relevance), body weighted `B`. A search for a keyword that appears in the title ranks above one that only appears in the body.

#### Search Query

```sql
SELECT
    a.id, a.source, a.title, a.author, a.url, a.published_at,
    ac.summary, ac.sentiment,
    ts_rank(ac.search_vector, query) AS rank
FROM article_contents ac
JOIN articles a ON a.id = ac.article_id,
     plainto_tsquery('indonesian', 'prabowo ekonomi') query
WHERE ac.search_vector @@ query
ORDER BY rank DESC, a.published_at DESC
LIMIT 20;
```

### scrape_logs — written by the scraper

```sql
-- migrations/003_create_scrape_logs.sql

CREATE TABLE scrape_logs (
    id             BIGSERIAL    PRIMARY KEY,
    source         VARCHAR(100) NOT NULL,
    started_at     TIMESTAMPTZ  NOT NULL,
    finished_at    TIMESTAMPTZ,
    status         VARCHAR(20)  NOT NULL,    -- 'success', 'partial', 'failed', 'circuit_open'
    articles_found INT          DEFAULT 0,
    articles_new   INT          DEFAULT 0,
    error_msg      TEXT
);

CREATE INDEX idx_scrape_logs_source ON scrape_logs(source, started_at DESC);
```

### Fetcher Queue Mechanism — Redis Streams

Redis Streams is used as the queue between the scraper and fetcher. Chosen over a plain Redis list because Streams support consumer groups (multiple fetcher workers without duplicate processing), message acknowledgment, and message replay on failure — which also makes it directly reusable for the stage 3 AI queuing pipeline without introducing a second queue system.

**Stream key:** `mediamonitor:fetch_queue`

**Scraper side** — after a new article is inserted into PostgreSQL, it publishes to the stream:

```go
// internal/storage/redis.go

package storage

import (
    "context"
    "strconv"
    "github.com/redis/go-redis/v9"
)

type RedisQueue struct {
    client     *redis.Client
    streamKey  string
}

func NewRedisQueue(addr string) *RedisQueue {
    return &RedisQueue{
        client:    redis.NewClient(&redis.Options{Addr: addr}),
        streamKey: "mediamonitor:fetch_queue",
    }
}

// Publish adds a newly discovered article to the fetch queue.
// Called by the scraper pipeline for each net-new article after dedup.
func (q *RedisQueue) Publish(ctx context.Context, articleID int64, source, url string) error {
    return q.client.XAdd(ctx, &redis.XAddArgs{
        Stream: q.streamKey,
        Values: map[string]any{
            "article_id": strconv.FormatInt(articleID, 10),
            "source":     source,
            "url":        url,
        },
    }).Err()
}
```

**Fetcher side** — reads from a consumer group so multiple workers share the load without duplication:

```go
// Fetcher creates the consumer group once on startup (idempotent):
// XGROUP CREATE mediamonitor:fetch_queue fetcher_group $ MKSTREAM

// Each fetcher worker reads a batch:
msgs, _ := q.client.XReadGroup(ctx, &redis.XReadGroupArgs{
    Group:    "fetcher_group",
    Consumer: workerID,        // e.g. "fetcher-1", "fetcher-2"
    Streams:  []string{q.streamKey, ">"},
    Count:    10,
    Block:    5 * time.Second, // long-poll; returns when messages arrive
}).Result()

// After successfully processing each message:
q.client.XAck(ctx, q.streamKey, "fetcher_group", msg.ID)
```

Unacknowledged messages (fetcher crashed mid-process) are reclaimed via `XAUTOCLAIM` on startup — any message pending for more than a configurable timeout gets re-queued to an available worker.

**`content_status` is kept on the `articles` table** for observability only — the dashboard needs to show how many articles are pending/done/failed per source. Redis drives the actual processing; PostgreSQL reflects the outcome.

Flow per new article:

1. Scraper inserts to `articles` with `content_status = 'pending'`
2. Scraper publishes `{article_id, source, url}` to Redis Stream
3. Fetcher worker reads message, sets `content_status = 'processing'`
4. Fetcher fetches content, inserts to `article_contents`, sets `content_status = 'done'`
5. Fetcher ACKs the Redis message
6. On failure: sets `content_status = 'failed'`, does not ACK — message is reclaimed and retried

**Stage 3 reuse:** the AI pipeline adds a second consumer group (`ai_group`) on the same stream, or a new stream (`mediamonitor:ai_queue`) fed by the fetcher after content is stored. Same Redis infrastructure, no new tooling.

### Storage Summary

| Store                              | Written by | Read by                                            |
| ---------------------------------- | ---------- | -------------------------------------------------- |
| `articles` (PG)                    | scraper    | fetcher (status updates), API (search entry point) |
| `article_contents` (PG)            | fetcher    | API (content + search)                             |
| `scrape_logs` (PG)                 | scraper    | dashboard (source health)                          |
| `mediamonitor:fetch_queue` (Redis) | scraper    | fetcher workers                                    |

---

## Deduplication

URL-based, not content-based. Rationale: articles are edited after publish (corrections, updates). Content hashing would re-insert them as new records. The URL is the canonical identity.

Normalization before hashing:

1. Lowercase entire URL
2. Strip tracking/UTM params: `utm_source`, `utm_medium`, `utm_campaign`, `utm_content`, `utm_term`, `ref`, `_ga`, `fbclid`, `gclid`
3. Strip URL fragment (`#section`)
4. Strip trailing slash
5. SHA-256 the result → store as `url_hash`

Article updates (title/content change at same URL) are **ignored** — the existing record is kept. This is a deliberate decision; revisit if editorial correction tracking becomes a requirement.

---

## Failure Handling

Per scrape run:

- **3 retries** with exponential backoff: 5s → 25s → 125s
- On exhaustion: write `status = 'failed'` to `scrape_logs`, release worker slot, continue
- **Circuit breaker**: 5 consecutive failed runs → source auto-skipped, `status = 'circuit_open'` logged
- Re-enable by restarting the service or a manual config flag (to be added in config.yaml)

No external alerting at stage 1. The `scrape_logs` table is the audit trail. The stage 2 dashboard should surface sources with `status = 'failed'` or `status = 'circuit_open'` in recent runs.

---

## Configuration

```yaml
# config/config.yaml

postgres:
  dsn: "postgres://user:password@localhost:5432/mediamonitor?sslmode=disable"

redis:
  addr: "localhost:6379"
  fetch_queue: "mediamonitor:fetch_queue" # consumed by fetcher
  # ai_queue: "mediamonitor:ai_queue"       # uncomment when stage 3 is added

worker_pool:
  general: 20
  browser: 5

circuit_breaker:
  threshold: 5 # consecutive failures before opening

proxies: # empty = disabled
  - "http://user:pass@proxy1:port"
  - "http://user:pass@proxy2:port"
```

---

## Scraper Binary Entry Point

```go
// cmd/scraper/main.go

package main

import (
    "mediamonitor/internal/core"
    "mediamonitor/internal/plugin"
    "mediamonitor/internal/storage"

    // blank imports trigger init() → plugin.Register()
    _ "mediamonitor/internal/plugins/antara"
    _ "mediamonitor/internal/plugins/detik"  // registers detiknews, detikfinance, detikoto, etc.
    _ "mediamonitor/internal/plugins/kompas"
    _ "mediamonitor/internal/plugins/tempo"
    // add new plugins here
)

func main() {
    cfg := config.Load("config/config.yaml")
    db  := storage.NewPostgres(cfg.Postgres.DSN)
    pool := core.NewPool(cfg.WorkerPool.General, cfg.WorkerPool.Browser)

    core.Start(plugin.All(), pool, db)

    select {} // block forever; cron runs in background goroutines
}
```

---

## Media Network Plugins

Some sources are media networks — one company operating multiple distinct sub-sites with shared infrastructure and similar HTML structure (e.g. Detik runs detiknews.com, detikfinance.com, detikoto.com, etc.).

**Pattern: one package, multiple `Plugin` implementations.**

The package holds a shared base struct with common parsing helpers. Each sub-site is its own file implementing the `Plugin` interface, registered independently. This gives each sub-site its own schedule, scrape log, circuit breaker, and `source` identifier in the database — while eliminating duplicated parsing logic.

```go
// internal/plugins/detik/plugin.go — shared base

package detik

import (
    "context"
    "mediamonitor/internal/plugin"
    "github.com/gocolly/colly/v2"
    "mediamonitor/internal/core"
)

// detikBase holds shared parsing logic for all Detik sub-sites.
// Each sub-site embeds this struct and provides its own URL and Name.
type detikBase struct{}

func (d *detikBase) parseListingPage(c *colly.Collector, url string) ([]plugin.Article, error) {
    var articles []plugin.Article
    c.OnHTML("article.list-content__item", func(e *colly.HTMLElement) {
        articles = append(articles, plugin.Article{
            URL:   e.ChildAttr("a", "href"),
            Title: e.ChildText("h3.media__title"),
        })
    })
    if err := c.Visit(url); err != nil {
        return nil, err
    }
    return articles, nil
}

func (d *detikBase) newCollector() *colly.Collector {
    return colly.NewCollector(
        colly.UserAgent("Mozilla/5.0 (compatible; MediaMonitor/1.0)"),
        colly.WithTransport(core.SharedTransport),
    )
}

func (d *detikBase) FetchContent(ctx context.Context, url string) (string, error) {
    // shared content extraction logic across all detik sub-sites
    return "", plugin.ErrNotImplemented
}
```

```go
// internal/plugins/detik/detiknews.go

package detik

import (
    "context"
    "mediamonitor/internal/plugin"
)

func init() {
    plugin.Register(&DetikNews{})
}

type DetikNews struct{ detikBase }

func (d *DetikNews) Name()     string { return "detiknews" }
func (d *DetikNews) Schedule() string { return "*/10 * * * *" }

func (d *DetikNews) Scrape(ctx context.Context) ([]plugin.Article, error) {
    return d.parseListingPage(d.newCollector(), "https://news.detik.com/indeks")
}
```

```go
// internal/plugins/detik/detikfinance.go

package detik

import (
    "context"
    "mediamonitor/internal/plugin"
)

func init() {
    plugin.Register(&DetikFinance{})
}

type DetikFinance struct{ detikBase }

func (d *DetikFinance) Name()     string { return "detikfinance" }
func (d *DetikFinance) Schedule() string { return "*/15 * * * *" }

func (d *DetikFinance) Scrape(ctx context.Context) ([]plugin.Article, error) {
    return d.parseListingPage(d.newCollector(), "https://finance.detik.com/indeks")
}
```

One `_ "mediamonitor/internal/plugins/detik"` import in `main.go` triggers all `init()` calls in the package, registering every sub-site at once.

**Database naming convention for network sub-sites:** flat, no slashes — `"detiknews"`, `"detikfinance"`, not `"detik/news"`. Simpler to filter and query.

**When sub-sites differ significantly** (different HTML structure, different auth, JS vs static), override only the methods that differ. The base handles the common case; the sub-site struct overrides what it needs.

---

## Adding a New Plugin — Checklist

**Single site** (e.g. Tempo, Antara):

1. Create `/internal/plugins/<sourcename>/plugin.go`
2. Implement `Name()`, `Schedule()`, `Scrape()`, `FetchContent()`
3. Add `_ "mediamonitor/internal/plugins/<sourcename>"` to `cmd/scraper/main.go`
4. If JS rendering needed: call `core.BrowserPool.Acquire(ctx)` / `Release()` and use the returned `chromedp.ExecAllocator`
5. If proxies needed: call `core.Proxies.Next()` inside `Scrape()`, nil-check first
6. Deploy — no core changes required

**Media network** (e.g. Detik, KG Media):

1. Create `/internal/plugins/<networkname>/plugin.go` with the shared base struct and common helpers
2. Create one file per sub-site (e.g. `detiknews.go`, `detikfinance.go`), each with its own `init()` registration
3. Add a single `_ "mediamonitor/internal/plugins/<networkname>"` to `cmd/scraper/main.go` — all sub-sites register automatically
4. Same rules apply for JS rendering and proxies — override at the sub-site level if only some sub-sites need it

---

## Out of Scope (Stage 1)

- Content fetching (fetcher binary — stage 1b)
- Full-text search / keyword search (stage 2 dashboard)
- Keyword extraction, sentiment analysis, embeddings (stage 3 AI)
- Alerting / webhooks (use scrape_logs for now)
- Dynamic plugin scheduling via database (hardcoded in Schedule() for now)
- Article update tracking (ignored by design, revisit if needed)

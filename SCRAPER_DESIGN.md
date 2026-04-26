# Media Monitor — Scraper Service Design

Reference document for database schemas, deduplication, Redis queue design, plugin implementation conventions, and stage roadmap. Do not duplicate this content in code comments.

---

## Philosophy

**The core is a thin orchestrator. Plugins own everything.**

- The core handles scheduling, worker pooling, deduplication, storage, and failure tracking
- Plugins own 100% of fetch and parse logic — they pick their own tools (GoFeed, Colly, chromedp, raw `net/http`)
- The only contract between core and plugin is the `Plugin` interface

Adding a new site means adding one Go package under `internal/plugins/`, registering it in `main.go`, and never touching the core.

---

## Tech Stack

| Concern       | Choice            | Notes                                                         |
|---|---|---|
| Language      | Go                | Single binary, low overhead, great concurrency primitives     |
| HTML scraping | Colly             | Simple sites, listing pages                                   |
| RSS/Atom      | GoFeed            | Native feed parsing                                           |
| JS rendering  | chromedp          | JS-heavy sites — expensive, use sparingly                     |
| Scheduling    | robfig/cron       | One cron entry per plugin                                     |
| Database      | PostgreSQL + sqlx | All data                                                      |
| Queue         | Redis Streams     | Decouples scraper → fetcher; reused for AI queuing in stage 3 |
| Config        | yaml.v3           | Typed config loaded once at startup                           |

---

## Monorepo Structure

```
/
├── cmd/
│   ├── scraper/main.go                 # implemented
│   └── fetcher/main.go                 # not yet built
│
├── internal/
│   ├── config/config.go
│   ├── plugin/
│   │   ├── plugin.go                   # Plugin interface + Article type
│   │   └── registry.go
│   ├── core/
│   │   ├── scheduler.go
│   │   ├── worker.go
│   │   ├── browser.go
│   │   ├── http.go
│   │   ├── pipeline.go
│   │   └── proxy.go
│   ├── storage/
│   │   ├── storage.go                  # Repository interface + ScrapeLog type
│   │   ├── postgres.go
│   │   ├── postgres_test.go
│   │   └── redis.go                    # stub — not yet wired in
│   ├── util/
│   │   ├── url.go + url_test.go
│   │   └── hash.go + hash_test.go
│   └── plugins/
│       └── antaranews/
│
├── migrations/
│   ├── 001_create_articles.sql         ← applied
│   ├── 002_create_article_contents.sql ← not yet applied
│   └── 003_create_scrape_logs.sql      ← not yet applied
└── config/config.yaml
```

---

## Database Schema

### articles — migration 001

```sql
CREATE TABLE articles (
    id                  BIGSERIAL    PRIMARY KEY,
    source              VARCHAR(100) NOT NULL,
    url                 TEXT         NOT NULL,
    url_hash            CHAR(64)     NOT NULL UNIQUE,  -- SHA-256 of normalized URL
    title               TEXT         NOT NULL,
    author              TEXT,
    published_at        TIMESTAMPTZ,
    scraped_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    content_status      VARCHAR(20)  NOT NULL DEFAULT 'pending',
    -- values: 'pending', 'processing', 'done', 'failed'
    content_fetched_at  TIMESTAMPTZ,
    metadata            JSONB
);
```

No indexes at this stage. Add as a numbered migration when query patterns are known.

The scraper writes this table. The fetcher reads it for the queue and updates `content_status` + `content_fetched_at` on completion. `content_status` is observability only — the actual queue is Redis.

### article_contents — migration 002

```sql
CREATE TABLE article_contents (
    id           BIGSERIAL PRIMARY KEY,
    article_id   BIGINT      NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    content      TEXT        NOT NULL,
    fetched_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- AI stage columns — null until stage 3
    keywords     TEXT[],
    sentiment    VARCHAR(20),
    summary      TEXT,
    ai_metadata  JSONB,

    search_vector TSVECTOR  -- maintained by trigger, see migration file
);
```

Written by the fetcher only. The scraper never touches this table.

### scrape_logs — migration 003

```sql
CREATE TABLE scrape_logs (
    id             BIGSERIAL    PRIMARY KEY,
    source         VARCHAR(100) NOT NULL,
    started_at     TIMESTAMPTZ  NOT NULL,
    finished_at    TIMESTAMPTZ,
    status         VARCHAR(20)  NOT NULL,  -- 'success', 'partial', 'failed', 'circuit_open'
    articles_found INT          DEFAULT 0,
    articles_new   INT          DEFAULT 0,
    error_msg      TEXT
);
```

Written by the scraper after every run. This is the audit trail — no external alerting.

---

## Deduplication

URL-based. Implemented in `internal/util/`.

Normalisation steps (order matters):
1. Lowercase entire URL
2. Strip tracking params: `utm_source`, `utm_medium`, `utm_campaign`, `utm_content`, `utm_term`, `ref`, `_ga`, `fbclid`, `gclid`
3. Strip URL fragment (`#section`)
4. Strip trailing slash from path
5. SHA-256 the result → `url_hash`

The **normalised** URL is stored in the `url` column, not the original. Never change this algorithm without a migration to rehash all existing `url_hash` values.

---

## Redis Queue — Scraper → Fetcher

Stream key: `mediamonitor:fetch_queue`

After each net-new article is inserted into PostgreSQL, the scraper publishes:
```
{ article_id, source, url }
```

The fetcher consumes via a consumer group (`fetcher_group`) so multiple workers share load without duplication. Unacknowledged messages are reclaimed via `XAUTOCLAIM` on startup.

**Stage 3 reuse:** add a second consumer group (`ai_group`) on the same stream, or a new stream (`mediamonitor:ai_queue`) fed by the fetcher after content is stored.

Flow per article:
1. Scraper inserts → `content_status = 'pending'`
2. Scraper publishes to Redis Stream
3. Fetcher reads, sets `content_status = 'processing'`
4. Fetcher inserts to `article_contents`, sets `content_status = 'done'`, ACKs message
5. On failure: sets `content_status = 'failed'`, does not ACK — message reclaimed and retried

---

## Failure Handling (design intent — not yet implemented)

- 3 retries per scrape run, exponential backoff: 5s → 25s → 125s
- 5 consecutive failures → circuit open, source skipped, logged as `circuit_open`
- Re-enable by restart or manual config flag
- No external alerting — `scrape_logs` is the audit trail

---

## Plugin Implementation Reference

### GoFeed (RSS plugins)

Use `core.FeedParser` directly — never instantiate `gofeed.NewParser()` inside a plugin.

### Colly (HTML scraper plugins)

Each plugin owns its own `*colly.Collector` but must share the transport. In colly v2, `WithTransport` is a method on the collector, not a `NewCollector` option:

```go
c := colly.NewCollector(colly.UserAgent("..."))
c.WithTransport(core.SharedTransport)
```

### Chromedp (JS-heavy sites)

Call `core.BrowserPool.Acquire(ctx)` / `Release()` inside `Scrape()`. Pool is capped at 5. Never instantiate your own browser context.

### Proxies

Call `core.Proxies.Next()` inside `Scrape()`. Always nil-check — the pool is nil if no proxies are configured.

### Schedule strings

Standard 5-field cron or `robfig/cron` `@every` shorthand:

```
┌───── minute (0-59)
│ ┌─── hour (0-23)
│ │ ┌─ day of month (1-31)
│ │ │ ┌ month (1-12)
│ │ │ │ ┌ day of week (0-6)
* * * * *
```

`*/N` = every N units. For sub-minute use `@every 30s`.

### URL field convention

Every plugin struct exposes the URL(s) it scrapes as exported fields, set in `init()`. This allows tests to inject a local `httptest.Server` URL without hitting the network.

---

## Stage Roadmap

| Stage | What |
|---|---|
| 1a (current) | Scraper: article discovery, dedup, postgres storage |
| 1b | Fetcher: full-text content fetching, Redis queue consumption |
| 2 | Dashboard: source health, article search, scrape log viewer |
| 3 | AI enrichment: keywords, sentiment, summary, embeddings |

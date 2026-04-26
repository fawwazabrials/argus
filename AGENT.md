# Media Monitor — Agent Guide

## What This Project Is

A media monitoring system that scrapes Indonesia's top news outlets, stores article metadata, and serves it via a dashboard with eventual AI enrichment. Built in Go, running on a VPS.

Read `SCRAPER_DESIGN.md` for the full architecture. This file covers how to work within the codebase day-to-day.

---

## Repo Structure

```
cmd/scraper/        — scraper binary (article discovery)
cmd/fetcher/        — fetcher binary (content fetching, not yet built)
internal/plugin/    — Plugin interface and registry
internal/core/      — scheduler, worker pool, browser pool, pipeline, proxy, http
internal/storage/   — PostgreSQL and Redis clients
internal/plugins/   — one package per source or media network
migrations/         — PostgreSQL SQL migration files
config/             — config.yaml
```

---

## Core Rules

**Never touch the Plugin interface without being explicitly told to.**
Everything in the system depends on `internal/plugin/plugin.go`. Changing method signatures breaks every plugin.

**Never modify plugin files unless the task is specifically about that plugin.**
Plugin implementations are written by humans who have analyzed each site manually. Do not refactor, reformat, or touch them unless the task explicitly targets a plugin.

**Never implement scraping logic on behalf of a plugin.**
If a plugin method is a stub, leave it as a stub unless told to implement it. Selectors, URLs, and parsing strategies for each site are the human's responsibility.

**The core must stay thin.**
`internal/core/` is an orchestrator — scheduling, pooling, dedup, storage, logging. Business logic does not belong there. If you find yourself adding site-specific or content-specific logic to core, stop.

**All new packages must be justified.**
Do not add external dependencies without being asked. The dependency list is intentional.

---

## Adding a New Plugin

### Single site (e.g. Tempo, Antara)

1. Create `internal/plugins/<sourcename>/plugin.go`
2. Implement all four methods: `Name()`, `Schedule()`, `Scrape()`, `FetchContent()`
3. Add `_ "mediamonitor/internal/plugins/<sourcename>"` to `cmd/scraper/main.go`

### Media network (e.g. Detik, KG Media)

1. Create `internal/plugins/<networkname>/plugin.go` — shared base struct and helpers
2. One file per sub-site, each with its own `init()` registration
3. Single blank import in `main.go` registers all sub-sites

### Naming convention

- `Name()` returns a flat string: `"detiknews"`, `"detikfinance"` — no slashes, no dots
- Package name matches the network or site: `package detik`, `package tempo`

### Chromedp (JS-heavy sites)

Call `core.BrowserPool.Acquire(ctx)` / `Release()` inside `Scrape()`. The pool is capped at 5 concurrent instances — plugins must not instantiate their own browser contexts.

### Proxies

Call `core.Proxies.Next()` inside `Scrape()`, nil-check before use. Do not configure proxies at the call site — use the pool.

### Colly collectors

Each plugin instantiates its own `colly.Collector` but always passes `colly.WithTransport(core.SharedTransport)`. Never instantiate a collector without this.

### GoFeed

Use `core.FeedParser` directly. Never instantiate a new `gofeed.Parser` inside a plugin.

---

## Database

Two binaries, one PostgreSQL instance, one Redis instance.

| Store        | Key tables/keys            | Written by | Read by      |
| ------------ | -------------------------- | ---------- | ------------ |
| PostgreSQL   | `articles`                 | scraper    | fetcher, API |
| PostgreSQL   | `article_contents`         | fetcher    | API          |
| PostgreSQL   | `scrape_logs`              | scraper    | dashboard    |
| Redis Stream | `mediamonitor:fetch_queue` | scraper    | fetcher      |

**Migrations** live in `migrations/` as plain `.sql` files, numbered sequentially. Never alter an existing migration — add a new one.

**`content_status`** on `articles` is observability only. The actual queue is Redis. Do not use it as a queue mechanism.

---

## Config

All environment-specific values live in `config/config.yaml`. No hardcoded DSNs, addresses, or credentials anywhere in the codebase. Load config once at startup in `main.go` and pass it down.

---

## Deduplication

URL-based. Normalize before hashing:

1. Lowercase
2. Strip UTM and tracking params
3. Strip fragment
4. Strip trailing slash
5. SHA-256 → `url_hash`

Never change this algorithm without a migration to rehash existing records.

---

## Failure Handling

- 3 retries per scrape run, exponential backoff: 5s → 25s → 125s
- 5 consecutive failures → circuit open, source skipped
- All outcomes written to `scrape_logs`
- No external alerting — `scrape_logs` is the audit trail

---

## What Is Not Built Yet

- `cmd/fetcher` — content fetching binary
- Dashboard (stage 2)
- AI enrichment (stage 3)

Do not scaffold, stub, or reference these unless explicitly asked.

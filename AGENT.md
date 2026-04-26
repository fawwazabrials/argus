# Media Monitor — Agent Guide

> Do not read `SCRAPER_DESIGN.md` unless the task explicitly involves the database schema, deduplication algorithm, Redis queue design, or stage roadmap planning.

---

## What This Project Is

A media monitoring system that scrapes Indonesia's top news outlets, stores article metadata, and serves it via a dashboard with eventual AI enrichment. Built in Go, running on a VPS.

---

## Repo Structure

```
cmd/scraper/        — scraper binary (implemented)
cmd/fetcher/        — fetcher binary (not yet built)
internal/config/    — config loading
internal/plugin/    — Plugin interface and registry
internal/core/      — scheduler, worker pool, browser pool, pipeline, proxy, http
internal/storage/   — PostgreSQL (sqlx) and Redis clients
internal/plugins/   — one package per source
internal/util/      — URL normalisation and SHA-256 hashing
migrations/         — PostgreSQL migration files
config/             — config.yaml
```

---

## Core Rules

**Never touch the Plugin interface without being explicitly told to.**

**Never modify plugin files unless the task is specifically about that plugin.**

**Never implement scraping logic on behalf of a plugin.** Selectors, URLs, and parsing strategies are the human's responsibility.

**The core must stay thin.** `internal/core/` is an orchestrator only. No business logic.

**Never add external dependencies without being asked.**

---

## Dependencies

| Package | Purpose |
|---|---|
| `github.com/jmoiron/sqlx` | PostgreSQL client |
| `github.com/lib/pq` | PostgreSQL driver |
| `github.com/mmcdole/gofeed` | RSS/Atom parsing |
| `github.com/robfig/cron/v3` | Scheduling |
| `github.com/chromedp/chromedp` | JS rendering (browser pool) |
| `github.com/redis/go-redis/v9` | Redis client |
| `gopkg.in/yaml.v3` | Config parsing |

---

## Module

Module name is `argus`. All imports use `argus/internal/...`.

---

## Database

Migration 001 (`articles`) is applied. Migrations 002 and 003 are not.

`WriteLog` and `UpdateContentStatus` in postgres.go panic until migration 003 is applied.

Test DB is `argus_test`. Production DB is `argus_dev`. Integration tests read `POSTGRES_TEST_DSN`; fallback is `localhost:5432/argus_test`.

---

## What Is Not Built Yet

- `cmd/fetcher`
- `WriteLog` / `UpdateContentStatus` (pending migration 003)
- Redis queue wiring in the scrape pipeline
- Circuit breaker and retry logic

Do not scaffold, stub, or reference these unless explicitly asked.

package plugin

import (
	"context"
	"errors"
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

package storage

import (
	"context"
	"time"

	"mediamonitor/internal/plugin"
)

// ScrapeLog holds the outcome of a single scrape run for a source.
type ScrapeLog struct {
	Source        string
	StartedAt     time.Time
	FinishedAt    time.Time
	Status        string // 'success', 'partial', 'failed', 'circuit_open'
	ArticlesFound int
	ArticlesNew   int
	ErrorMsg      string
}

// Repository is the storage abstraction used by the core pipeline.
// Both PostgresRepo and any test doubles implement this interface.
type Repository interface {
	// BulkUpsert inserts articles for the given source, ignoring duplicates by url_hash.
	// Returns the count of net-new rows inserted.
	BulkUpsert(ctx context.Context, source string, articles []plugin.Article) (int, error)

	// WriteLog persists a scrape log entry.
	WriteLog(ctx context.Context, log *ScrapeLog) error

	// UpdateContentStatus updates the content_status field on an article row.
	UpdateContentStatus(ctx context.Context, articleID int64, status string) error
}

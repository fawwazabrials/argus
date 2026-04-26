package storage

import (
	"context"
	"time"

	"argus/internal/plugin"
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

type Repository interface {
	BulkUpsert(ctx context.Context, source string, articles []plugin.Article) (int, error)
	WriteLog(ctx context.Context, log *ScrapeLog) error
	UpdateContentStatus(ctx context.Context, articleID int64, status string) error
}

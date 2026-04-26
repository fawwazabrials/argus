package storage

import (
	"context"
	"database/sql"

	"mediamonitor/internal/plugin"

	_ "github.com/lib/pq"
)

// PostgresRepo is the PostgreSQL implementation of Repository.
type PostgresRepo struct {
	db *sql.DB
}

// NewPostgres opens a PostgreSQL connection using the given DSN.
func NewPostgres(dsn string) *PostgresRepo {
	panic("not implemented")
}

// BulkUpsert implements Repository.
func (r *PostgresRepo) BulkUpsert(ctx context.Context, source string, articles []plugin.Article) (int, error) {
	panic("not implemented")
}

// WriteLog implements Repository.
func (r *PostgresRepo) WriteLog(ctx context.Context, log *ScrapeLog) error {
	panic("not implemented")
}

// UpdateContentStatus implements Repository.
func (r *PostgresRepo) UpdateContentStatus(ctx context.Context, articleID int64, status string) error {
	panic("not implemented")
}

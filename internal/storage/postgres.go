package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"argus/internal/plugin"
	"argus/internal/util"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type articleRow struct {
	Source      string     `db:"source"`
	URL         string     `db:"url"`
	URLHash     string     `db:"url_hash"`
	Title       string     `db:"title"`
	Author      *string    `db:"author"`
	PublishedAt *time.Time `db:"published_at"`
	Metadata    []byte     `db:"metadata"`
}

type PostgresRepo struct {
	db *sqlx.DB
}

func NewPostgres(dsn string) (*PostgresRepo, error) {
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("connecting to postgres: %w", err)
	}
	return &PostgresRepo{db: db}, nil
}

func (r *PostgresRepo) BulkUpsert(ctx context.Context, source string, articles []plugin.Article) (int, error) {
	if len(articles) == 0 {
		return 0, nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareNamedContext(ctx, `
		INSERT INTO articles (source, url, url_hash, title, author, published_at, metadata)
		VALUES (:source, :url, :url_hash, :title, :author, :published_at, :metadata)
		ON CONFLICT (url_hash) DO NOTHING
	`)
	if err != nil {
		return 0, fmt.Errorf("preparing statement: %w", err)
	}
	defer stmt.Close()

	var newCount int
	for _, a := range articles {
		row, err := toArticleRow(source, a)
		if err != nil {
			return 0, err
		}
		res, err := stmt.ExecContext(ctx, row)
		if err != nil {
			return 0, fmt.Errorf("inserting article %q: %w", a.URL, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("reading rows affected: %w", err)
		}
		newCount += int(n)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("committing transaction: %w", err)
	}
	return newCount, nil
}

func (r *PostgresRepo) WriteLog(ctx context.Context, log *ScrapeLog) error {
	panic("not implemented")
}

func (r *PostgresRepo) UpdateContentStatus(ctx context.Context, articleID int64, status string) error {
	panic("not implemented")
}

func toArticleRow(source string, a plugin.Article) (articleRow, error) {
	normalizedURL := util.NormalizeURL(a.URL)
	hash := util.Hash(normalizedURL)

	var author *string
	if a.Author != "" {
		author = &a.Author
	}

	var publishedAt *time.Time
	if !a.PublishedAt.IsZero() {
		t := a.PublishedAt.UTC()
		publishedAt = &t
	}

	var metadata []byte
	if len(a.Metadata) > 0 {
		var err error
		metadata, err = json.Marshal(a.Metadata)
		if err != nil {
			return articleRow{}, fmt.Errorf("marshalling metadata for %q: %w", a.URL, err)
		}
	}

	return articleRow{
		Source:      source,
		URL:         normalizedURL,
		URLHash:     hash,
		Title:       a.Title,
		Author:      author,
		PublishedAt: publishedAt,
		Metadata:    metadata,
	}, nil
}

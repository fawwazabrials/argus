package storage

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"argus/internal/plugin"
)

func TestNewPostgres(t *testing.T) {
	t.Run("ValidDSN", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping postgres integration test")
		}
		_, err := NewPostgres(testDSN(t))
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("InvalidDSN", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping postgres integration test")
		}
		_, err := NewPostgres("postgres://invalid:invalid@localhost:5432/doesnotexist?sslmode=disable")
		if err == nil {
			t.Fatal("expected error for invalid DSN, got nil")
		}
	})
}

func TestBulkUpsert(t *testing.T) {
	t.Run("InsertsNewArticles", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		articles := []plugin.Article{
			{
				URL:         "https://www.abilnews.com/berita/1/judul-a?utm_source=twitter",
				Title:       "Judul A",
				Author:      "Abil",
				PublishedAt: time.Date(2026, 4, 26, 12, 0, 0, 0, time.Local),
				Metadata:    map[string]any{"category": "nasional"},
			},
			{
				URL:         "https://www.abilnews.com/berita/2/judul-b",
				Title:       "Judul B",
				Author:      "Abil",
				PublishedAt: time.Date(2025, 1, 12, 2, 34, 0, 0, time.UTC),
				Metadata:    map[string]any{"category": "ekonomi"},
			},
			{
				URL:         "https://www.abilnews.com/berita/3/judul-c",
				Title:       "Judul C",
				Author:      "Abil",
				PublishedAt: time.Date(2026, 2, 5, 9, 10, 0, 0, time.Local),
				Metadata:    map[string]any{"category": "finansial"},
			},
		}

		n, err := repo.BulkUpsert(ctx, "abilnews", articles)
		if err != nil {
			t.Fatalf("BulkUpsert error: %v", err)
		}
		if n != 3 {
			t.Errorf("expected 3 new rows, got %d", n)
		}

		var count int
		if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM articles`).Scan(&count); err != nil {
			t.Fatalf("counting rows: %v", err)
		}
		if count != 3 {
			t.Errorf("expected 3 rows in DB, got %d", count)
		}
	})

	t.Run("PersistAllFields", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		pubTime := time.Date(2026, 4, 26, 12, 0, 0, 0, time.UTC)
		articles := []plugin.Article{
			{
				URL:         "https://www.abilnews.com/berita/4/judul-d",
				Title:       "Judul D",
				Author:      "Abil",
				PublishedAt: pubTime,
				Metadata:    map[string]any{"category": "nasional"},
			},
		}

		if _, err := repo.BulkUpsert(ctx, "abilnews", articles); err != nil {
			t.Fatalf("BulkUpsert error: %v", err)
		}

		var row struct {
			Title       string    `db:"title"`
			Author      string    `db:"author"`
			Source      string    `db:"source"`
			PublishedAt time.Time `db:"published_at"`
			Metadata    []byte    `db:"metadata"`
		}
		err := repo.db.QueryRowxContext(ctx,
			`SELECT title, author, source, published_at, metadata FROM articles WHERE url = $1`,
			"https://www.abilnews.com/berita/4/judul-d",
		).StructScan(&row)
		if err != nil {
			t.Fatalf("querying inserted row: %v", err)
		}
		if row.Title != "Judul D" {
			t.Errorf("Title: got %q, want %q", row.Title, "Judul D")
		}
		if row.Author != "Abil" {
			t.Errorf("Author: got %q, want %q", row.Author, "Abil")
		}
		if row.Source != "abilnews" {
			t.Errorf("Source: got %q, want %q", row.Source, "abilnews")
		}
		if !row.PublishedAt.Equal(pubTime) {
			t.Errorf("PublishedAt: got %v, want %v", row.PublishedAt, pubTime)
		}

		var meta map[string]any
		if err := json.Unmarshal(row.Metadata, &meta); err != nil {
			t.Fatalf("unmarshalling metadata: %v", err)
		}
		if meta["category"] != "nasional" {
			t.Errorf("Metadata category: got %q, want %q", meta["category"], "nasional")
		}
	})

	t.Run("NilAuthorAndPublishedAt", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		articles := []plugin.Article{
			{URL: "https://www.abilnews.com/berita/8/judul-h", Title: "Judul H"},
		}

		if _, err := repo.BulkUpsert(ctx, "abilnews", articles); err != nil {
			t.Fatalf("BulkUpsert error: %v", err)
		}

		var row struct {
			Author      *string    `db:"author"`
			PublishedAt *time.Time `db:"published_at"`
		}
		err := repo.db.QueryRowxContext(ctx,
			`SELECT author, published_at FROM articles WHERE url = $1`,
			articles[0].URL,
		).StructScan(&row)
		if err != nil {
			t.Fatalf("querying inserted row: %v", err)
		}
		if row.Author != nil {
			t.Errorf("Author: expected NULL, got %q", *row.Author)
		}
		if row.PublishedAt != nil {
			t.Errorf("PublishedAt: expected NULL, got %v", *row.PublishedAt)
		}
	})

	t.Run("NormalizeInsertedURL", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		urlClean := "https://www.abilnews.com/berita/7/judul-g"
		articles := []plugin.Article{
			{
				URL:         urlClean + "?utm_source=twitter&ref=dariabilgan",
				Title:       "Judul G",
				Author:      "Abil",
				PublishedAt: time.Date(2026, 4, 26, 12, 0, 0, 0, time.Local),
				Metadata:    map[string]any{"category": "nasional"},
			},
		}

		if _, err := repo.BulkUpsert(ctx, "abilnews", articles); err != nil {
			t.Fatalf("BulkUpsert error: %v", err)
		}

		var url string
		err := repo.db.QueryRowContext(ctx, `SELECT url FROM articles LIMIT 1`).Scan(&url)
		if err != nil {
			t.Fatalf("querying url: %v", err)
		}
		if url != urlClean {
			t.Errorf("URL: got %q, want %q", url, urlClean)
		}
	})

	t.Run("SkipsDuplicateURL", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		articles := []plugin.Article{
			{
				URL:         "https://www.abilnews.com/berita/5/judul-e",
				Title:       "Judul E",
				Author:      "Abil",
				PublishedAt: time.Date(2026, 4, 26, 12, 0, 0, 0, time.Local),
				Metadata:    map[string]any{"category": "politik"},
			},
		}

		if _, err := repo.BulkUpsert(ctx, "abilnews", articles); err != nil {
			t.Fatalf("first BulkUpsert error: %v", err)
		}

		n, err := repo.BulkUpsert(ctx, "abilnews", articles)
		if err != nil {
			t.Fatalf("second BulkUpsert error: %v", err)
		}
		if n != 0 {
			t.Errorf("expected 0 new rows on duplicate, got %d", n)
		}
	})

	t.Run("DeduplicatesByNormalizedURL", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		// These two URLs normalize to the same value — only one row should be inserted.
		articles := []plugin.Article{
			{URL: "https://www.abilnews.com/berita/6/judul-f?utm_source=twitter", Title: "Judul F"},
			{URL: "https://www.abilnews.com/berita/6/judul-f", Title: "Judul F"},
		}

		n, err := repo.BulkUpsert(ctx, "abilnews", articles)
		if err != nil {
			t.Fatalf("BulkUpsert error: %v", err)
		}
		if n != 1 {
			t.Errorf("expected 1 new row after dedup, got %d", n)
		}
	})

	t.Run("EmptySlice", func(t *testing.T) {
		repo := openTestDB(t)
		ctx := context.Background()

		n, err := repo.BulkUpsert(ctx, "antaranews", []plugin.Article{})
		if err != nil {
			t.Fatalf("BulkUpsert error: %v", err)
		}
		if n != 0 {
			t.Errorf("expected 0 new rows, got %d", n)
		}
	})

	t.Run("ContextCancelled", func(t *testing.T) {
		repo := openTestDB(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		articles := []plugin.Article{
			{URL: "https://www.abilnews.com/berita/9/judul-i", Title: "Judul I"},
		}

		_, err := repo.BulkUpsert(ctx, "abilnews", articles)
		if err == nil {
			t.Error("expected error with cancelled context, got nil")
		}
	})
}

// == HELPERS ==================================================================

func testDSN(t *testing.T) string {
	t.Helper()
	if dsn := os.Getenv("POSTGRES_TEST_DSN"); dsn != "" {
		return dsn
	}
	return "postgres://postgres:password@localhost:5432/argus_test?sslmode=disable"
}

func openTestDB(t *testing.T) *PostgresRepo {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping postgres integration test")
	}
	repo, err := NewPostgres(testDSN(t))
	if err != nil {
		t.Fatalf("NewPostgres: %v", err)
	}
	t.Cleanup(func() {
		repo.db.Exec("TRUNCATE TABLE articles RESTART IDENTITY")
		repo.db.Close()
	})
	return repo
}

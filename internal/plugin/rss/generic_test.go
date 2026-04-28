package rss

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mmcdole/gofeed"
)

const minimalRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Test Feed</title>
    <link>https://www.example.com</link>
    <item>
      <title>Berita Uji Coba</title>
      <link>https://www.example.com/berita/1/berita-uji-coba</link>
      <pubDate>Sat, 26 Apr 2026 12:00:00 +0000</pubDate>
    </item>
  </channel>
</rss>`

func TestFetch(t *testing.T) {
	t.Run("DummyServer", func(t *testing.T) {
		t.Run("ReturnsFeed", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/rss+xml")
				w.Write([]byte(minimalRSS))
			}))
			defer srv.Close()

			s := &RSSScraper{FeedURL: srv.URL}
			feed, err := s.Fetch(context.Background())
			if err != nil {
				t.Fatalf("Fetch returned error: %v", err)
			}
			if len(feed.Items) != 1 {
				t.Fatalf("expected 1 item, got %d", len(feed.Items))
			}
			if feed.Items[0].Title != "Berita Uji Coba" {
				t.Errorf("unexpected title: %q", feed.Items[0].Title)
			}
		})

		t.Run("ReturnsError", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}))
			defer srv.Close()

			s := &RSSScraper{FeedURL: srv.URL}
			_, err := s.Fetch(context.Background())
			if err == nil {
				t.Error("expected error from 500 response, got nil")
			}
		})
	})
}

func TestParse(t *testing.T) {
	t.Run("Mapping", func(t *testing.T) {
		t.Run("Success", func(t *testing.T) {
			s := &RSSScraper{}
			pub := time.Date(2026, 4, 26, 12, 0, 0, 0, time.UTC)
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{
						Title:           "Judul Berita Satu",
						Link:            "https://www.example.com/berita/1/judul-berita-satu",
						PublishedParsed: &pub,
					},
				},
			}

			articles := s.Parse(feed)

			if len(articles) != 1 {
				t.Fatalf("expected 1 article, got %d", len(articles))
			}
			got := articles[0]
			if got.Title != "Judul Berita Satu" {
				t.Errorf("Title: got %q, want %q", got.Title, "Judul Berita Satu")
			}
			if got.URL != "https://www.example.com/berita/1/judul-berita-satu" {
				t.Errorf("URL: got %q", got.URL)
			}
			if !got.PublishedAt.Equal(pub) {
				t.Errorf("PublishedAt: got %v, want %v", got.PublishedAt, pub)
			}
		})

		t.Run("EmptyFeed", func(t *testing.T) {
			s := &RSSScraper{}
			articles := s.Parse(&gofeed.Feed{Items: []*gofeed.Item{}})

			if len(articles) != 0 {
				t.Errorf("expected 0 articles, got %d", len(articles))
			}
		})

		t.Run("MultipleItems", func(t *testing.T) {
			s := &RSSScraper{}
			t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			t2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{Title: "A", Link: "https://example.com/a", PublishedParsed: &t1},
					{Title: "B", Link: "https://example.com/b", PublishedParsed: &t2},
				},
			}

			articles := s.Parse(feed)

			if len(articles) != 2 {
				t.Fatalf("expected 2 articles, got %d", len(articles))
			}
			if articles[0].Title != "A" || articles[1].Title != "B" {
				t.Errorf("unexpected titles: %q, %q", articles[0].Title, articles[1].Title)
			}
		})

		t.Run("NilTime", func(t *testing.T) {
			s := &RSSScraper{}
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{
						Title:           "Berita Tanpa Tanggal",
						Link:            "https://www.example.com/berita/2/tanpa-tanggal",
						PublishedParsed: nil,
					},
				},
			}

			articles := s.Parse(feed)

			if len(articles) != 1 {
				t.Fatalf("expected 1 article, got %d", len(articles))
			}
			if !articles[0].PublishedAt.IsZero() {
				t.Errorf("expected zero PublishedAt when PublishedParsed is nil, got %v", articles[0].PublishedAt)
			}
		})
	})
}

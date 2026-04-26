package antaranews

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mmcdole/gofeed"
)

const (
	liveServerURL = "https://www.antaranews.com/rss/terkini.xml"
	fakeServerURL = "https://fakeurl.com/feed.xml"
	minimalRSS    = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>ANTARA Test</title>
    <link>https://www.antaranews.com</link>
    <item>
      <title>Berita Uji Coba</title>
      <link>https://www.antaranews.com/berita/1/berita-uji-coba</link>
      <pubDate>Sat, 26 Apr 2026 12:00:00 +0000</pubDate>
    </item>
  </channel>
</rss>`
)

func TestName(t *testing.T) {
	a := AntaraNews{FeedURL: fakeServerURL}
	if a.Name() != "antaranews" {
		t.Errorf("expected 'antaranews' got %s", a.Name())
	}
}

func TestSchedule(t *testing.T) {
	a := AntaraNews{FeedURL: fakeServerURL}
	if a.Schedule() != "*/10 * * * *" {
		t.Errorf("expected '*/10 * * * *' got %s", a.Schedule())
	}
}

func TestFetchFeed(t *testing.T) {
	t.Run("DummyServer", func(t *testing.T) {
		t.Run("ReturnsFeed", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/rss+xml")
				w.Write([]byte(minimalRSS))
			}))
			defer srv.Close()

			a := &AntaraNews{FeedURL: srv.URL}
			feed, err := a.fetchFeed(context.Background())
			if err != nil {
				t.Fatalf("fetchFeed returned error: %v", err)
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

			a := &AntaraNews{FeedURL: srv.URL}
			_, err := a.fetchFeed(context.Background())
			if err == nil {
				t.Error("expected error from 500 response, got nil")
			}
		})
	})

	t.Run("LiveServer", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping live network test")
		}

		a := &AntaraNews{FeedURL: liveServerURL}
		feed, err := a.fetchFeed(context.Background())
		if err != nil {
			t.Fatalf("fetchFeed returned error: %v", err)
		}
		if feed.Title != "Berita Terkini - ANTARA News" {
			t.Errorf("expected title to be 'Berita Terkini - ANTARA News', got %s", feed.Title)
		}
		if feed.Link != "https://www.antaranews.com" {
			t.Errorf("expected link to be 'https://www.antaranews.com', got %s", feed.Link)
		}
		if len(feed.Items) == 0 {
			t.Error("expected at least one item from live feed")
		}
	})
}

func TestParseFeed(t *testing.T) {
	t.Run("Mapping", func(t *testing.T) {
		t.Run("Success", func(t *testing.T) {
			a := &AntaraNews{}
			pub := time.Date(2026, 4, 26, 12, 0, 0, 0, time.UTC)
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{
						Title:           "Judul Berita Satu",
						Link:            "https://www.antaranews.com/berita/1/judul-berita-satu",
						PublishedParsed: &pub,
					},
				},
			}

			articles := a.parseFeed(feed)

			if len(articles) != 1 {
				t.Fatalf("expected 1 article, got %d", len(articles))
			}
			got := articles[0]
			if got.Title != "Judul Berita Satu" {
				t.Errorf("Title: got %q, want %q", got.Title, "Judul Berita Satu")
			}
			if got.URL != "https://www.antaranews.com/berita/1/judul-berita-satu" {
				t.Errorf("URL: got %q", got.URL)
			}
			if !got.PublishedAt.Equal(pub) {
				t.Errorf("PublishedAt: got %v, want %v", got.PublishedAt, pub)
			}
		})

		t.Run("EmptyFeed", func(t *testing.T) {
			a := &AntaraNews{}
			articles := a.parseFeed(&gofeed.Feed{Items: []*gofeed.Item{}})

			if len(articles) != 0 {
				t.Errorf("expected 0 articles, got %d", len(articles))
			}
		})

		t.Run("MultipleItem", func(t *testing.T) {
			a := &AntaraNews{}
			t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			t2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{Title: "A", Link: "https://antaranews.com/a", PublishedParsed: &t1},
					{Title: "B", Link: "https://antaranews.com/b", PublishedParsed: &t2},
				},
			}

			articles := a.parseFeed(feed)

			if len(articles) != 2 {
				t.Fatalf("expected 2 articles, got %d", len(articles))
			}
			if articles[0].Title != "A" || articles[1].Title != "B" {
				t.Errorf("unexpected titles: %q, %q", articles[0].Title, articles[1].Title)
			}
		})

		t.Run("NilTime", func(t *testing.T) {
			a := &AntaraNews{}
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{
						Title:           "Berita Tanpa Tanggal",
						Link:            "https://www.antaranews.com/berita/2/tanpa-tanggal",
						PublishedParsed: nil,
					},
				},
			}

			articles := a.parseFeed(feed)

			if len(articles) != 1 {
				t.Fatalf("expected 1 article, got %d", len(articles))
			}
			if !articles[0].PublishedAt.IsZero() {
				t.Errorf("expected zero PublishedAt when PublishedParsed is nil, got %v", articles[0].PublishedAt)
			}
		})
	})
}

func TestScrape(t *testing.T) {
	t.Run("LiveServer", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping live network test")
		}

		a := AntaraNews{liveServerURL}
		articles, err := a.Scrape(context.Background())
		if err != nil {
			t.Fatalf("Scrape returned error: %v", err)
		}
		if len(articles) < 1 {
			t.Errorf("expected at leastt 1 article, got %d", len(articles))
		}
	})

	t.Run("DummyServer", func(t *testing.T) {
		t.Run("ReturnsSuccess", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/rss+xml")
				w.Write([]byte(minimalRSS))
			}))
			defer srv.Close()

			a := AntaraNews{srv.URL}
			articles, err := a.Scrape(context.Background())
			if err != nil {
				t.Fatalf("Scrape returned error: %v", err)
			}
			if len(articles) < 1 {
				t.Errorf("expected at leastt 1 article, got %d", len(articles))
			}
		})

		t.Run("ReturnsError", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}))
			defer srv.Close()

			a := AntaraNews{srv.URL}
			_, err := a.Scrape(context.Background())
			if err == nil {
				t.Fatalf("Scrape didn't return error")
			}
		})
	})
}

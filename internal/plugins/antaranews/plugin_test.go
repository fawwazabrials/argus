package antaranews

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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
	if a.Schedule() != "*/30 * * * *" {
		t.Errorf("expected '*/30 * * * *' got %s", a.Schedule())
	}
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
			t.Errorf("expected at least 1 article, got %d", len(articles))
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
				t.Errorf("expected at least 1 article, got %d", len(articles))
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

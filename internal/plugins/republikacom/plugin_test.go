package republikacom

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"argus/internal/plugin"
)

const (
	liveServerURL   = "https://www.republika.co.id/rss"
	fakeServerURL   = "https://fakeurl.com/feed.xml"
	mockRSSTestPath = "./testdata/rssfeed.xml"
)

func TestName(t *testing.T) {
	r := RepublikaCom{FeedURL: fakeServerURL}
	if r.Name() != "republika" {
		t.Errorf("expected 'republika' got %s", r.Name())
	}
}

func TestSchedule(t *testing.T) {
	r := RepublikaCom{FeedURL: fakeServerURL}
	if r.Schedule() != "*/30 * * * *" {
		t.Errorf("expected '*/30 * * * *' got %s", r.Schedule())
	}
}

func TestScrape(t *testing.T) {
	t.Run("DummyServer", func(t *testing.T) {
		t.Run("ReturnsSuccess", func(t *testing.T) {
			mockRssFeed, err := os.ReadFile(mockRSSTestPath)
			if err != nil {
				t.Fatalf("fail to read file from server mocking: %v", err)
			}

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/rss+xml")
				w.Write(mockRssFeed)
			}))
			defer srv.Close()

			r := RepublikaCom{srv.URL}
			articles, err := r.Scrape(context.Background())
			if err != nil {
				t.Fatalf("Scrape returned error: %v", err)
			}
			if len(articles) != 15 {
				t.Errorf("expected 15 article, got %d", len(articles))
			}

			// Check success parse for first item
			item := articles[0]
			want := plugin.Article{
				Title:       "Daya Tahan Eropa di Ujung Tanduk? Presiden Estonia Tetiba Ajak Damai dengan Rusia demi Minyak Moskow",
				URL:         "https://news.republika.co.id/berita/te70d6451/daya-tahan-eropa-di-ujung-tanduk-presiden-estonia-tetiba-ajak-damai-dengan-rusia-demi-minyak-moskow",
				PublishedAt: time.Date(2026, 4, 28, 7, 19, 54, 0, time.UTC),
			}

			if item.Title != want.Title {
				t.Errorf("for first article expected Title to be %s, got %s", want.Title, item.Title)
			}
			if item.URL != want.URL {
				t.Errorf("for first article expected URL to be %s, got %s", want.URL, item.URL)
			}
			if item.PublishedAt != want.PublishedAt {
				t.Errorf("for first article expected PublishedAt to be %s, got %s", want.PublishedAt, item.PublishedAt)
			}
		})

		t.Run("ReturnsError", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}))
			defer srv.Close()

			a := RepublikaCom{srv.URL}
			_, err := a.Scrape(context.Background())
			if err == nil {
				t.Fatalf("Scrape didn't return error")
			}
		})
	})

	t.Run("LiveServer", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping live network test")
		}

		a := RepublikaCom{liveServerURL}
		articles, err := a.Scrape(context.Background())
		if err != nil {
			t.Fatalf("Scrape returned error: %v", err)
		}
		if len(articles) < 1 {
			t.Errorf("expected at least 1 article, got %d", len(articles))
		}
	})
}

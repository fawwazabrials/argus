package liputan6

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
	liveServerURL   = "https://feed.liputan6.com/rss/news"
	fakeServerURL   = "https://fakeurl.com/feed.xml"
	mockRSSTestPath = "./testdata/rssfeed.xml"
)

func TestName(t *testing.T) {
	l := Liputan6{FeedURL: fakeServerURL}
	if l.Name() != "liputan6com" {
		t.Errorf("expected 'liputan6com' got %s", l.Name())
	}
}

func TestSchedule(t *testing.T) {
	l := Liputan6{FeedURL: fakeServerURL}
	if l.Schedule() != "*/30 * * * *" {
		t.Errorf("expected '*/30 * * * *' got %s", l.Schedule())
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

			l := Liputan6{srv.URL}
			articles, err := l.Scrape(context.Background())
			if err != nil {
				t.Fatalf("Scrape returned error: %v", err)
			}
			if len(articles) != 50 {
				t.Errorf("expected 50 article, got %d", len(articles))
			}

			// Check success parse for first item
			item := articles[0]
			want := plugin.Article{
				Title:       "AHY Beberkan Kondisi Terkini Korban Selamat Kecelakaan Kereta di Bekasi",
				URL:         "https://www.liputan6.com/news/read/6324914/ahy-beberkan-kondisi-terkini-korban-selamat-kecelakaan-kereta-di-bekasi",
				PublishedAt: time.Date(2026, 4, 28, 9, 19, 0, 0, time.UTC),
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

			l := Liputan6{srv.URL}
			_, err := l.Scrape(context.Background())
			if err == nil {
				t.Fatalf("Scrape didn't return error")
			}
		})
	})

	t.Run("LiveServer", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping live network test")
		}

		l := Liputan6{liveServerURL}
		articles, err := l.Scrape(context.Background())
		if err != nil {
			t.Fatalf("Scrape returned error: %v", err)
		}
		if len(articles) != 50 {
			t.Errorf("expected 50 article, got %d", len(articles))
		}
	})
}

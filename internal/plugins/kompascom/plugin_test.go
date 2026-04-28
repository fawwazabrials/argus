package kompascom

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
	liveServerFeedURL = "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a"
	fakeServerFeedURL = "https://fakeurl.com/feed.xml"
	mockRSSTestPath   = "./testdata/rssfeed.xml"
)

func TestName(t *testing.T) {
	k := KompasCom{FeedURL: fakeServerFeedURL}
	if k.Name() != "kompascom" {
		t.Errorf("expected 'kompascom' got %s", k.Name())
	}
}

func TestSchedule(t *testing.T) {
	k := KompasCom{FeedURL: fakeServerFeedURL}
	if k.Schedule() != "*/30 * * * *" {
		t.Errorf("expected '*/30 * * * *' got %s", k.Schedule())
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

			k := KompasCom{FeedURL: srv.URL}
			articles, err := k.Scrape(context.Background())
			if err != nil {
				t.Fatalf("Scrape returned error: %v", err)
			}
			if len(articles) != 50 {
				t.Errorf("expected 50 article, got %d", len(articles))
			}

			// Check success parse for first item
			item := articles[0]
			want := plugin.Article{
				Title:       "Kronologi Awal Kecelakaan Stasiun Bekasi Timur, Kemenhub: Rangkaian KRL 5181 Tertemper Mobil",
				URL:         "https://money.kompas.com/read/2026/04/28/165428826/kronologi-awal-kecelakaan-stasiun-bekasi-timur-kemenhub-rangkaian-krl-5181?utm_source=ABC&utm_medium=rss",
				PublishedAt: time.Date(2026, 4, 28, 9, 54, 28, 0, time.UTC),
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

			k := KompasCom{FeedURL: fakeServerFeedURL}
			_, err := k.Scrape(context.Background())
			if err == nil {
				t.Fatalf("Scrape didn't return error")
			}
		})
	})

	t.Run("LiveServer", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping live network test")
		}

		k := KompasCom{FeedURL: liveServerFeedURL}
		articles, err := k.Scrape(context.Background())
		if err != nil {
			t.Fatalf("Scrape returned error: %v", err)
		}
		if len(articles) != 50 {
			t.Errorf("expected at 50 article, got %d", len(articles))
		}
	})
}

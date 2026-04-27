package tempo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mmcdole/gofeed"
)

const (
	liveServerURL = "https://rss.tempo.co"
	fakeServerURL = "https://fakeurl.com"
	minimalRSS    = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Tempo.co RSS</title>
    <link>http://www.tempo.co/rss</link>
    <description>RSS Tempo.co</description>
    <language>id</language>
    <item>
      <title>VP Gibran Supports Digitalization and AI-Based Learning in Islamic Boarding Schools</title>
      <link>https://en.tempo.co/read/2100663/vp-gibran-supports-digitalization-and-ai-based-learning-in-islamic-boarding-schools</link>
      <pubDate>Mon, 27 Apr 2026 21:32:19 +0700</pubDate>
      <description>VP Gibran expressed support for Miftahul Huda II Bayasari Islamic boarding school's digitalization efforts, including the use of AI-based learning.</description>
    </item>
    <item>
      <title>Rektor UTAR Malaysia Bertemu Megawati Soekarnoputri, Bahas Kerja Sama Riset dengan BRIN</title>
      <link>https://nasional.tempo.co/read/2100669/rektor-utar-malaysia-bertemu-megawati-soekarnoputri-bahas-kerja-sama-riset-dengan-brin</link>
      <pubDate>Mon, 27 Apr 2026 21:21:48 +0700</pubDate>
      <description>Rektor UTAR sempat menyinggung soal riset mengenai pisang</description>
    </item>
    <item>
      <title>Yogya Benahi Kawasan Kumuh dengan Kampung Lampion</title>
      <link>https://bisnis.tempo.co/read/2100668/yogya-benahi-kawasan-kumuh-dengan-kampung-lampion</link>
      <pubDate>Mon, 27 Apr 2026 21:21:28 +0700</pubDate>
      <description>Program Pemkot Yogya ini tidak hanya berfokus pada hunian, tetapi juga menyiapkan infrastruktur pendukung berupa jalan lingkungan.</description>
    </item>
  </channel>
</rss>`
)

func TestName(t *testing.T) {
	te := Tempo{FeedURL: fakeServerURL}
	if te.Name() != "tempo" {
		t.Errorf("expected 'tempo' got %s", te.Name())
	}
}

func TestSchedule(t *testing.T) {
	te := Tempo{FeedURL: fakeServerURL}
	if te.Schedule() != "*/30 * * * *" {
		t.Errorf("expected '*/30 * * * *' got %s", te.Schedule())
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

			te := &Tempo{FeedURL: srv.URL}
			feed, err := te.fetchFeed(context.Background())
			if err != nil {
				t.Fatalf("fetchFeed returned error: %v", err)
			}
			if len(feed.Items) != 3 {
				t.Fatalf("expected 3 item, got %d", len(feed.Items))
			}
			if feed.Items[0].Title != "VP Gibran Supports Digitalization and AI-Based Learning in Islamic Boarding Schools" {
				t.Errorf("unexpected title: %q", feed.Items[0].Title)
			}
		})

		t.Run("ReturnsError", func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}))
			defer srv.Close()

			te := &Tempo{FeedURL: srv.URL}
			_, err := te.fetchFeed(context.Background())
			if err == nil {
				t.Error("expected error from 500 response, got nil")
			}
		})
	})

	t.Run("LiveServer", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping live network test")
		}

		re := &Tempo{FeedURL: liveServerURL}
		feed, err := re.fetchFeed(context.Background())
		if err != nil {
			t.Fatalf("fetchFeed returned error: %v", err)
		}
		if feed.Title != "Tempo.co RSS" {
			t.Errorf("expected title to be 'Tempo.co RSS', got %s", feed.Title)
		}
		if feed.Link != "http://www.tempo.co/rss" {
			t.Errorf("expected link to be 'http://www.tempo.co/rss', got %s", feed.Link)
		}
		if len(feed.Items) == 0 {
			t.Error("expected at least one item from live feed")
		}
	})
}

func TestParseFeed(t *testing.T) {
	t.Run("Mapping", func(t *testing.T) {
		t.Run("Success", func(t *testing.T) {
			te := &Tempo{}
			pub := time.Date(2026, 4, 26, 12, 0, 0, 0, time.UTC)
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{
						Title:           "Judul Berita Satu",
						Link:            "https://www.tempo.co/berita/1/judul-berita-satu",
						PublishedParsed: &pub,
					},
				},
			}

			articles := te.parseFeed(feed)

			if len(articles) != 1 {
				t.Fatalf("expected 1 article, got %d", len(articles))
			}
			got := articles[0]
			if got.Title != "Judul Berita Satu" {
				t.Errorf("Title: got %q, want %q", got.Title, "Judul Berita Satu")
			}
			if got.URL != "https://www.tempo.co/berita/1/judul-berita-satu" {
				t.Errorf("URL: got %q", got.URL)
			}
			if !got.PublishedAt.Equal(pub) {
				t.Errorf("PublishedAt: got %v, want %v", got.PublishedAt, pub)
			}
		})

		t.Run("EmptyFeed", func(t *testing.T) {
			te := &Tempo{}
			articles := te.parseFeed(&gofeed.Feed{Items: []*gofeed.Item{}})

			if len(articles) != 0 {
				t.Errorf("expected 0 articles, got %d", len(articles))
			}
		})

		t.Run("MultipleItem", func(t *testing.T) {
			te := &Tempo{}
			t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			t2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{Title: "A", Link: "https://tempo.co/a", PublishedParsed: &t1},
					{Title: "B", Link: "https://tempo.co/b", PublishedParsed: &t2},
				},
			}

			articles := te.parseFeed(feed)

			if len(articles) != 2 {
				t.Fatalf("expected 2 articles, got %d", len(articles))
			}
			if articles[0].Title != "A" || articles[1].Title != "B" {
				t.Errorf("unexpected titles: %q, %q", articles[0].Title, articles[1].Title)
			}
		})

		t.Run("NilTime", func(t *testing.T) {
			te := &Tempo{}
			feed := &gofeed.Feed{
				Items: []*gofeed.Item{
					{
						Title:           "Berita Tanpa Tanggal",
						Link:            "https://www.tempo.co/berita/2/tanpa-tanggal",
						PublishedParsed: nil,
					},
				},
			}

			articles := te.parseFeed(feed)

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

		te := Tempo{liveServerURL}
		articles, err := te.Scrape(context.Background())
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

			te := Tempo{srv.URL}
			articles, err := te.Scrape(context.Background())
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

			te := Tempo{srv.URL}
			_, err := te.Scrape(context.Background())
			if err == nil {
				t.Fatalf("Scrape didn't return error")
			}
		})
	})
}

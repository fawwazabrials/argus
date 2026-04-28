package tempo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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

			te := Tempo{srv.URL}
			articles, err := te.Scrape(context.Background())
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

			te := Tempo{srv.URL}
			_, err := te.Scrape(context.Background())
			if err == nil {
				t.Fatalf("Scrape didn't return error")
			}
		})
	})
}

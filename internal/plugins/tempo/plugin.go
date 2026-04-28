package tempo

import (
	"context"

	"argus/internal/plugin"
	"argus/internal/plugin/rss"
)

func init() {
	plugin.Register(&Tempo{
		FeedURL: "https://rss.tempo.co/",
	})
}

// Tempo implements plugin.Plugin for tempo.co via its RSS feed.
// FeedURL is exposed so tests can point the plugin at a local server.
type Tempo struct {
	FeedURL string
}

func (t *Tempo) Name() string { return "tempo" }

func (t *Tempo) Schedule() string { return "*/30 * * * *" }

func (t *Tempo) Scrape(ctx context.Context) ([]plugin.Article, error) {
	scraper := rss.RSSScraper{FeedURL: t.FeedURL}
	feed, err := scraper.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return scraper.Parse(feed), nil
}

func (t *Tempo) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

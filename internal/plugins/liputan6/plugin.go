package liputan6

import (
	"context"

	"argus/internal/plugin"
	"argus/internal/plugin/rss"
)

func init() {
	plugin.Register(&Liputan6{
		FeedURL: "https://www.republika.co.id/rss",
	})
}

// Liputan6 implements plugin.Plugin for liputan6.com via its RSS feed.
// FeedURL is exposed so tests can point the plugin at a local server.
type Liputan6 struct {
	FeedURL string
}

func (l *Liputan6) Name() string { return "liputan6com" }

func (l *Liputan6) Schedule() string { return "*/30 * * * *" }

func (l *Liputan6) Scrape(ctx context.Context) ([]plugin.Article, error) {
	scraper := rss.RSSScraper{FeedURL: l.FeedURL}
	feed, err := scraper.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return scraper.Parse(feed), nil
}

func (l *Liputan6) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

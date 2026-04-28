package republikacom

import (
	"context"

	"argus/internal/plugin"
	"argus/internal/plugin/rss"
)

func init() {
	plugin.Register(&RepublikaCom{
		FeedURL: "https://www.republika.co.id/rss",
	})
}

// RepublikaCom implements plugin.Plugin for republika.co.id via its RSS feed.
// FeedURL is exposed so tests can point the plugin at a local server.
type RepublikaCom struct {
	FeedURL string
}

func (r *RepublikaCom) Name() string { return "republika" }

func (r *RepublikaCom) Schedule() string { return "*/30 * * * *" }

func (r *RepublikaCom) Scrape(ctx context.Context) ([]plugin.Article, error) {
	scraper := rss.RSSScraper{FeedURL: r.FeedURL}
	feed, err := scraper.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return scraper.Parse(feed), nil
}

func (r *RepublikaCom) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

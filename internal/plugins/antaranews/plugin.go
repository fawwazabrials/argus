package antaranews

import (
	"context"

	"argus/internal/plugin"
	"argus/internal/plugin/rss"
)

func init() {
	plugin.Register(&AntaraNews{
		FeedURL: "https://www.antaranews.com/rss/terkini.xml",
	})
}

// AntaraNews implements plugin.Plugin for antaranews.com via its RSS feed.
// FeedURL is exposed so tests can point the plugin at a local server.
type AntaraNews struct {
	FeedURL string
}

func (a *AntaraNews) Name() string { return "antaranews" }

func (a *AntaraNews) Schedule() string { return "*/30 * * * *" }

func (a *AntaraNews) Scrape(ctx context.Context) ([]plugin.Article, error) {
	scraper := rss.RSSScraper{FeedURL: a.FeedURL}
	feed, err := scraper.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return scraper.Parse(feed), nil
}

func (a *AntaraNews) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

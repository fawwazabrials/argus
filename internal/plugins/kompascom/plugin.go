package kompascom

import (
	"context"

	"argus/internal/plugin"
	"argus/internal/plugin/rss"
)

func init() {
	plugin.Register(&KompasCom{
		FeedURL: "https://rss.kompas.com/api/feed/social?apikey=bc58c81819dff4b8d5c53540a2fc7ffd83e6314a",
		PageURL: "",
	})
}

// KompasCom implements plugin.Plugin for kompas.com via its RSS feed.
// TODO: Further implementation of HTML scraping in case of RSS depreciation.
type KompasCom struct {
	FeedURL string
	PageURL string
}

func (k *KompasCom) Name() string { return "kompascom" }

func (k *KompasCom) Schedule() string { return "*/30 * * * *" }

func (k *KompasCom) Scrape(ctx context.Context) ([]plugin.Article, error) {
	scraper := rss.RSSScraper{FeedURL: k.FeedURL}
	feed, err := scraper.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return scraper.Parse(feed), nil
}

func (k *KompasCom) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

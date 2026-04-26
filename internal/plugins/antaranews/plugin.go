package antaranews

import (
	"context"
	"time"

	"mediamonitor/internal/core"
	"mediamonitor/internal/plugin"

	"github.com/mmcdole/gofeed"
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

func (a *AntaraNews) Schedule() string { return "*/10 * * * *" }

func (a *AntaraNews) fetchFeed(ctx context.Context) (*gofeed.Feed, error) {
	return core.FeedParser.ParseURLWithContext(a.FeedURL, ctx)
}

func (a *AntaraNews) parseFeed(feed *gofeed.Feed) []plugin.Article {
	articles := make([]plugin.Article, 0, len(feed.Items))
	for _, item := range feed.Items {
		var publishedAt time.Time
		if item.PublishedParsed != nil {
			publishedAt = *item.PublishedParsed
		}
		articles = append(articles, plugin.Article{
			URL:         item.Link,
			Title:       item.Title,
			PublishedAt: publishedAt,
		})
	}
	return articles
}

func (a *AntaraNews) Scrape(ctx context.Context) ([]plugin.Article, error) {
	feed, err := a.fetchFeed(ctx)
	if err != nil {
		return nil, err
	}
	return a.parseFeed(feed), nil
}

func (a *AntaraNews) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

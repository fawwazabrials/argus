package tempo

import (
	"context"
	"time"

	"argus/internal/core"
	"argus/internal/plugin"

	"github.com/mmcdole/gofeed"
)

func init() {
	plugin.Register(&Tempo{
		FeedURL: "https://rss.tempo.co/",
	})
}

// Tempo implements plugin.Plugin for tempo.co via its RSS feed.
type Tempo struct {
	FeedURL string
}

func (t *Tempo) Name() string { return "tempo" }

func (t *Tempo) Schedule() string { return "*/30 * * * *" }

func (t *Tempo) fetchFeed(ctx context.Context) (*gofeed.Feed, error) {
	return core.FeedParser.ParseURLWithContext(t.FeedURL, ctx)
}

func (t *Tempo) parseFeed(feed *gofeed.Feed) []plugin.Article {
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

func (t *Tempo) Scrape(ctx context.Context) ([]plugin.Article, error) {
	feed, err := t.fetchFeed(ctx)
	if err != nil {
		return nil, err
	}
	return t.parseFeed(feed), nil
}

func (t *Tempo) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

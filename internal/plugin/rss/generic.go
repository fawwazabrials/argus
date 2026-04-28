package rss

import (
	"context"
	"time"

	"argus/internal/core"
	"argus/internal/plugin"

	"github.com/mmcdole/gofeed"
)

type RSSScraper struct {
	FeedURL string
	// TODO: implement withAuthor — map item.Authors to plugin.Article.Author
	// TODO: implement withCategory — map item.Categories to plugin.Article.Metadata
}

func (r *RSSScraper) GetFeedURL() string { return r.FeedURL }

func (r *RSSScraper) Fetch(ctx context.Context) (*gofeed.Feed, error) {
	return core.FeedParser.ParseURLWithContext(r.FeedURL, ctx)
}

func (r *RSSScraper) Parse(feed *gofeed.Feed) []plugin.Article {
	articles := make([]plugin.Article, 0, len(feed.Items))
	for _, item := range feed.Items {
		var publishedAt time.Time
		if item.PublishedParsed != nil {
			publishedAt = *item.PublishedParsed
		}

		article := plugin.Article{
			URL:         item.Link,
			Title:       item.Title,
			PublishedAt: publishedAt,
		}

		articles = append(articles, article)
	}
	return articles
}

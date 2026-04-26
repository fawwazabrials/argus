package plugin

import (
	"context"
	"errors"
	"time"
)

type Article struct {
	URL         string
	Title       string
	Author      string
	PublishedAt time.Time
	Metadata    map[string]any // arbitrary plugin-specific data, stored as JSONB
}

type Plugin interface {
	Name() string
	Schedule() string
	Scrape(ctx context.Context) ([]Article, error)
	FetchContent(ctx context.Context, url string) (string, error)
}

var ErrNotImplemented = errors.New("FetchContent not implemented for this source")

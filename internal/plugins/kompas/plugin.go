package kompas

import (
	"context"

	"mediamonitor/internal/plugin"
)

func init() {
	plugin.Register(&Kompas{})
}

// Kompas implements plugin.Plugin for kompas.com.
type Kompas struct{}

func (k *Kompas) Name() string { return "kompas" }

func (k *Kompas) Schedule() string { return "*/15 * * * *" }

func (k *Kompas) Scrape(ctx context.Context) ([]plugin.Article, error) {
	return nil, nil
}

func (k *Kompas) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

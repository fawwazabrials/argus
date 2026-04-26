package antara

import (
	"context"

	"mediamonitor/internal/plugin"
)

func init() {
	plugin.Register(&Antara{})
}

// Antara implements plugin.Plugin for antaranews.com.
type Antara struct{}

func (a *Antara) Name() string { return "antara" }

func (a *Antara) Schedule() string { return "*/10 * * * *" }

func (a *Antara) Scrape(ctx context.Context) ([]plugin.Article, error) {
	return nil, nil
}

func (a *Antara) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

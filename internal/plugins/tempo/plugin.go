package tempo

import (
	"context"

	"mediamonitor/internal/plugin"
)

func init() {
	plugin.Register(&Tempo{})
}

// Tempo implements plugin.Plugin for tempo.co.
type Tempo struct{}

func (t *Tempo) Name() string { return "tempo" }

func (t *Tempo) Schedule() string { return "*/10 * * * *" }

func (t *Tempo) Scrape(ctx context.Context) ([]plugin.Article, error) {
	return nil, nil
}

func (t *Tempo) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

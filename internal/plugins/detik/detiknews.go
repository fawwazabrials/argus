package detik

import (
	"context"

	"mediamonitor/internal/plugin"
)

func init() {
	plugin.Register(&DetikNews{})
}

// DetikNews implements plugin.Plugin for news.detik.com.
type DetikNews struct{ detikBase }

func (d *DetikNews) Name() string { return "detiknews" }

func (d *DetikNews) Schedule() string { return "*/10 * * * *" }

func (d *DetikNews) Scrape(ctx context.Context) ([]plugin.Article, error) {
	return nil, nil
}

package detik

import (
	"context"

	"mediamonitor/internal/plugin"
)

func init() {
	plugin.Register(&DetikFinance{})
}

// DetikFinance implements plugin.Plugin for finance.detik.com.
type DetikFinance struct{ detikBase }

func (d *DetikFinance) Name() string { return "detikfinance" }

func (d *DetikFinance) Schedule() string { return "*/15 * * * *" }

func (d *DetikFinance) Scrape(ctx context.Context) ([]plugin.Article, error) {
	return nil, nil
}

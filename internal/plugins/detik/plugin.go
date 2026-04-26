package detik

import (
	"context"

	"github.com/gocolly/colly/v2"
	"mediamonitor/internal/core"
	"mediamonitor/internal/plugin"
)

// detikBase holds shared parsing logic for all Detik sub-sites.
// Each sub-site embeds this struct and provides its own URL and Name.
type detikBase struct{}

// parseListingPage scrapes a Detik listing page using the provided collector.
func (d *detikBase) parseListingPage(c *colly.Collector, url string) ([]plugin.Article, error) {
	panic("not implemented")
}

// newCollector creates a new Colly collector using the shared transport.
func (d *detikBase) newCollector() *colly.Collector {
	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (compatible; MediaMonitor/1.0)"),
	)
	c.WithTransport(core.SharedTransport)
	return c
}

// FetchContent is the shared content extraction logic for all Detik sub-sites.
func (d *detikBase) FetchContent(ctx context.Context, url string) (string, error) {
	return "", plugin.ErrNotImplemented
}

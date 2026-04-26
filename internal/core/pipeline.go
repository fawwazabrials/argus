package core

import (
	"context"

	"mediamonitor/internal/plugin"
)

// run executes the post-scrape pipeline for a single plugin:
// normalize URLs, deduplicate, bulk upsert, write scrape log.
func run(ctx context.Context, p plugin.Plugin) {
	panic("not implemented")
}

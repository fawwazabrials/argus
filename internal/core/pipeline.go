package core

import (
	"context"
	"log"
	"time"

	"argus/internal/plugin"
	"argus/internal/storage"
)

// run executes the full scrape pipeline for a single plugin:
// scrape → bulk upsert → log outcome.
func run(ctx context.Context, p plugin.Plugin, repo storage.Repository) {
	source := p.Name()
	startedAt := time.Now()

	log.Printf("[%s] scrape started", source)

	articles, scrapeErr := p.Scrape(ctx)

	newCount, upsertErr := repo.BulkUpsert(ctx, source, articles)

	finishedAt := time.Now()
	elapsed := finishedAt.Sub(startedAt).Round(time.Millisecond)

	if upsertErr != nil {
		log.Printf("[%s] scrape failed: upsert error: %v (elapsed: %s)", source, upsertErr, elapsed)
		return
	}

	switch {
	case scrapeErr != nil && len(articles) > 0:
		log.Printf("[%s] scrape partial: %d found, %d new, error: %v (elapsed: %s)",
			source, len(articles), newCount, scrapeErr, elapsed)
	case scrapeErr != nil:
		log.Printf("[%s] scrape failed: %v (elapsed: %s)", source, scrapeErr, elapsed)
	default:
		log.Printf("[%s] scrape ok: %d found, %d new (elapsed: %s)",
			source, len(articles), newCount, elapsed)
	}
}

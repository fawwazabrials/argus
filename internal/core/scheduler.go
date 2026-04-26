package core

import (
	"context"
	"log"

	"argus/internal/plugin"
	"argus/internal/storage"

	"github.com/robfig/cron/v3"
)

// Start registers one cron job per plugin and starts the scheduler.
// Each job acquires a worker slot before running the scrape pipeline,
// preventing all plugins from firing simultaneously.
func Start(plugins []plugin.Plugin, pool *WorkerPool, repo storage.Repository) {
	c := cron.New()

	for _, p := range plugins {
		p := p // capture loop variable
		_, err := c.AddFunc(p.Schedule(), func() {
			pool.Submit(func(ctx context.Context) {
				run(ctx, p, repo)
			})
		})
		if err != nil {
			// A bad cron expression in a plugin is a programming error — log and skip.
			log.Printf("skipping plugin %q: invalid schedule %q: %v", p.Name(), p.Schedule(), err)
			continue
		}
		log.Printf("registered plugin %q on schedule %q", p.Name(), p.Schedule())
	}

	c.Start()
}

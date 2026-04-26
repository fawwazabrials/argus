package core

import (
	"mediamonitor/internal/plugin"
	"mediamonitor/internal/storage"

	"github.com/robfig/cron/v3"
)

// Start registers a cron job for each plugin and begins the scheduler.
// Each job acquires a worker slot before calling plugin.Scrape().
func Start(plugins []plugin.Plugin, pool *WorkerPool, repo storage.Repository) {
	_ = cron.New() // placeholder — not implemented
	panic("not implemented")
}

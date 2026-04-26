package main

import (
	"mediamonitor/internal/core"
	"mediamonitor/internal/plugin"
	"mediamonitor/internal/storage"

	// blank imports trigger init() → plugin.Register()
	_ "mediamonitor/internal/plugins/antara"
	_ "mediamonitor/internal/plugins/detik"  // registers detiknews, detikfinance, etc.
	_ "mediamonitor/internal/plugins/kompas"
	_ "mediamonitor/internal/plugins/tempo"
	// _ "mediamonitor/internal/plugins/<name>" — add plugins here
)

func main() {
	// TODO: load config from config/config.yaml
	// TODO: initialize storage from config
	var repo storage.Repository // placeholder
	_ = repo

	pool := core.NewPool(20, 5)
	core.Start(plugin.All(), pool, repo)

	select {} // block forever; cron runs in background goroutines
}

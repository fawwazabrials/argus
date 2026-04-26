package main

import (
	"argus/internal/core"
	"argus/internal/plugin"
	"argus/internal/storage"

	// blank imports trigger init() → plugin.Register()
	_ "argus/internal/plugins/antaranews"
	// _ "argus/internal/plugins/<name>" — add plugins here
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

package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"argus/internal/config"
	"argus/internal/core"
	"argus/internal/plugin"
	"argus/internal/storage"

	_ "argus/internal/plugins/antaranews"
	_ "argus/internal/plugins/kompascom"
	_ "argus/internal/plugins/liputan6"
	_ "argus/internal/plugins/republikacom"
	_ "argus/internal/plugins/tempo"
	// _ "argus/internal/plugins/<name>" — add plugins here
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	repo, err := storage.NewPostgres(cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("connecting to postgres: %v", err)
	}
	log.Println("connected to postgres")

	pool := core.NewPool(cfg.WorkerPool.General, cfg.WorkerPool.Browser)

	core.Start(plugin.All(), pool, repo)
	log.Println("scheduler started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down")
}

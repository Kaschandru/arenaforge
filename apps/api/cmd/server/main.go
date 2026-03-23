package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/di"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/logger"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/seed"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialise structured logger before any other output
	logger.Init(cfg.App.Env, cfg.App.LogLevel)

	container, err := di.NewContainer(cfg)
	if err != nil {
		log.Fatalf("failed to initialize dependencies: %v", err)
	}
	defer container.Close()

	// CLI flags — run once and exit (no HTTP server)
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--migrate-up":
			if err := container.Migrator.Up(); err != nil {
				log.Fatalf("migration failed: %v", err)
			}
			log.Println("migrations applied successfully")
			return

		case "--migrate-down":
			if err := container.Migrator.Down(); err != nil {
				log.Fatalf("rollback failed: %v", err)
			}
			log.Println("last migration rolled back")
			return

		case "--seed":
			if err := seed.Run(container.DB, cfg.Database.Dialect); err != nil {
				log.Fatalf("seed failed: %v", err)
			}
			log.Println("seed complete")
			return
		}
	}

	// Auto-migrate on startup (safe — only applies pending migrations)
	log.Printf("running migrations (dialect: %s)...", cfg.Database.Dialect)
	if err := container.Migrator.Up(); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}

	srv := server.New(cfg, container)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("ArenaForge API listening on :%s (env=%s, db=%s)",
			cfg.App.Port, cfg.App.Env, cfg.Database.Dialect)
		if err := srv.Listen(":" + cfg.App.Port); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down gracefully...")
	_ = srv.Shutdown()
}

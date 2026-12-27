// Package main is the entrypoint for the GoStarter API server.
// Clean, step-by-step bootstrap inspired by E-commerce API & Goravel simplicity.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/migration"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/routes"
	"github.com/amarnathdbg101-coder/GoProjectStructure/migrations"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/database"
	"github.com/amarnathdbg101-coder/gox/httpx"
	"github.com/amarnathdbg101-coder/gox/mwx"
)

func main() {
	// 1. Logger Setup
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Load Config (.env + OS env)
	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}
	if cfg.IsProduction() {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
		slog.SetDefault(logger)
	}

	ctx := context.Background()

	// 3. Connect PostgreSQL (fail-fast ping + safe pool limits)
	db, err := database.Connect(ctx, cfg.DatabaseURL.Reveal(), database.Options{
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxIdleTime: 5 * time.Minute,
		PingTimeout:     15 * time.Second,
	})
	if err != nil {
		logger.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()
	logger.Info("Database connected!")

	// 4. Run Pending SQL Migrations (with PostgreSQL advisory lock)
	if err := migration.Up(ctx, db, migrations.FS); err != nil {
		logger.Error("database migration failed", "err", err)
		os.Exit(1)
	}
	logger.Info("Migrations up to date!")

	// 5. Setup Routes (Clean Architecture: repo -> service -> handler)
	apiRouter := routes.New(db, cfg)

	// 6. Wrap with Production Middlewares (gox/mwx)
	handlerChain := mwx.Chain(
		apiRouter,
		mwx.RequestID(),
		mwx.Logger(),
		mwx.SecurityHeaders(),
		mwx.Recover(),
		mwx.RealIP(),
	)

	// 7. Create Hardened HTTP Server (with timeouts)
	srv := httpx.NewServer(":"+cfg.Port, handlerChain,
		httpx.WithReadHeaderTimeout(5*time.Second),
		httpx.WithReadTimeout(cfg.ReadTimeout()),
		httpx.WithWriteTimeout(cfg.WriteTimeout()),
		httpx.WithIdleTimeout(cfg.IdleTimeout()),
	)

	logger.Info("Server running", "app", cfg.AppName, "port", cfg.Port, "env", cfg.Env)

	// 8. Start with Graceful Shutdown
	if err := httpx.ListenAndServeGraceful(ctx, srv, 10*time.Second); err != nil {
		logger.Error("server stopped with error", "err", err)
		os.Exit(1)
	}
	logger.Info("Server stopped cleanly.")
}

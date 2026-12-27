// Package main is the entrypoint for the Go Clean Architecture backend application powered by gox.
package main

import (
	"context"
	"embed"
	"log/slog"
	"os"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/handler"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/gox/dbx"
	"github.com/amarnathdbg101-coder/gox/httpx"
	"github.com/amarnathdbg101-coder/gox/mwx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func main() {
	// 1. Structured JSON Logger Setup
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Load Configuration (envx)
	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// 3. Connect Database (dbx with fail-fast ping and safe pool limits)
	db, err := dbx.Connect(ctx, "pgx", cfg.DB.Reveal(),
		dbx.WithMaxOpenConns(25),
		dbx.WithConnMaxIdleTime(5*time.Minute),
		dbx.WithPingTimeout(15*time.Second),
	)
	if err != nil {
		logger.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("Database connected successfully!")

	// 4. Run Raw SQL Migrations with Advisory Lock
	if err := dbx.Migrate(ctx, db, migrationFS, "migrations"); err != nil {
		logger.Error("database migration failed", "err", err)
		os.Exit(1)
	}
	logger.Info("Database migrations applied successfully!")

	// 5. Initialize Router (Clean Architecture separation)
	apiRouter := handler.NewRouter(handler.RouterDeps{
		DB:     db,
		Config: cfg,
	})

	// 6. Wrap router with Production Middlewares (mwx chain)
	handlerChain := mwx.Chain(
		apiRouter,
		mwx.RequestID(),
		mwx.Logger(),
		mwx.SecurityHeaders(),
		mwx.Recover(),
		mwx.RealIP(),
		mwx.RateLimit(mwx.WithRate(2, 5)),
	)

	// 7. Create Hardened HTTP Server (httpx with Slowloris timeouts)
	srv := httpx.NewServer(":"+cfg.Port, handlerChain,
		httpx.WithReadHeaderTimeout(5*time.Second),
		httpx.WithReadTimeout(15*time.Second),
		httpx.WithWriteTimeout(30*time.Second),
		httpx.WithIdleTimeout(60*time.Second),
	)

	logger.Info("🚀 Go Production Clean Architecture Server running", "port", cfg.Port)

	// 8. Start Server with Graceful Shutdown
	if err := httpx.ListenAndServeGraceful(ctx, srv, 10*time.Second); err != nil {
		logger.Error("server stopped with error", "err", err)
		os.Exit(1)
	}

	logger.Info("Server stopped cleanly.")
}

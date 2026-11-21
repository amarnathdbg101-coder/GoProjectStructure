// Package main is the entrypoint for the Go Clean Architecture backend application.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/database"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/handler"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/server"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Configure modern structured logging
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("bootstrapping Go Clean Architecture API Server...")

	// 1. Load configuration from environment
	cfg := config.Load()
	slog.Info("configuration loaded", "env", cfg.Env, "port", cfg.Port)

	// 2. Initialize native PostgreSQL connection pool via github.com/jackc/pgx/v5
	var pool *pgxpool.Pool
	connectedPool, err := database.Connect(cfg)
	if err != nil {
		slog.Warn("could not connect to PostgreSQL", "error", err)
		slog.Warn("server will run with database endpoints disabled")
		slog.Info("hint: run 'docker compose up -d' or verify DATABASE_URL to enable full features")
	} else {
		pool = connectedPool
		defer pool.Close()
	}

	// 3. Initialize HTTP router with dependencies
	r := handler.NewRouter(handler.RouterDeps{
		Pool:   pool,
		Config: cfg,
	})

	// 4. Initialize HTTP server with configured timeouts
	srv := server.New(r, server.Config{
		Port:         cfg.Port,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	// 5. Setup context-aware OS interrupt signal trapping (Ctrl+C / SIGINT / SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 6. Run server and wait for graceful shutdown
	if err := srv.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server terminated with error", "err", err)
		os.Exit(1)
	}

	slog.Info("server stopped cleanly.")
}

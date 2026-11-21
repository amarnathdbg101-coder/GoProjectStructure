// Package database manages native PostgreSQL connection pooling using github.com/jackc/pgx/v5/pgxpool.
package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect initializes a native pgx connection pool (*pgxpool.Pool) with production limits.
func Connect(cfg config.Config) (*pgxpool.Pool, error) {
	// 1. Parse DSN connection string into pgxpool Config
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("database: failed to parse pgx database URL: %w", err)
	}

	// 2. Tune connection pool settings:
	poolConfig.MaxConns = 25                      // Maximum simultaneous connections
	poolConfig.MinConns = 5                       // Idle warm connections ready in pool
	poolConfig.MaxConnLifetime = 5 * time.Minute  // Re-establish connection duration
	poolConfig.MaxConnIdleTime = 2 * time.Minute  // Idle connection cleanup timeout

	// 3. Establish connection pool with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("database: failed to create pgxpool: %w", err)
	}

	// 4. Ping database to ensure network connectivity
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: ping failed: %w", err)
	}

	slog.Info("connected to PostgreSQL via native pgx/v5", "max_conns", poolConfig.MaxConns, "min_conns", poolConfig.MinConns)
	return pool, nil
}

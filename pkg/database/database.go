// Package database provides PostgreSQL connection pool initialization powered by gox/dbx and pgx.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	"github.com/amarnathdbg101-coder/gox/dbx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Options configures connection pool sizing for PostgreSQL.
type Options struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	PingTimeout     time.Duration
}

// DefaultOptions returns sensible production defaults for a web API service.
func DefaultOptions() Options {
	return Options{
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 15 * time.Minute,
		PingTimeout:     10 * time.Second,
	}
}

// Connect opens and pings a PostgreSQL connection pool using a standard DSN string.
//
// DSN format:
//
//	postgres://[user]:[password]@[host]:[port]/[database]?sslmode=[disable|require]
//
// It sets default_query_exec_mode=simple_protocol so multi-statement SQL migration files
// work reliably on both direct PostgreSQL and transaction poolers (e.g., Supabase/PgBouncer).
func Connect(ctx context.Context, databaseURL string, opts ...Options) (*sql.DB, error) {
	cfg := DefaultOptions()
	if len(opts) > 0 {
		o := opts[0]
		if o.MaxOpenConns > 0 {
			cfg.MaxOpenConns = o.MaxOpenConns
		}
		if o.MaxIdleConns >= 0 {
			cfg.MaxIdleConns = o.MaxIdleConns
		}
		if o.ConnMaxLifetime > 0 {
			cfg.ConnMaxLifetime = o.ConnMaxLifetime
		}
		if o.ConnMaxIdleTime > 0 {
			cfg.ConnMaxIdleTime = o.ConnMaxIdleTime
		}
		if o.PingTimeout > 0 {
			cfg.PingTimeout = o.PingTimeout
		}
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	query := parsedURL.Query()
	// Migration files may contain multiple SQL statements per file.
	if query.Get("default_query_exec_mode") == "" {
		query.Set("default_query_exec_mode", "simple_protocol")
	}
	parsedURL.RawQuery = query.Encode()

	db, err := dbx.Connect(ctx, "pgx", parsedURL.String(),
		dbx.WithMaxOpenConns(cfg.MaxOpenConns),
		dbx.WithMaxIdleConns(cfg.MaxIdleConns),
		dbx.WithConnMaxLifetime(cfg.ConnMaxLifetime),
		dbx.WithConnMaxIdleTime(cfg.ConnMaxIdleTime),
		dbx.WithPingTimeout(cfg.PingTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return db, nil
}

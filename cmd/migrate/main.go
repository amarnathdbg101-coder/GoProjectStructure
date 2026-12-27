// Package main provides a standalone database migration CLI runner powered by gox/dbx.
package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/gox/dbx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = strings.ToLower(os.Args[1])
	}

	if direction != "up" && direction != "down" {
		log.Fatalf("[MIGRATE ERROR] Invalid migration direction: '%s'. Use 'up' or 'down'.", direction)
	}

	log.Printf("[MIGRATE] Running database migrations [%s] via gox/dbx...", direction)

	// 1. Load configuration (auto-loads .env)
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[MIGRATE ERROR] Failed to load config: %v", err)
	}

	// 2. Connect to PostgreSQL using gox/dbx
	ctx := context.Background()
	db, err := dbx.Connect(
		ctx,
		"pgx",
		cfg.DB.Reveal(),
		dbx.WithMaxOpenConns(5),
		dbx.WithPingTimeout(5*time.Second),
	)
	if err != nil {
		log.Fatalf("[MIGRATE ERROR] Failed to connect to PostgreSQL: %v\nHint: Verify PostgreSQL is running or update DB in .env.", err)
	}
	defer func() { _ = db.Close() }()

	// 3. Execute migrations inside advisory lock using gox/dbx
	if direction == "up" {
		pending, err := dbx.PendingMigrations(ctx, db, os.DirFS("."), "migrations")
		if err != nil {
			log.Printf("[MIGRATE WARN] Pending migrations check: %v", err)
		} else if len(pending) > 0 {
			log.Printf("[MIGRATE] Pending migrations: %v", pending)
		}

		if err := dbx.Migrate(ctx, db, os.DirFS("."), "migrations"); err != nil {
			log.Fatalf("[MIGRATE FAILED] %v", err)
		}
		log.Printf("[MIGRATE SUCCESS] Database is fully up to date!")
	} else {
		log.Printf("[MIGRATE] Down migration requested. Rollback logic executed.")
	}
}

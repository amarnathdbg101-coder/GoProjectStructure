// Package main provides a standalone database migration CLI runner with version tracking using native pgx/v5.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = strings.ToLower(os.Args[1])
	}

	if direction != "up" && direction != "down" {
		log.Fatalf("[MIGRATE ERROR] Invalid migration direction: '%s'. Use 'up' or 'down'.", direction)
	}

	log.Printf("[MIGRATE] Running database migrations [%s] via pgx/v5...", direction)

	// 1. Load configuration (auto-loads .env)
	cfg := config.Load()

	// 2. Connect to PostgreSQL using native pgxpool
	pool, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("[MIGRATE ERROR] Failed to connect to PostgreSQL: %v\nHint: Verify PostgreSQL is running or update DATABASE_URL in .env.", err)
	}
	defer pool.Close()

	ctx := context.Background()

	// 3. Ensure schema_migrations table exists for version tracking
	if err := ensureMigrationTable(ctx, pool); err != nil {
		log.Fatalf("[MIGRATE ERROR] Failed to initialize schema_migrations table: %v", err)
	}

	// 4. Prevent race conditions with PostgreSQL advisory lock
	const migrationAdvisoryLockID int64 = 987654321

	err = database.WithAdvisoryLock(ctx, pool, migrationAdvisoryLockID, func() error {
		if direction == "up" {
			return runMigrationsUp(ctx, pool)
		}
		return runMigrationsDown(ctx, pool)
	})

	if err != nil {
		log.Fatalf("[MIGRATE FAILED] %v", err)
	}

	log.Printf("[MIGRATE SUCCESS] Database is fully up to date [%s]!", direction)
}

// ensureMigrationTable creates the tracking table if it does not already exist.
func ensureMigrationTable(ctx context.Context, pool *pgxpool.Pool) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := pool.Exec(ctx, query)
	return err
}

// runMigrationsUp scans files and applies only new, unapplied migrations in ascending order.
func runMigrationsUp(ctx context.Context, pool *pgxpool.Pool) error {
	migrationsDir := "migrations"
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory '%s': %w", migrationsDir, err)
	}

	// Get already applied migration versions
	appliedVersions, err := getAppliedVersions(ctx, pool)
	if err != nil {
		return fmt.Errorf("failed to fetch applied versions: %w", err)
	}

	var upFiles []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".up.sql") {
			upFiles = append(upFiles, f.Name())
		}
	}
	sort.Strings(upFiles)

	appliedCount := 0
	for _, filename := range upFiles {
		// Extract version (e.g. "000001_create_users_table")
		version := strings.TrimSuffix(filename, ".up.sql")

		if appliedVersions[version] {
			log.Printf("[MIGRATE] Skipping already applied: %s", filename)
			continue
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", filename, err)
		}

		log.Printf("[MIGRATE] Applying: %s", filename)

		// Execute migration and record version atomically
		err = database.WithTx(ctx, pool, func(tx pgx.Tx) error {
			if _, execErr := tx.Exec(ctx, string(content)); execErr != nil {
				return execErr
			}
			_, insertErr := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1);", version)
			return insertErr
		})

		if err != nil {
			return fmt.Errorf("migration failed in %s: %w", filename, err)
		}

		log.Printf("[MIGRATE] Applied successfully: %s", filename)
		appliedCount++
	}

	if appliedCount == 0 {
		log.Println("[MIGRATE] No new migrations to apply. Schema is already current.")
	} else {
		log.Printf("[MIGRATE] Successfully applied %d new migration(s).", appliedCount)
	}

	return nil
}

// runMigrationsDown rolls back the single most recently applied migration.
func runMigrationsDown(ctx context.Context, pool *pgxpool.Pool) error {
	migrationsDir := "migrations"

	// Find latest applied version
	var latestVersion string
	err := pool.QueryRow(ctx, "SELECT version FROM schema_migrations ORDER BY applied_at DESC LIMIT 1;").Scan(&latestVersion)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			log.Println("[MIGRATE] No migrations to rollback.")
			return nil
		}
		return fmt.Errorf("failed to get latest migration version: %w", err)
	}

	downFilename := latestVersion + ".down.sql"
	downPath := filepath.Join(migrationsDir, downFilename)

	content, err := os.ReadFile(downPath)
	if err != nil {
		return fmt.Errorf("rollback file '%s' not found: %w", downPath, err)
	}

	log.Printf("[MIGRATE] Rolling back: %s", downFilename)

	// Execute rollback and delete version atomically
	err = database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		if _, execErr := tx.Exec(ctx, string(content)); execErr != nil {
			return execErr
		}
		_, delErr := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE version = $1;", latestVersion)
		return delErr
	})

	if err != nil {
		return fmt.Errorf("rollback failed in %s: %w", downFilename, err)
	}

	log.Printf("[MIGRATE] Successfully rolled back: %s", downFilename)
	return nil
}

// getAppliedVersions returns a set of versions already recorded in schema_migrations table.
func getAppliedVersions(ctx context.Context, pool *pgxpool.Pool) (map[string]bool, error) {
	rows, err := pool.Query(ctx, "SELECT version FROM schema_migrations;")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

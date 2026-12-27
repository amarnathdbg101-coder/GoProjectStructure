package migration

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/amarnathdbg101-coder/gox/dbx"
)

const advisoryLockKey = "dbx:schema_migrations"

func Up(ctx context.Context, db *sql.DB, files fs.FS) error {
	names, err := migrationNames(files)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return ensureMigrationTable(ctx, db)
	}
	if err := dbx.Migrate(ctx, db, upMigrationsFS{FS: files}, "."); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

type upMigrationsFS struct {
	fs.FS
}

func (files upMigrationsFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(files.FS, name)
	if err != nil {
		return nil, err
	}
	upEntries := make([]fs.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".up.sql") {
			upEntries = append(upEntries, entry)
		}
	}
	return upEntries, nil
}

func migrationNames(files fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		name := entry.Name()
		downName := strings.TrimSuffix(name, ".up.sql") + ".down.sql"
		if _, err := fs.Stat(files, downName); err != nil {
			return nil, fmt.Errorf("migration %s has no readable down migration: %w", name, err)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

func Down(ctx context.Context, db *sql.DB, files fs.FS) error {
	return dbx.WithAdvisoryLock(ctx, db, advisoryLockKey, func(tx *sql.Tx) error {
		if err := ensureMigrationTable(ctx, tx); err != nil {
			return err
		}

		var version string
		err := tx.QueryRowContext(ctx, "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&version)
		if dbx.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find latest applied migration: %w", err)
		}
		if !strings.HasSuffix(version, ".up.sql") {
			return fmt.Errorf("unsupported migration version %q", version)
		}

		downFile := strings.TrimSuffix(version, ".up.sql") + ".down.sql"
		script, err := fs.ReadFile(files, downFile)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", downFile, err)
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("execute migration %s: %w", downFile, err)
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version = $1", version); err != nil {
			return fmt.Errorf("remove migration record %s: %w", version, err)
		}
		return nil
	})
}

func ensureMigrationTable(ctx context.Context, q dbx.Querier) error {
	const query = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`
	if _, err := q.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create migration metadata table: %w", err)
	}
	return nil
}

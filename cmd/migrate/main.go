// Package main provides a standalone database migration CLI runner (up, down, status)
// powered by internal/migration and PostgreSQL advisory locks.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/migration"
	"github.com/amarnathdbg101-coder/GoProjectStructure/migrations"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/database"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = strings.ToLower(os.Args[1])
	}

	if direction != "up" && direction != "down" && direction != "status" {
		log.Fatalf("[MIGRATE ERROR] Invalid command %q. Use 'up', 'down', or 'status'.", direction)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[MIGRATE ERROR] Failed to load config: %v", err)
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DatabaseURL.Reveal(), database.Options{
		MaxOpenConns: 5,
		PingTimeout:  5 * time.Second,
	})
	if err != nil {
		log.Fatalf("[MIGRATE ERROR] Failed to connect to PostgreSQL: %v\nHint: Verify PostgreSQL is running and DATABASE_URL is valid in .env.", err)
	}
	defer func() { _ = db.Close() }()

	switch direction {
	case "up":
		if err := migration.Up(ctx, db, migrations.FS); err != nil {
			log.Fatalf("[MIGRATE FAILED] %v", err)
		}
		log.Println("[MIGRATE SUCCESS] Database is fully up to date.")
	case "down":
		rolledBack, err := migration.Down(ctx, db, migrations.FS)
		if err != nil {
			log.Fatalf("[MIGRATE ROLLBACK FAILED] %v", err)
		}
		if rolledBack == "" {
			log.Println("[MIGRATE] No applied migrations to roll back.")
			return
		}
		log.Printf("[MIGRATE SUCCESS] Rolled back migration: %s", rolledBack)
	case "status":
		statuses, err := migration.Status(ctx, db, migrations.FS)
		if err != nil {
			log.Fatalf("[MIGRATE STATUS FAILED] %v", err)
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		_, _ = fmt.Fprintln(tw, "STATUS\tMIGRATION\tAPPLIED AT")
		_, _ = fmt.Fprintln(tw, "------\t---------\t----------")
		for _, s := range statuses {
			state := "PENDING"
			at := "-"
			if s.Applied && s.AppliedAt != nil {
				state = "APPLIED"
				at = s.AppliedAt.Format(time.RFC3339)
			}
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\n", state, s.Version, at)
		}
		_ = tw.Flush()
	}
}

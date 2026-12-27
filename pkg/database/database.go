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

func Connect(ctx context.Context, databaseURL string) (*sql.DB, error) {
	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	query := parsedURL.Query()
	// Migration files may contain multiple SQL statements per file.
	query.Set("default_query_exec_mode", "simple_protocol")
	parsedURL.RawQuery = query.Encode()

	db, err := dbx.Connect(ctx, "pgx", parsedURL.String(),
		dbx.WithMaxOpenConns(25),
		dbx.WithMaxIdleConns(5),
		dbx.WithConnMaxLifetime(time.Hour),
		dbx.WithConnMaxIdleTime(15*time.Minute),
		dbx.WithPingTimeout(5*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return db, nil
}

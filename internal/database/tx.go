// Package database provides atomic transaction and locking helpers for pgx/v5.
package database

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithTx executes the provided callback function within an atomic pgx transaction.
// Automatically rolls back if an error occurs or on panic, and commits on success.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin pgx transaction: %w", err)
	}

	// Defer safety rollback in case of panic
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.Background())
			slog.Error("transaction rolled back due to panic", "panic", p)
			panic(p)
		}
	}()

	// Execute user callback function
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx err: %v, rollback err: %w", err, rbErr)
		}
		return err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit pgx transaction: %w", err)
	}

	return nil
}

// WithAdvisoryLock executes fn while holding a PostgreSQL application-level advisory lock.
// This prevents race conditions across multiple instances (e.g. running migrations simultaneously).
func WithAdvisoryLock(ctx context.Context, pool *pgxpool.Pool, lockID int64, fn func() error) error {
	// Acquire advisory lock
	_, err := pool.Exec(ctx, "SELECT pg_advisory_lock($1);", lockID)
	if err != nil {
		return fmt.Errorf("failed to acquire pgx advisory lock %d: %w", lockID, err)
	}

	// Ensure lock is released regardless of errors or panics
	defer func() {
		if _, err := pool.Exec(context.Background(), "SELECT pg_advisory_unlock($1);", lockID); err != nil {
			slog.Error("failed to release advisory lock", "lockID", lockID, "err", err)
		}
	}()

	return fn()
}

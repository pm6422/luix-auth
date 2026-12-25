package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool creates a PostgreSQL 18 connection pool tuned for low-memory containers (default maxConns=10).
func NewPool(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
	return NewPoolWithMaxConns(ctx, dbURL, 10)
}

// NewPoolWithMaxConns creates a PostgreSQL 18 connection pool with an explicit max connection cap
// and retries startup pings briefly so containers tolerate PostgreSQL cold starts.
func NewPoolWithMaxConns(ctx context.Context, dbURL string, maxConns int32) (*pgxpool.Pool, error) {
	if maxConns <= 0 {
		maxConns = 10
	}
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("db: parse DB_URL: %w", err)
	}
	cfg.MaxConns = maxConns
	cfg.MinConns = 1
	cfg.MaxConnIdleTime = 2 * time.Minute
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: create pgx pool: %w", err)
	}

	delay := 250 * time.Millisecond
	var pingErr error
	for attempt := 1; attempt <= 5; attempt++ {
		pingErr = pool.Ping(ctx)
		if pingErr == nil {
			return pool, nil
		}
		if attempt == 5 {
			break
		}
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, fmt.Errorf("db: ping postgres: %w", ctx.Err())
		case <-time.After(delay):
			delay *= 2
		}
	}
	pool.Close()
	return nil, fmt.Errorf("db: ping postgres: %w", pingErr)
}

// WithTx runs fn inside a single database transaction and rolls back on error or panic.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(q *Queries, tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("db: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(New(tx), tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: commit tx: %w", err)
	}
	return nil
}

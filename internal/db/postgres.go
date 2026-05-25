package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGPool struct {
	Pool *pgxpool.Pool
}

func NewPGPool(ctx context.Context, databaseURL string) (*PGPool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}

	cfg.MaxConns = 10
	cfg.MinConns = 2
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &PGPool{Pool: pool}, nil
}

// NewPostgres is an alias for NewPGPool.
func NewPostgres(ctx context.Context, databaseURL string) (*PGPool, error) {
	return NewPGPool(ctx, databaseURL)
}

func (p *PGPool) Close() {
	if p != nil && p.Pool != nil {
		p.Pool.Close()
	}
}

func (p *PGPool) Ping(ctx context.Context) error {
	return p.Pool.Ping(ctx)
}

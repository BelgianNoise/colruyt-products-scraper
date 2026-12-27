package database

import (
	"context"
	"errors"
	"fmt"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/env"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotConfigured = errors.New(env.OrchestratorDB + " not set")

type OrchestratorDB struct {
	pool *pgxpool.Pool
}

func OpenOrchestratorDB(ctx context.Context) (*OrchestratorDB, error) {
	conn := env.Get(env.OrchestratorDB)
	if conn == "" {
		return nil, ErrNotConfigured
	}
	pool, err := pgxpool.New(ctx, conn)
	if err != nil {
		return nil, fmt.Errorf("connect to orchestrator database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to orchestrator database: %w", err)
	}
	return &OrchestratorDB{pool: pool}, nil
}

func (o *OrchestratorDB) Close() {
	o.pool.Close()
}

func (o *OrchestratorDB) Ping(ctx context.Context) error {
	return o.pool.Ping(ctx)
}

package database

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	EnvProductsDB     = "DB_CONNECTION_STRING" // user:password@host:port/db, without scheme
	EnvOrchestratorDB = "ORCHESTRATOR_DB_CONNECTION_STRING"
)

var ErrNotConfigured = errors.New(EnvOrchestratorDB + " not set")

type ProductsDB struct {
	pool *pgxpool.Pool
}

func OpenProductsDB(ctx context.Context) (*ProductsDB, error) {
	connectionString := fmt.Sprintf("postgres://%s?sslmode=disable", os.Getenv(EnvProductsDB))
	cfg, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, fmt.Errorf("products database config: %w", err)
	}
	cfg.MaxConns = 5
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect to products database: %w", err)
	}
	return &ProductsDB{pool: pool}, nil
}

func (p *ProductsDB) Close() {
	p.pool.Close()
}

type OrchestratorDB struct {
	pool *pgxpool.Pool
}

func OpenOrchestratorDB(ctx context.Context) (*OrchestratorDB, error) {
	conn := os.Getenv(EnvOrchestratorDB)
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

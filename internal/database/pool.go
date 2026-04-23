package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go-gin-template/internal/config"
)

// NewPool builds a pgx connection pool from application config.
func NewPool(ctx context.Context, cfg *config.Postgres) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	if cfg.PoolMax > 0 {
		poolCfg.MaxConns = cfg.PoolMax
	}
	if cfg.PoolMin > 0 {
		poolCfg.MinConns = cfg.PoolMin
	}
	return pgxpool.NewWithConfig(ctx, poolCfg)
}

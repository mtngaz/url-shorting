package app

import (
	"context"
	"fmt"
	"time"
	"url-shorting/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newPool(cfg *config.Config) (*pgxpool.Pool, error) {
	connStrong := cfg.Database.DBConnectionString()

	poolConfig, err := pgxpool.ParseConfig(connStrong)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.Database.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.Database.ConnMaxLifeTime
	poolConfig.MaxConnIdleTime = cfg.Database.ConnMaxLifeTime

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}



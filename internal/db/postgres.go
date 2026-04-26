package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"webhookrelay/internal/utils"
)

func NewPostgres(databaseURL string) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		utils.Fatal("Failed to parse DB config: %v", err)
	}

	// Optional tuning (good defaults)
	config.MaxConns = 10
	config.MinConns = 2

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		utils.Fatal("Failed to connect to DB: %v", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		utils.Fatal("DB ping failed: %v", err)
	}

	utils.Info("✅ Connected to Postgres")

	return pool
}
package main

import (
	"context"
	"time"

	"webhookrelay/internal/config"
	"webhookrelay/internal/db"
	"webhookrelay/internal/utils"
)

func main() {
	utils.InitLogger()

	utils.Info("starting webhookrelay")

	cfg := config.Load()

	pool := db.NewPostgres(cfg.DatabaseURL)
	defer pool.Close()

	// Test query
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var now time.Time
	err := pool.QueryRow(ctx, "SELECT NOW()").Scan(&now)
	if err != nil {
		utils.Error("db query failed", "error", err)
		return
	}

	utils.Info("db check success", "time", now)

	utils.Info("app started successfully", "port", cfg.Port)
}
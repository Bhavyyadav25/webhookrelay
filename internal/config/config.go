package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"webhookrelay/internal/utils"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func Load() *Config {
	// Load .env file (ignore error in production)
	err := godotenv.Load(".env")

	if err != nil {
		// fallback: try parent directories
		dir, _ := os.Getwd()
		for i := 0; i < 3; i++ {
			dir = filepath.Dir(dir)
			path := filepath.Join(dir, ".env")
			if _, err := os.Stat(path); err == nil {
				godotenv.Load(path)
				break
			}
		}
	}

	cfg := &Config{
		DatabaseURL: getEnv("DATABASE_URL", ""),
		Port:        getEnv("PORT", "8080"),
	}

	if cfg.DatabaseURL == "" {
		utils.Fatal("DATABASE_URL is required")
	}

	utils.Info("config loaded", "port", cfg.Port)

	return cfg
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

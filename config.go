package main

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"
)

type Config struct {
	Addr        string
	DatabaseURL string
	FeeRate     decimal.Decimal
	Location    *time.Location
	PriceEvery  time.Duration
}

func loadConfig() (Config, error) {
	// a missing .env is fine, real env vars still work
	_ = godotenv.Load()

	var cfg Config
	cfg.Addr = getenv("APP_ADDR", "localhost:8080")

	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL is not set")
	}

	rate, err := decimal.NewFromString(getenv("FEE_RATE", "0.0025"))
	if err != nil {
		return cfg, fmt.Errorf("bad FEE_RATE: %w", err)
	}
	cfg.FeeRate = rate

	loc, err := time.LoadLocation(getenv("TIMEZONE", "Asia/Kolkata"))
	if err != nil {
		return cfg, fmt.Errorf("bad TIMEZONE: %w", err)
	}
	cfg.Location = loc

	every, err := time.ParseDuration(getenv("PRICE_INTERVAL", "1h"))
	if err != nil || every <= 0 {
		return cfg, fmt.Errorf("bad PRICE_INTERVAL: %q", os.Getenv("PRICE_INTERVAL"))
	}
	cfg.PriceEvery = every

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr       string
	DatabaseURL    string
	RetryInterval  time.Duration
	PaymentSuccess bool
	ForceOutcome   bool
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	interval, err := time.ParseDuration(getEnv("RETRY_INTERVAL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid RETRY_INTERVAL: %w", err)
	}
	cfg.RetryInterval = interval

	if raw, ok := os.LookupEnv("PAYMENT_FORCE_SUCCESS"); ok {
		cfg.ForceOutcome = true
		cfg.PaymentSuccess = raw == "true" || raw == "1"
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

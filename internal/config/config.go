package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Env string

	// Server
	AppPort   string
	AppSecret string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// Game
	TickRateMs int
}

func Load() (*Config, error) {
	tickRate, err := strconv.Atoi(getEnv("TICK_RATE_MS", "1000"))
	if err != nil {
		return nil, fmt.Errorf("invalid TICK_RATE_MS: %w", err)
	}

	cfg := &Config{
		Env:         getEnv("PBBG_ENV", "dev"),
		AppPort:     getEnv("APP_PORT", "8080"),
		AppSecret:   requireEnv("APP_SECRET"),
		DatabaseURL: requireEnv("DATABASE_URL"),
		RedisURL:    requireEnv("REDIS_URL"),
		TickRateMs:  tickRate,
	}

	return cfg, nil
}

func (c *Config) IsDev() bool {
	return c.Env == "dev"
}

func (c *Config) IsStaging() bool {
	return c.Env == "staging"
}

// getEnv returns the env var or a fallback default.
func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// requireEnv panics at startup if a required env var is missing.
func requireEnv(key string) string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		panic(fmt.Sprintf("required env var %q is not set", key))
	}
	return v
}

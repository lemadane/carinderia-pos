package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Env         string // APP_ENV: development, production
	Addr        string // APP_ADDR: e.g., :8080
	DataDir     string // APP_DATA_DIR: e.g., ./data
	BaseURL     string // APP_BASE_URL: e.g., http://localhost:8080
	LogLevel    string // APP_LOG_LEVEL: debug, info, warn, error
	SeedDemo    bool   // APP_SEED_DEMO: true, false
}

func Load() (*Config, error) {
	cfg := &Config{
		Env:      getEnv("APP_ENV", "development"),
		Addr:     getEnv("APP_ADDR", ":8080"),
		DataDir:  getEnv("APP_DATA_DIR", "./data"),
		BaseURL:  getEnv("APP_BASE_URL", "http://localhost:8080"),
		LogLevel: getEnv("APP_LOG_LEVEL", "info"),
		SeedDemo: getEnvBool("APP_SEED_DEMO", false),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Env != "development" && c.Env != "production" {
		return errors.New("APP_ENV must be 'development' or 'production'")
	}
	if c.Addr == "" {
		return errors.New("APP_ADDR cannot be empty")
	}
	if c.DataDir == "" {
		return errors.New("APP_DATA_DIR cannot be empty")
	}
	if c.BaseURL == "" {
		return errors.New("APP_BASE_URL cannot be empty")
	}
	lvl := strings.ToLower(c.LogLevel)
	if lvl != "debug" && lvl != "info" && lvl != "warn" && lvl != "error" {
		return errors.New("APP_LOG_LEVEL must be 'debug', 'info', 'warn', or 'error'")
	}
	return nil
}

func (c *Config) GetSlogLevel() slog.Level {
	switch strings.ToLower(c.LogLevel) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func getEnv(key, defaultValue string) string {
	if val, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(val)
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}
	val = strings.ToLower(strings.TrimSpace(val))
	return val == "true" || val == "1" || val == "yes"
}

package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/lemadane/carinderia.pos/internal/app"
	"github.com/lemadane/carinderia.pos/internal/config"
)

func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration loading failed: %v", err)
	}

	// 2. Setup structured logging
	logLevel := cfg.GetSlogLevel()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	logger.Info("Starting Carinderia POS SaaS MVP",
		"env", cfg.Env,
		"addr", cfg.Addr,
		"data_dir", cfg.DataDir,
		"log_level", cfg.LogLevel,
	)

	// 3. Initialize application context
	appInstance, err := app.Initialize(cfg, logger)
	if err != nil {
		logger.Error("Application initialization failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		logger.Info("Shutting down databases and cleaning resources...")
		if err := appInstance.Close(); err != nil {
			logger.Error("Error during resource cleanup", "error", err)
		} else {
			logger.Info("Cleanup completed successfully.")
		}
	}()

	// 4. Run server with graceful shutdown integration
	if err := appInstance.Router.Run(cfg.Addr); err != nil {
		logger.Error("Web server terminated with error", "error", err)
		os.Exit(1)
	}

	logger.Info("Server stopped gracefully.")
}

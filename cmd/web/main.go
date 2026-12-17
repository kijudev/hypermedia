// Command web runs the app's HTTP server with its background workers.
package main

import (
	"context"
	"log/slog"
	"os"

	"hypermedia/internal/app"
	"hypermedia/internal/config"
	"hypermedia/pkg/logging"
)

func main() {
	if err := start(); err != nil {
		slog.Error("exit", logging.Err(err))
		os.Exit(1)
	}
}

func start() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(cfg.Log)
	slog.SetDefault(logger)

	ctx := context.Background()

	a, err := app.New(ctx, cfg, logger)
	if err != nil {
		return err
	}

	defer a.Close()

	return a.Run(ctx)
}

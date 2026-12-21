// Command web runs the app's HTTP server with its background workers.
package main

import (
	"context"
	"log/slog"
	"os"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/run"
	"hypermedia/pkg/web"
)

func main() {
	if err := start(); err != nil {
		slog.Error("exit", logging.Err(err))
		os.Exit(1)
	}
}

func start() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	logger := logging.NewLogger(logging.Options{
		Levels: cfg.Log.Levels,
		Format: cfg.Log.Format,
		Source: cfg.Log.Source,
	})
	slog.SetDefault(logger)

	// fail cancels ctx with a cause when a service fails while running.
	ctx, fail := context.WithCancelCause(context.Background())
	defer fail(nil)

	a, err := newApp(ctx, cfg, logger)
	if err != nil {
		return err
	}

	defer a.Close()

	logger.InfoContext(ctx, "starting", "mode", cfg.Mode)

	if cfg.SecretGenerated {
		logger.WarnContext(ctx, "SECRET_KEY not set: using a random one; flash messages won't survive a restart")
	}

	server := web.NewServer(web.ServerOptions{
		Addr:    cfg.Server.Addr,
		Handler: a.Handler(),
		Logger:  logging.Module(logger, "http"),
		Fail:    fail,
	})

	// Each service is started after what it uses and stopped before it:
	// requests publish events and enqueue jobs, jobs publish events.
	return run.Run(ctx, run.Options{ShutdownTimeout: cfg.ShutdownTimeout, Logger: logger},
		a.Bus,
		a.Jobs,
		server,
	)
}

package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/internal/config"
	"hypermedia/pkg/events"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/migrate"
	"hypermedia/pkg/run"
	"hypermedia/pkg/sqlite"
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

	logger := logging.New(logging.Options{
		Format: cfg.LogFormat,
		Levels: cfg.LogLevels,
		Source: cfg.LogSource,
	})
	slog.SetDefault(logger)

	ctx := context.Background()

	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}

	defer db.Close()

	// Each module's migrations are added here as it lands, in dependency order.
	applied, err := migrate.Up(ctx, db.Write,
		migrate.Module{Name: "jobs", FS: jobs.Migrations},
	)
	for _, m := range applied {
		logger.Info("migrated", "module", m.Module, "file", m.Path, "took", m.Duration)
	}

	if err != nil {
		return err
	}

	bus := events.New(events.Options{Logger: logging.Module(logger, "events")})

	queue := jobs.New(db, jobs.Options{
		Workers:    cfg.JobWorkers,
		KeepDone:   cfg.JobsKeepDone,
		KeepFailed: cfg.JobsKeepFailed,
		Logger:     logging.Module(logger, "jobs"),
	})

	// Modules subscribe to the bus and register job handlers here, before
	// run.Run starts them.

	server := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           routes(db),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(logging.Module(logger, "http").Handler(), slog.LevelError),
	}

	logger.Info("listening", "addr", cfg.ServerAddr, "mode", cfg.AppMode)

	// Started in this order, stopped in reverse: whatever depends on another
	// component comes after it.
	return run.Run(ctx, run.Options{ShutdownTimeout: cfg.ShutdownTimeout, Logger: logging.Module(logger, "run")},
		run.Component{Name: "events", Run: bus.Run},
		run.Component{Name: "jobs", Run: queue.Run},
		run.Component{Name: "http", Run: run.HTTPServer(server)},
	)
}

func routes(db *sqlite.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		Index().Render(r.Context(), w)
	})

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		var version string
		if err := db.Read.QueryRowContext(r.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			slog.ErrorContext(r.Context(), "hello", logging.Err(err))

			return
		}

		sse := datastar.NewSSE(w, r)
		sse.PatchElementTempl(Hello(version))
	})

	return mux
}

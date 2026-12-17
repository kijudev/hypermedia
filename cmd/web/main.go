package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/internal/config"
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
	applied, err := migrate.Up(ctx, db.Write)
	for _, m := range applied {
		logger.Info("migrated", "module", m.Module, "file", m.Path, "took", m.Duration)
	}

	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           routes(db),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(logging.Module(logger, "http").Handler(), slog.LevelError),
	}

	logger.Info("listening", "addr", cfg.ServerAddr, "mode", cfg.AppMode)

	// The server gets most of the shutdown time, so run.Run doesn't give up on
	// it while it is still closing connections.
	return run.Run(ctx, run.Options{ShutdownTimeout: cfg.ShutdownTimeout, Logger: logging.Module(logger, "run")},
		run.Component{Name: "http", Run: run.HTTPServer(srv, cfg.ShutdownTimeout*8/10)},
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

// Package app wires the application together: database, migrations,
// event bus, job queue, modules and the HTTP server.
package app

import (
	"context"
	"log/slog"
	"net/http"

	"hypermedia/internal/config"
	"hypermedia/internal/web"
	"hypermedia/pkg/events"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/migrate"
	"hypermedia/pkg/run"
	"hypermedia/pkg/sqlite"
)

type App struct {
	cfg    config.Config
	log    *slog.Logger
	db     *sqlite.DB
	bus    *events.Bus
	jobs   *jobs.Queue
	server *http.Server
}

// New opens the database, applies migrations and wires every module. Close
// releases what New opened.
func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	db, err := sqlite.Open(ctx, cfg.DB.Path)
	if err != nil {
		return nil, err
	}

	a := &App{cfg: cfg, log: logger, db: db}

	if err := a.migrate(ctx); err != nil {
		_ = db.Close()

		return nil, err
	}

	a.bus = events.New(events.Options{Logger: logging.Module(logger, "events")})

	jobsOpts := cfg.Jobs
	jobsOpts.Logger = logging.Module(logger, "jobs")
	a.jobs = jobs.New(db, jobsOpts)

	a.registerEventHandlers()
	a.registerJobHandlers()

	a.server = &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           web.Handler(web.Deps{DB: db, Log: logging.Module(logger, "web")}),
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logging.Module(logger, "http").Handler(), slog.LevelError),
	}

	return a, nil
}

// Run starts every component and blocks until shutdown.
func (a *App) Run(ctx context.Context) error {
	a.log.InfoContext(ctx, "listening", "addr", a.cfg.Server.Addr, "mode", a.cfg.Mode)

	// Started in this order, stopped in reverse: whatever depends on another
	// component comes after it.
	return run.Run(ctx, run.Options{ShutdownTimeout: a.cfg.ShutdownTimeout, Logger: logging.Module(a.log, "run")},
		run.Component{Name: "events", Run: a.bus.Run},
		run.Component{Name: "jobs", Run: a.jobs.Run},
		run.Component{Name: "http", Run: run.HTTPServer(a.server)},
	)
}

func (a *App) Close() error {
	return a.db.Close()
}

func (a *App) migrate(ctx context.Context) error {
	applied, err := migrate.Up(ctx, a.db.Write, a.migrations()...)
	for _, m := range applied {
		a.log.InfoContext(ctx, "migrated", "module", m.Module, "file", m.Path, "took", m.Duration)
	}

	return err
}

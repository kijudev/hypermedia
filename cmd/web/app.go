package main

import (
	"context"
	"log/slog"
	"net/http"

	"hypermedia/pkg/events"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/migrate"
	"hypermedia/pkg/sqlite"
)

type App struct {
	DB   *sqlite.DB
	Bus  *events.Bus
	Jobs *jobs.Queue
	log  *slog.Logger
}

func newApp(ctx context.Context, cfg Config, logger *slog.Logger) (*App, error) {
	db, err := sqlite.Open(ctx, cfg.DB.Path)
	if err != nil {
		return nil, err
	}

	a := &App{DB: db, log: logger}

	if err := a.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	a.Bus = events.New(events.Options{Logger: logging.Module(logger, "events")})

	a.Jobs = jobs.New(jobs.Options{
		DB:         db,
		Logger:     logging.Module(logger, "jobs"),
		Workers:    cfg.Jobs.Workers,
		KeepDone:   cfg.Jobs.KeepDone,
		KeepFailed: cfg.Jobs.KeepFailed,
	})

	a.registerEventHandlers()
	a.registerJobHandlers()

	return a, nil
}

// Handler returns the app's HTTP routes.
func (a *App) Handler() http.Handler {
	return routes(routesDeps{DB: a.DB, Log: logging.Module(a.log, "web")})
}

func (a *App) Close() error {
	return a.DB.Close()
}

func (a *App) migrate(ctx context.Context) error {
	applied, err := migrate.Up(ctx, a.DB.Write, a.migrations()...)
	for _, m := range applied {
		a.log.InfoContext(ctx, "migrated", "module", m.Module, "file", m.Path, "took", m.Duration)
	}

	return err
}

// Modules plug in below: their migrations in dependency order, their event
// and job handlers in the register functions.

func (a *App) migrations() []migrate.Module {
	return []migrate.Module{
		{Name: "jobs", FS: jobs.Migrations},
	}
}

// registerEventHandlers subscribes event handlers before run starts the bus and the queue.
func (a *App) registerEventHandlers() {}

// registerJobHandlers registers job handlers and recurring jobs, before run starts the queue.
func (a *App) registerJobHandlers() {}

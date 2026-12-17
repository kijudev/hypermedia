package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"hypermedia/pkg/auth"
	"hypermedia/pkg/events"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/migrate"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/sqlite"
)

type App struct {
	DB   *sqlite.DB
	Bus  *events.Bus
	Jobs *jobs.Queue
	Auth *auth.Service
	log  *slog.Logger

	sessionMaxAge time.Duration // for the session cookie
}

func newApp(ctx context.Context, cfg Config, logger *slog.Logger) (*App, error) {
	db, err := sqlite.Open(ctx, cfg.DB.Path)
	if err != nil {
		return nil, err
	}

	a := &App{DB: db, log: logger, sessionMaxAge: cfg.Auth.SessionMaxAge}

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

	a.Auth = auth.NewService(auth.Options{
		DB:   db,
		Repo: auth.NewSQLiteRepo(db.Conn()),
		Passwords: secure.NewPasswords(secure.PasswordOptions{
			Memory:  cfg.Auth.Argon2Memory,
			Time:    cfg.Auth.Argon2Time,
			Threads: cfg.Auth.Argon2Threads,
		}),
		Publisher:   a.Bus,
		Logger:      logging.Module(logger, "auth"),
		IdleTimeout: cfg.Auth.SessionIdleTimeout,
		MaxAge:      cfg.Auth.SessionMaxAge,
	})

	a.registerEventHandlers()
	a.registerJobHandlers()

	return a, nil
}

// Handler returns the app's HTTP routes.
func (a *App) Handler() http.Handler {
	return routes(routesDeps{
		DB:            a.DB,
		Auth:          a.Auth,
		SessionMaxAge: a.sessionMaxAge,
		Log:           logging.Module(a.log, "web"),
	})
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
		{Name: "auth", FS: auth.Migrations},
	}
}

// registerEventHandlers subscribes event handlers before run starts the bus and the queue.
func (a *App) registerEventHandlers() {}

// registerJobHandlers registers job handlers and recurring jobs, before run starts the queue.
func (a *App) registerJobHandlers() {
	jobs.Handle(a.Jobs, "sweep-sessions", func(ctx context.Context, _ auth.SweepSessions) error {
		_, err := a.Auth.SweepSessions(ctx)

		return err
	})
	jobs.Every(a.Jobs, sessionSweepInterval, auth.SweepSessions{})
}

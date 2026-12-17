// Package config holds this app's settings, grouped by area. Groups that
// configure a package use that package's Options type, so wiring is
// jobs.New(db, cfg.Jobs).
package config

import (
	"errors"
	"log/slog"
	"time"

	"hypermedia/pkg/env"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/run"
)

var errLogLevel = errors.New("must be like info or info,jobs=debug (levels: trace, debug, info, warn, error)")

type AppMode string

const (
	AppModeDev  AppMode = "dev"
	AppModeProd AppMode = "prod"
)

type Config struct {
	Mode            AppMode
	ShutdownTimeout time.Duration
	Server          Server
	DB              DB
	Log             logging.Options
	Jobs            jobs.Options
}

type Server struct {
	Addr string
}

type DB struct {
	Path string
}

// Load reads settings from the environment, falling back to .env, and
// reports every bad one at once.
func Load() (Config, error) {
	src, err := env.FromOS(dotenvFile)
	if err != nil {
		return Config{}, err
	}

	mode := env.OneOf(src, "APP_MODE", AppModeDev, AppModeDev, AppModeProd)

	cfg := Config{
		Mode:            mode,
		ShutdownTimeout: src.Duration("SHUTDOWN_TIMEOUT", run.DefaultShutdownTimeout),
		Server:          Server{Addr: src.String("SERVER_ADDR", defaultServerAddr)},
		DB:              DB{Path: src.String("DB_PATH", defaultDBPath)},
		Log:             loadLog(src, mode),
		Jobs:            loadJobs(src),
	}

	if err := src.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// loadLog defaults to readable output in dev and JSON without source in prod.
func loadLog(src *env.Source, mode AppMode) logging.Options {
	format, source := logging.FormatPretty, true
	if mode == AppModeProd {
		format, source = logging.FormatJSON, false
	}

	return logging.Options{
		Levels: env.Parse(src, "LOG_LEVEL", logging.Levels{Default: slog.LevelInfo}, errLogLevel, logging.ParseLevels),
		Format: env.OneOf(src, "LOG_FORMAT", format, logging.FormatPretty, logging.FormatText, logging.FormatJSON),
		Source: src.Bool("LOG_SOURCE", source),
	}
}

func loadJobs(src *env.Source) jobs.Options {
	return jobs.Options{
		Workers:    src.Int("JOBS_WORKERS", jobs.DefaultWorkers),
		KeepDone:   src.Duration("JOBS_KEEP_DONE", jobs.DefaultKeepDone),
		KeepFailed: src.Duration("JOBS_KEEP_FAILED", jobs.DefaultKeepFailed),
	}
}

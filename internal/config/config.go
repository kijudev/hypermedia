// Package config holds this app's settings.
package config

import (
	"errors"
	"log/slog"
	"time"

	"hypermedia/pkg/config"
	"hypermedia/pkg/logging"
)

var errLogLevel = errors.New("must be like info or info,jobs=debug (levels: trace, debug, info, warn, error)")

type AppMode string

const (
	AppModeDev  AppMode = "dev"
	AppModeProd AppMode = "prod"
)

type Config struct {
	AppMode         AppMode
	ServerAddr      string
	DBPath          string
	LogLevels       logging.Levels
	LogFormat       logging.Format
	LogSource       bool
	ShutdownTimeout time.Duration
	JobWorkers      int
	JobsKeepDone    time.Duration
	JobsKeepFailed  time.Duration
}

func Load() (Config, error) {
	env, err := config.FromOS(".env")
	if err != nil {
		return Config{}, err
	}

	mode := config.OneOf(env, "APP_MODE", AppModeDev, AppModeDev, AppModeProd)

	// Defaults follow the mode: readable in dev, JSON without source in prod.
	format, source := logging.FormatPretty, true
	if mode == AppModeProd {
		format, source = logging.FormatJSON, false
	}

	defaultLevels := logging.Levels{Default: slog.LevelInfo}

	cfg := Config{
		AppMode:    mode,
		ServerAddr: env.String("SERVER_ADDR", ":8080"),
		DBPath:     env.String("DB_PATH", "app.db"),
		LogLevels:  config.Parse(env, "LOG_LEVEL", defaultLevels, errLogLevel, logging.ParseLevels),
		LogFormat: config.OneOf(env, "LOG_FORMAT", format,
			logging.FormatPretty, logging.FormatText, logging.FormatJSON),
		LogSource:       env.Bool("LOG_SOURCE", source),
		ShutdownTimeout: env.Duration("SHUTDOWN_TIMEOUT", 10*time.Second),
		JobWorkers:      env.Int("JOB_WORKERS", 4),
		JobsKeepDone:    env.Duration("JOBS_KEEP_DONE", 7*24*time.Hour),
		JobsKeepFailed:  env.Duration("JOBS_KEEP_FAILED", 30*24*time.Hour),
	}

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

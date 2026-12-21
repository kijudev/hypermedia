package main

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"hypermedia/pkg/auth"
	"hypermedia/pkg/env"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/run"
	"hypermedia/pkg/secure"
)

var (
	errLogLevel = errors.New("must be like info or info,jobs=debug (levels: trace, debug, info, warn, error)")
	errUint32   = errors.New("must be a whole number from 1 to 4294967295")
	errUint8    = errors.New("must be a whole number from 1 to 255")
	errSecret   = fmt.Errorf("must be at least %d bytes; make one with: openssl rand -base64 48", secure.SecretMinLen)
)

type AppMode string

const (
	AppModeDev  AppMode = "dev"
	AppModeProd AppMode = "prod"
)

type Config struct {
	Mode            AppMode
	Secret          Secret // signs cookies; never log it
	SecretGenerated bool   // dev without SECRET_KEY: made up at startup
	ShutdownTimeout time.Duration
	Server          ServerConfig
	DB              DBConfig
	Log             LogConfig
	Jobs            JobsConfig
	Auth            AuthConfig
}

// Secret is the app's secret key. It prints as a placeholder, so a logged
// Config can't leak it.
type Secret []byte

func (Secret) String() string { return "[secret]" }

// LogValue keeps slog from printing the bytes.
func (Secret) LogValue() slog.Value { return slog.StringValue("[secret]") }

type ServerConfig struct {
	Addr string
}

type DBConfig struct {
	Path string
}

type LogConfig struct {
	Levels logging.Levels
	Format logging.Format
	Source bool // add file:line to log lines
}

type JobsConfig struct {
	Workers    int
	KeepDone   time.Duration
	KeepFailed time.Duration
}

type AuthConfig struct {
	SessionIdleTimeout time.Duration
	SessionMaxAge      time.Duration
	Argon2Memory       uint32 // KiB
	Argon2Time         uint32
	Argon2Threads      uint8
}

// loadConfig reads settings from the environment, falling back to .env, and
// reports every bad one at once.
func loadConfig() (Config, error) {
	src, err := env.LoadFromOS(dotenvFile)
	if err != nil {
		return Config{}, err
	}

	mode := env.OneOf(src, "APP_MODE", AppModeDev, AppModeDev, AppModeProd)

	cfg := Config{
		Mode:            mode,
		Secret:          loadSecret(src, mode),
		ShutdownTimeout: src.Duration("SHUTDOWN_TIMEOUT", run.DefaultShutdownTimeout),
		Server:          ServerConfig{Addr: src.String("SERVER_ADDR", defaultServerAddr)},
		DB:              DBConfig{Path: src.String("DB_PATH", defaultDBPath)},
		Log:             loadLog(src, mode),
		Jobs:            loadJobs(src),
		Auth:            loadAuth(src),
	}

	if err := src.Err(); err != nil {
		return Config{}, err
	}

	if cfg.Secret == nil {
		cfg.Secret = Secret(secure.GenerateToken())
		cfg.SecretGenerated = true
	}

	return cfg, nil
}

// loadSecret reads SECRET_KEY: required in prod. In dev a missing key is
// made up at startup (Config.SecretGenerated), so flashes and other signed
// values don't survive a restart.
func loadSecret(src *env.Source, mode AppMode) Secret {
	if mode == AppModeProd {
		return env.MustParse(src, "SECRET_KEY", errSecret, parseSecret)
	}

	return env.Parse(src, "SECRET_KEY", nil, errSecret, parseSecret)
}

func parseSecret(s string) (Secret, error) {
	if len(s) < secure.SecretMinLen {
		return nil, secure.ErrSecretTooShort
	}

	return Secret(s), nil
}

// loadLog defaults to readable output in dev and JSON without source in prod.
func loadLog(src *env.Source, mode AppMode) LogConfig {
	format, source := logging.FormatPretty, true
	if mode == AppModeProd {
		format, source = logging.FormatJSON, false
	}

	return LogConfig{
		Levels: env.Parse(src, "LOG_LEVEL", logging.Levels{Default: slog.LevelInfo}, errLogLevel, logging.ParseLevels),
		Format: env.OneOf(src, "LOG_FORMAT", format, logging.FormatPretty, logging.FormatText, logging.FormatJSON),
		Source: src.Bool("LOG_SOURCE", source),
	}
}

func loadJobs(src *env.Source) JobsConfig {
	return JobsConfig{
		Workers:    src.Int("JOBS_WORKERS", jobs.DefaultWorkers),
		KeepDone:   src.Duration("JOBS_KEEP_DONE", jobs.DefaultKeepDone),
		KeepFailed: src.Duration("JOBS_KEEP_FAILED", jobs.DefaultKeepFailed),
	}
}

func loadAuth(src *env.Source) AuthConfig {
	return AuthConfig{
		SessionIdleTimeout: src.Duration("SESSION_IDLE_TIMEOUT", auth.DefaultIdleTimeout),
		SessionMaxAge:      src.Duration("SESSION_MAX_AGE", auth.DefaultMaxAge),
		Argon2Memory:       env.Parse(src, "ARGON2_MEMORY", uint32(secure.DefaultArgon2Memory), errUint32, parseUint[uint32]),
		Argon2Time:         env.Parse(src, "ARGON2_TIME", uint32(secure.DefaultArgon2Time), errUint32, parseUint[uint32]),
		Argon2Threads:      env.Parse(src, "ARGON2_THREADS", uint8(secure.DefaultArgon2Threads), errUint8, parseUint[uint8]),
	}
}

// parseUint parses a whole number from 1 to T's maximum.
func parseUint[T uint8 | uint32](s string) (T, error) {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, err
	}

	if n == 0 || n > uint64(^T(0)) {
		return 0, strconv.ErrRange
	}

	return T(n), nil
}

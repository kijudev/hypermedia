package config

import "time"

// dotenvFile is read for settings not set in the real environment.
const dotenvFile = ".env"

// Defaults for settings not set anywhere. Job defaults come from pkg/jobs.
const (
	defaultServerAddr      = ":8080"
	defaultDBPath          = "app.db"
	defaultShutdownTimeout = 10 * time.Second
)

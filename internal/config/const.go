package config

// dotenvFile is read for settings not set in the real environment.
const dotenvFile = ".env"

// Defaults for settings not set anywhere; package defaults (jobs, run) come
// from those packages.
const (
	defaultServerAddr = ":8080"
	defaultDBPath     = "app.db"
)

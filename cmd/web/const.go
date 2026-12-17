package main

import "time"

// dotenvFile is read for settings not set in the real environment.
const dotenvFile = ".env"

// Defaults for settings not set anywhere; package defaults (run, jobs, auth)
// come from those packages.
const (
	defaultServerAddr = ":8080"
	defaultDBPath     = "app.db"
)

// sessionSweepInterval is how often expired sessions are deleted.
const sessionSweepInterval = time.Hour

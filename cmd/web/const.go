package main

import "time"

// dotenvFile is read for settings not set in the real environment.
const dotenvFile = ".env"

// Defaults for settings not set anywhere; package defaults (jobs) come from
// those packages.
const (
	defaultShutdownTimeout = 10 * time.Second
	defaultServerAddr      = ":8080"
	defaultDBPath          = "app.db"
)

// HTTP server limits.
const (
	// readHeaderTimeout bounds how long a client may take to send headers,
	// against slow-loris connections.
	readHeaderTimeout = 10 * time.Second

	// idleTimeout closes keep-alive connections that sit unused.
	idleTimeout = 2 * time.Minute
)

// sessionSweepInterval is how often expired sessions are deleted.
const sessionSweepInterval = time.Hour

package main

import "time"

const dotenvFile = ".env"

const defaultAdminName = "Admin"

const (
	defaultServerAddr = ":8080"
	defaultDBPath     = "app.db"
)

const sessionSweepInterval = time.Hour

const galleryPrefix = "/dev/ui"

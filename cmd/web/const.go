package main

import "time"

// HTTP server limits.
const (
	// readHeaderTimeout bounds how long a client may take to send headers,
	// against slow-loris connections.
	readHeaderTimeout = 10 * time.Second

	// idleTimeout closes keep-alive connections that sit unused.
	idleTimeout = 2 * time.Minute
)

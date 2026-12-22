package sqlite

import "time"

const (
	busyTimeout = 5 * time.Second

	// writerConns is 1: SQLite allows one writer at a time, so writes queue
	// in Go instead of failing with "database is locked".
	writerConns    = 1
	minReaderConns = 4
)

package sqlite

import "time"

const (
	// busyTimeout is how long a connection waits for a lock before failing.
	busyTimeout = 5 * time.Second

	// writerConns is 1: SQLite allows one writer at a time, so writes queue
	// in Go instead of failing with "database is locked".
	writerConns = 1

	// minReaderConns is the smallest reader pool; bigger machines get one per
	// CPU.
	minReaderConns = 4
)

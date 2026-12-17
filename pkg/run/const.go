package run

import "time"

// DefaultShutdownTimeout is Options.ShutdownTimeout when not set.
const DefaultShutdownTimeout = 10 * time.Second

const (
	// deadlinePercent is the share of ShutdownTimeout components aim for
	// (run.Deadline); the rest is slack before Run gives up on them.
	deadlinePercent = 90

	// httpShutdownTimeout is how long HTTPServer waits for requests in flight
	// when used outside Run, where there is no Deadline.
	httpShutdownTimeout = 10 * time.Second
)

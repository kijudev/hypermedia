package events

import "time"

const (
	// DefaultBuffer is each subscriber's queue size.
	DefaultBuffer = 64

	// DefaultDrainTimeout is how long queued events get on shutdown outside
	// run.Run.
	DefaultDrainTimeout = 5 * time.Second
)

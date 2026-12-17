package jobs

import "time"

// Defaults for Options; exported so app config can use the same values.
const (
	DefaultWorkers      = 4
	DefaultPollInterval = time.Second
	DefaultTimeout      = 5 * time.Minute
	DefaultMaxAttempts  = 5
	DefaultKeepDone     = 7 * 24 * time.Hour
	DefaultKeepFailed   = 30 * 24 * time.Hour
)

const (
	// idPrefix is the secure.ID prefix of job IDs.
	idPrefix = "job"

	// everyKeyPrefix makes the unique key that keeps one run of a recurring
	// job waiting: "every:" + kind.
	everyKeyPrefix = "every:"

	// cleanupInterval is how often the built-in cleanup job runs.
	cleanupInterval = time.Hour

	// backoffBase is the first retry delay; each retry doubles it up to
	// backoffMax.
	backoffBase = 10 * time.Second
	backoffMax  = time.Hour

	// backoffMaxShift is the attempt after which doubling would overflow; from
	// there backoffMax applies.
	backoffMaxShift = 20

	// leaseSlack keeps a job locked a little past its timeout, so a handler
	// that is just finishing isn't claimed again by another worker.
	leaseSlack = 30 * time.Second

	// shutdownWait is how long running jobs get on shutdown outside run.Run.
	shutdownWait = 5 * time.Second
)

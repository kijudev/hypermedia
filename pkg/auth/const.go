package auth

import "time"

// Defaults for Options; exported so app config can use the same values.
const (
	DefaultIdleTimeout = 7 * 24 * time.Hour  // a session unused this long ends
	DefaultMaxAge      = 30 * 24 * time.Hour // a session ends this long after login, used or not
	DefaultMaxSessions = 20                  // per user; logging in beyond it ends the least recently seen
)

const (
	// userPrefix and sessionPrefix are the secure.ID prefixes.
	userPrefix    = "usr"
	sessionPrefix = "ses"

	// touchInterval is how stale last_seen_at may get before Authenticate
	// writes it again, so busy users don't cause a write per request. With a
	// short IdleTimeout, IdleTimeout/touchIdleParts is used when smaller, so a
	// session in use never expires for lack of a write.
	touchInterval  = time.Hour
	touchIdleParts = 4

	// emailMaxLen is the longest email address accepted (RFC 5321 path limit).
	emailMaxLen = 254

	// userAgentMaxLen caps the stored User-Agent; longer ones are cut.
	userAgentMaxLen = 512

	// msgFixFields is the form-level message of validation errors.
	msgFixFields = "Please fix the highlighted fields."
)

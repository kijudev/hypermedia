package auth

import "time"

const (
	FieldEmail           = "email"
	FieldName            = "name"
	FieldRole            = "role"
	FieldPassword        = "password"
	FieldCurrentPassword = "current_password"
	FieldNewPassword     = "new_password"
)

const CookieName = "__Host-session"

const (
	DefaultLoginPath = "/login"
	DefaultHomePath  = "/"
)

const (
	DefaultIdleTimeout = 7 * 24 * time.Hour
	DefaultMaxAge      = 30 * 24 * time.Hour
	DefaultMaxSessions = 20 // per user; logging in beyond it ends the least recently seen
)

const (
	userPrefix    = "usr"
	sessionPrefix = "ses"

	// touchInterval is how stale last_seen_at may get before Authenticate
	// writes it again, so busy users don't cause a write per request. With a
	// short IdleTimeout, IdleTimeout/touchIdleParts is used when smaller, so a
	// session in use never expires for lack of a write.
	touchInterval  = time.Hour
	touchIdleParts = 4

	// emailMaxLen is the longest email address accepted (RFC 5321 path limit).
	emailMaxLen     = 254
	nameMaxLen      = 100
	userAgentMaxLen = 512

	// loginFormID and registerFormID are the forms' ids and signal
	// namespaces (JS identifiers).
	loginFormID    = "login"
	registerFormID = "register"
)

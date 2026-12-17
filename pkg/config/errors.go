package config

import "errors"

// Problems with a setting. Each is recorded as "KEY: <error>", so callers can
// match them with errors.Is. They never include the value, which may be a
// secret.
var (
	ErrRequired = errors.New("is required")
	ErrOneOf    = errors.New("must be one of")
	ErrInt      = errors.New("must be an integer")
	ErrBool     = errors.New("must be true or false")
	ErrDuration = errors.New("must be a duration like 5s or 1m30s")
	ErrURL      = errors.New("must be a valid URL")
)

package secure

import "errors"

var (
	ErrSecretTooShort = errors.New("secure: secret key too short")
	ErrPasswordHash   = errors.New("secure: malformed password hash")
)

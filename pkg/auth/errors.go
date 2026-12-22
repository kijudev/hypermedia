package auth

import (
	"errors"

	"hypermedia/pkg/apperr"
)

// Login has one error for an unknown email and a wrong password, so it
// doesn't reveal who has an account.
var (
	errInvalidLogin = apperr.Unauthorized("Invalid email or password.")
	errNoSession    = apperr.Unauthorized("Please log in.")
	errNoSuchSess   = apperr.NotFound("Session not found.")
)

// errNotFound is the repository's, never shown to users.
var errNotFound = errors.New("auth: not found")

const msgFixFields = "Please fix the highlighted fields."

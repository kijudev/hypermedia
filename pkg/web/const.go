package web

import "time"

// DefaultMaxBody is a sensible MaxBody limit for forms and Datastar signals.
const DefaultMaxBody = 1 << 20 // 1 MiB

// Defaults for ServerOptions.
const (
	// DefaultReadHeaderTimeout bounds how long a client may take to send
	// headers, against slow-loris connections.
	DefaultReadHeaderTimeout = 10 * time.Second

	// DefaultIdleTimeout closes keep-alive connections that sit unused.
	DefaultIdleTimeout = 2 * time.Minute
)

const (
	// requestIDHeader carries the request ID in responses.
	requestIDHeader = "X-Request-Id"

	// requestIDPrefix is the secure.ID prefix of request IDs.
	requestIDPrefix = "req"

	// htmlContentType is the Content-Type of pages.
	htmlContentType = "text/html; charset=utf-8"

	// errorSlotClass marks every error slot; an error response clears their
	// contents before filling the failing ones.
	errorSlotClass = "error-slot"

	// formErrorID is the id of the form-level error slot.
	formErrorID = "form-error"

	// fieldErrorPrefix + field name is the id of a field's error slot.
	fieldErrorPrefix = "error-"

	// fallbackFieldMessage is FieldMessage's text for an unknown code.
	fallbackFieldMessage = "This value is not valid."
)

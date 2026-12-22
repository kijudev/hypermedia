package web

import "time"

const DefaultMaxBody = 1 << 20 // 1 MiB

// The error slot contract: templates render slots with these, and
// Renderer.Error fills them (pkg/ui has the slot components).
const (
	// ErrorSlotClass marks every error slot; an error response clears their
	// contents before filling the failing ones.
	ErrorSlotClass = "error-slot"

	// FormHeader carries the id of the form a Datastar request comes from,
	// so its message goes to that form's slot (FormErrorID).
	FormHeader = "X-Form"
	ToastsID   = "ui-toasts"
)

const (
	// DefaultReadHeaderTimeout bounds how long a client may take to send
	// headers, against slow-loris connections.
	DefaultReadHeaderTimeout = 10 * time.Second
	DefaultIdleTimeout       = 2 * time.Minute
)

const (
	requestIDHeader      = "X-Request-Id"
	requestIDPrefix      = "req"
	htmlContentType      = "text/html; charset=utf-8"
	formErrorPrefix      = "form-error-"
	fieldErrorPrefix     = "error-"
	assetHashLen         = 12
	assetVersionParam    = "v"
	assetCacheImmutable  = "public, max-age=31536000, immutable"
	assetCacheRevalidate = "no-cache"
	flashCookie          = "flash"
	flashPurpose         = "flash"

	// flashMaxAge is how long a flash waits for the next page: long enough
	// for a redirect, short enough not to surprise later.
	flashMaxAge          = time.Minute
	fallbackFieldMessage = "This value is not valid."
)

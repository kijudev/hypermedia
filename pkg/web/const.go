package web

import "time"

// DefaultMaxBody is a sensible MaxBody limit for forms and Datastar signals.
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

	// ToastsID is the id of the page's toast container; prefixed, since it
	// must be unique on every page.
	ToastsID = "ui-toasts"
)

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

	// formErrorPrefix + form id is the id of a form's message slot.
	formErrorPrefix = "form-error-"

	// fieldErrorPrefix + field name is the id of a field's error slot.
	fieldErrorPrefix = "error-"

	// assetHashLen is how many hex characters of a file's SHA-256 its
	// asset URL carries.
	assetHashLen = 12

	// assetVersionParam is the query parameter holding an asset's hash.
	assetVersionParam = "v"

	// assetCacheImmutable caches a hashed asset for a year: its URL changes
	// with its content.
	assetCacheImmutable = "public, max-age=31536000, immutable"

	// assetCacheRevalidate makes clients check an asset fetched without
	// (or with an old) hash.
	assetCacheRevalidate = "no-cache"

	// flashCookie carries toasts across a redirect, signed for flashPurpose.
	flashCookie  = "flash"
	flashPurpose = "flash"

	// flashMaxAge is how long a flash waits for the next page: long enough
	// for a redirect, short enough not to surprise later.
	flashMaxAge = time.Minute

	// fallbackFieldMessage is FieldMessage's text for an unknown code.
	fallbackFieldMessage = "This value is not valid."
)

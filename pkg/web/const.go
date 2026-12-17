package web

// DefaultMaxBody is a sensible MaxBody limit for forms and Datastar signals.
const DefaultMaxBody = 1 << 20 // 1 MiB

const (
	// requestIDHeader carries the request ID in responses.
	requestIDHeader = "X-Request-Id"

	// requestIDPrefix is the secure.ID prefix of request IDs.
	requestIDPrefix = "req"
)

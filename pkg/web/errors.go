package web

import (
	"encoding/json"
	"net/http"

	"hypermedia/pkg/apperr"
)

// ErrPanic is what Recover passes to its render func: the panic is already
// logged with its stack, so renderers should not log it again.
var ErrPanic = apperr.Internal("")

// statuses maps error kinds to HTTP statuses; this is the only place kinds
// meet HTTP.
var statuses = map[apperr.Kind]int{
	apperr.KindInternal:     http.StatusInternalServerError,
	apperr.KindInvalid:      http.StatusUnprocessableEntity,
	apperr.KindNotFound:     http.StatusNotFound,
	apperr.KindConflict:     http.StatusConflict,
	apperr.KindUnauthorized: http.StatusUnauthorized,
	apperr.KindForbidden:    http.StatusForbidden,
	apperr.KindUnavailable:  http.StatusServiceUnavailable,
	apperr.KindRateLimited:  http.StatusTooManyRequests,
}

// fallbackMessages are shown when an error has no Message of its own.
var fallbackMessages = map[apperr.Kind]string{
	apperr.KindInternal:     "Something went wrong. Please try again.",
	apperr.KindInvalid:      "Please check your input.",
	apperr.KindNotFound:     "Not found.",
	apperr.KindConflict:     "This conflicts with the current state. Please reload and try again.",
	apperr.KindUnauthorized: "Please log in.",
	apperr.KindForbidden:    "You are not allowed to do this.",
	apperr.KindUnavailable:  "Temporarily unavailable. Please try again later.",
	apperr.KindRateLimited:  "Too many requests. Please wait a moment.",
}

// Status is the HTTP status for err; errors that aren't *apperr.Error are 500.
func Status(err error) int {
	if s, ok := statuses[apperr.KindOf(err)]; ok {
		return s
	}

	return http.StatusInternalServerError
}

// Message is the text to show for err: its apperr Message, or a generic one
// for its kind. Never the error's details.
func Message(err error) string {
	if e, ok := apperr.As(err); ok && e.Message != "" {
		return e.Message
	}

	return fallbackMessages[apperr.KindOf(err)]
}

// Fields are err's field errors, if any.
func Fields(err error) []apperr.FieldError {
	if e, ok := apperr.As(err); ok {
		return e.Fields
	}

	return nil
}

// IsDatastar reports whether r was sent by Datastar's fetch actions. Datastar
// ignores the body of non-200 responses, so errors for it go out as a 200
// with patches.
func IsDatastar(r *http.Request) bool {
	return r.Header.Get("Datastar-Request") == "true"
}

// jsonError is the JSON form of an error response.
type jsonError struct {
	Kind    string              `json:"kind"`
	Message string              `json:"message"`
	Fields  []apperr.FieldError `json:"fields,omitempty"`
}

// WriteJSONError writes err as {"kind", "message", "fields"} with its status.
// Fields are codes and params; the client picks the wording.
func WriteJSONError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(Status(err))

	_ = json.NewEncoder(w).Encode(jsonError{
		Kind:    apperr.KindOf(err).String(),
		Message: Message(err),
		Fields:  Fields(err),
	})
}

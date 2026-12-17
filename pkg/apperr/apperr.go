// Package apperr is the application's error type: a kind from a closed set,
// a message that is safe to show, per-field problems and the wrapped cause.
//
// Errors that are not *Error count as KindInternal, so an unwrapped error
// never leaks details to the user. Mapping kinds to transport codes (HTTP
// status etc.) belongs to the transport layer, not here.
package apperr

import (
	"errors"
	"fmt"
	"strings"
)

type Kind uint8

const (
	KindInternal Kind = iota // zero value: unknown errors are internal
	KindInvalid
	KindNotFound
	KindConflict
	KindUnauthorized
	KindForbidden
	KindUnavailable
	KindRateLimited
)

var kindNames = [...]string{
	KindInternal:     "internal",
	KindInvalid:      "invalid",
	KindNotFound:     "not_found",
	KindConflict:     "conflict",
	KindUnauthorized: "unauthorized",
	KindForbidden:    "forbidden",
	KindUnavailable:  "unavailable",
	KindRateLimited:  "rate_limited",
}

func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}

	return fmt.Sprintf("kind(%d)", k)
}

// FieldError is a problem with one input, as a code plus parameters so the
// text can be produced (and translated) where it is rendered.
type FieldError struct {
	Field  string
	Code   string
	Params map[string]any
}

// Field builds a FieldError; params are key/value pairs, like slog:
//
//	apperr.Field("name", "min_len", "min", 3)
func Field(field, code string, params ...any) FieldError {
	fe := FieldError{Field: field, Code: code}
	if len(params) == 0 {
		return fe
	}

	if len(params)%2 != 0 {
		panic("apperr.Field: params must be key/value pairs")
	}

	fe.Params = make(map[string]any, len(params)/2)
	for i := 0; i < len(params); i += 2 {
		key, ok := params[i].(string)
		if !ok {
			panic("apperr.Field: param keys must be strings")
		}

		fe.Params[key] = params[i+1]
	}

	return fe
}

type Error struct {
	Kind    Kind
	Message string       // safe to show the user; may be empty
	Fields  []FieldError // per-field problems, in form order
	Err     error        // cause, for logs only
}

func New(kind Kind, msg string) *Error {
	return &Error{Kind: kind, Message: msg}
}

func Internal(msg string) *Error     { return New(KindInternal, msg) }
func NotFound(msg string) *Error     { return New(KindNotFound, msg) }
func Conflict(msg string) *Error     { return New(KindConflict, msg) }
func Unauthorized(msg string) *Error { return New(KindUnauthorized, msg) }
func Forbidden(msg string) *Error    { return New(KindForbidden, msg) }
func Unavailable(msg string) *Error  { return New(KindUnavailable, msg) }
func RateLimited(msg string) *Error  { return New(KindRateLimited, msg) }

// Invalid reports bad input; msg is for problems with the input as a whole.
func Invalid(msg string, fields ...FieldError) *Error {
	return &Error{Kind: KindInvalid, Message: msg, Fields: fields}
}

// Wrap returns a copy of e with the cause set, so shared errors stay intact:
//
//	return apperr.NotFound("post not found").Wrap(err)
func (e *Error) Wrap(err error) *Error {
	c := *e
	c.Err = err

	return &c
}

func (e *Error) Unwrap() error { return e.Err }

// Error is the log form: "kind: message [field:code, ...]: cause".
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.Kind.String())

	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}

	if len(e.Fields) > 0 {
		b.WriteString(" [")
		for i, f := range e.Fields {
			if i > 0 {
				b.WriteString(", ")
			}

			b.WriteString(f.Field)
			b.WriteByte(':')
			b.WriteString(f.Code)
		}
		b.WriteString("]")
	}

	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}

	return b.String()
}

// As finds the first *Error in err's chain.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)

	return e, ok
}

// KindOf returns the kind of the first *Error in err's chain, KindInternal
// if there is none. A nil error has no kind and also returns KindInternal.
func KindOf(err error) Kind {
	if e, ok := As(err); ok {
		return e.Kind
	}

	return KindInternal
}

// Is reports whether err's chain carries an *Error of the given kind.
func Is(err error, kind Kind) bool {
	e, ok := As(err)

	return ok && e.Kind == kind
}

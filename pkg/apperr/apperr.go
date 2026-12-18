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
	KindInternal Kind = iota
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

func Invalid(msg string, fields ...FieldError) *Error {
	return &Error{Kind: KindInvalid, Message: msg, Fields: fields}
}

func (e *Error) Wrap(err error) *Error {
	c := *e
	c.Err = err

	return &c
}

func (e *Error) Unwrap() error { return e.Err }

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

func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)

	return e, ok
}

func KindOf(err error) Kind {
	if e, ok := As(err); ok {
		return e.Kind
	}

	return KindInternal
}

func Is(err error, kind Kind) bool {
	e, ok := As(err)

	return ok && e.Kind == kind
}

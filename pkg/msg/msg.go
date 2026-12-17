// Package msg holds what events and jobs share: messages named by a stable
// kind, the handler shape, panic-safe calling and permanent errors.
//
//	type UserRegistered struct{ UserID, Email string }
//	func (UserRegistered) Kind() string { return "auth.user_registered" }
//
//	events.Handle(bus, "send-welcome", func(ctx context.Context, e auth.UserRegistered) error { ... })
//	jobs.Handle(q, "send-welcome", func(ctx context.Context, j mail.Welcome) error { ... })
package msg

import (
	"context"
	"errors"
	"fmt"
)

// Message is an event or a job: a plain struct with a stable kind name,
// "module.what_happened" for events and "module.what_to_do" for jobs. The
// kind identifies it in logs and, for jobs, in the database, so it must not
// change when the Go type is renamed.
type Message interface {
	Kind() string
}

// Handler handles one message.
type Handler[T Message] func(ctx context.Context, m T) error

// KindOf returns the kind of message type T.
func KindOf[T Message]() string {
	var zero T

	return zero.Kind()
}

// Call runs h, turning a panic into an error.
func Call[T Message](ctx context.Context, h Handler[T], m T) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()

	return h(ctx, m)
}

type permanent struct{ err error }

func (p permanent) Error() string { return p.err.Error() }
func (p permanent) Unwrap() error { return p.err }

// Permanent marks an error that retrying won't fix, e.g. a payload that can
// never be processed: a job fails at once instead of being retried.
func Permanent(err error) error {
	return permanent{err: err}
}

// IsPermanent reports whether err was marked with Permanent.
func IsPermanent(err error) bool {
	return errors.As(err, new(permanent))
}

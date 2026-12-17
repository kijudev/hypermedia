package logging

import (
	"context"
	"log/slog"
	"slices"
	"time"
)

type attrsKey struct{}

// WithAttrs returns a context carrying extra attributes, as key/value pairs
// or slog.Attrs. Every *Context log call made with it (or a context derived
// from it) includes them, whichever logger is used:
//
//	ctx = logging.WithAttrs(ctx, "request_id", id)
//	s.log.InfoContext(ctx, "login") // ... request_id=7f3a
func WithAttrs(ctx context.Context, args ...any) context.Context {
	r := slog.NewRecord(time.Time{}, 0, "", 0)
	r.Add(args...)

	attrs := slices.Clone(Attrs(ctx))
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)

		return true
	})

	return context.WithValue(ctx, attrsKey{}, attrs)
}

// Attrs returns the attributes added to ctx with WithAttrs.
func Attrs(ctx context.Context) []slog.Attr {
	if ctx == nil {
		return nil
	}

	attrs, _ := ctx.Value(attrsKey{}).([]slog.Attr)

	return attrs
}

package logging

import (
	"context"
	"log/slog"
)

// handler wraps the output handler: it decides the level per module and adds
// the context's attributes to each record.
type handler struct {
	next   slog.Handler
	levels Levels
	level  slog.Level // for this logger's module
}

func (h *handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	if attrs := Attrs(ctx); len(attrs) > 0 {
		r = r.Clone()
		r.AddAttrs(attrs...)
	}

	return h.next.Handle(ctx, r)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	level := h.level

	for _, a := range attrs {
		if a.Key == ModuleKey {
			level = h.levels.For(a.Value.String())
		}
	}

	return &handler{next: h.next.WithAttrs(attrs), levels: h.levels, level: level}
}

func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{next: h.next.WithGroup(name), levels: h.levels, level: h.level}
}

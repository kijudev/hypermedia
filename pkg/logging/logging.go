package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"runtime"
	"time"

	"hypermedia/pkg/apperr"
)

type Format string

const (
	FormatPretty Format = "pretty"
	FormatText   Format = "text"
	FormatJSON   Format = "json"
)

type Options struct {
	Format Format
	Levels Levels
	Source bool
	Out    io.Writer
}

func (o Options) withDefaults() Options {
	if o.Format == "" {
		o.Format = FormatPretty
	}

	if o.Out == nil {
		o.Out = os.Stderr
	}

	return o
}

func NewLogger(opts Options) *slog.Logger {
	opts = opts.withDefaults()

	ho := &slog.HandlerOptions{
		Level:     opts.Levels.min(),
		AddSource: opts.Source,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.LevelKey {
				a.Value = slog.StringValue(LevelName(a.Value.Any().(slog.Level)))
			}

			return a
		},
	}

	var next slog.Handler

	switch opts.Format {
	case FormatJSON:
		next = slog.NewJSONHandler(opts.Out, ho)
	case FormatText:
		next = slog.NewTextHandler(opts.Out, ho)
	default:
		next = newPretty(opts.Out, opts.Source)
	}

	return slog.New(&handler{next: next, levels: opts.Levels, level: opts.Levels.Default})
}

func Module(l *slog.Logger, name string) *slog.Logger {
	return l.With(ModuleKey, name)
}

func Trace(ctx context.Context, l *slog.Logger, msg string, args ...any) {
	if !l.Enabled(ctx, LevelTrace) {
		return
	}

	var pcs [1]uintptr
	runtime.Callers(callerSkip, pcs[:])

	r := slog.NewRecord(time.Now(), LevelTrace, msg, pcs[0])
	r.Add(args...)

	_ = l.Handler().Handle(ctx, r)
}

func Err(err error) slog.Attr {
	if err == nil {
		return slog.Attr{}
	}

	return slog.Group("error",
		slog.String("msg", err.Error()),
		slog.String("kind", apperr.KindOf(err).String()),
	)
}

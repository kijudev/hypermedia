package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// prettyHandler writes aligned, optionally coloured lines for development:
//
//	13:28:40.852 INFO  auth  login user=usr_... request_id=7f3a  service.go:42
type prettyHandler struct {
	mu     *sync.Mutex
	out    io.Writer
	source bool
	color  bool
	module string
	prefix string // open groups, "a.b."
	attrs  []byte // attributes from WithAttrs, already formatted
}

const (
	reset  = "\x1b[0m"
	dim    = "\x1b[2m"
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
)

func newPretty(out io.Writer, source bool) *prettyHandler {
	return &prettyHandler{mu: &sync.Mutex{}, out: out, source: source, color: isTerminal(out)}
}

// isTerminal reports whether colours make sense: out is a terminal and
// NO_COLOR (no-color.org) isn't set.
func isTerminal(out io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}

	f, ok := out.(*os.File)
	if !ok {
		return false
	}

	fi, err := f.Stat()

	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func (h *prettyHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *prettyHandler) Handle(_ context.Context, r slog.Record) error {
	b := make([]byte, 0, 256)

	b = h.paint(b, dim, r.Time.Format("15:04:05.000"))
	b = append(b, ' ')
	b = h.paint(b, levelColor(r.Level), fmt.Sprintf("%-5s", LevelName(r.Level)))

	if h.module != "" {
		b = append(b, ' ')
		b = h.paint(b, cyan, h.module)
	}

	b = append(b, ' ')
	b = append(b, r.Message...)
	b = append(b, h.attrs...)

	r.Attrs(func(a slog.Attr) bool {
		b = h.appendAttr(b, h.prefix, a)

		return true
	})

	if h.source && r.PC != 0 {
		f := r.Source()
		b = append(b, "  "...)
		b = h.paint(b, dim, filepath.Base(f.File)+":"+strconv.Itoa(f.Line))
	}

	b = append(b, '\n')

	h.mu.Lock()
	defer h.mu.Unlock()

	_, err := h.out.Write(b)

	return err
}

func (h *prettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *h
	c.attrs = append([]byte(nil), h.attrs...)

	for _, a := range attrs {
		if h.prefix == "" && a.Key == ModuleKey {
			c.module = a.Value.String()

			continue
		}

		c.attrs = h.appendAttr(c.attrs, h.prefix, a)
	}

	return &c
}

func (h *prettyHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	c := *h
	c.prefix = h.prefix + name + "."

	return &c
}

// appendAttr writes " key=value"; groups flatten to dotted keys.
func (h *prettyHandler) appendAttr(b []byte, prefix string, a slog.Attr) []byte {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return b
	}

	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			prefix += a.Key + "."
		}

		for _, ga := range a.Value.Group() {
			b = h.appendAttr(b, prefix, ga)
		}

		return b
	}

	b = append(b, ' ')
	b = h.paint(b, dim, prefix+a.Key+"=")

	return append(b, formatValue(a.Value)...)
}

func formatValue(v slog.Value) string {
	switch v.Kind() {
	case slog.KindTime:
		return v.Time().Format(time.RFC3339Nano)
	case slog.KindDuration:
		return v.Duration().String()
	}

	s := v.String()
	if s == "" || strings.ContainsAny(s, " =\"\t\n") {
		return strconv.Quote(s)
	}

	return s
}

func (h *prettyHandler) paint(b []byte, color, s string) []byte {
	if !h.color {
		return append(b, s...)
	}

	b = append(b, color...)
	b = append(b, s...)

	return append(b, reset...)
}

func levelColor(l slog.Level) string {
	switch {
	case l < slog.LevelDebug:
		return dim
	case l < slog.LevelInfo:
		return blue
	case l < slog.LevelWarn:
		return green
	case l < slog.LevelError:
		return yellow
	default:
		return red
	}
}

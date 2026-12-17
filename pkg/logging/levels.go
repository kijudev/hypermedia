package logging

import (
	"fmt"
	"log/slog"
	"strings"
)

// LevelTrace is below slog.LevelDebug, for very chatty detail: SQL, every
// job poll. slog has no method for it; use Trace.
const LevelTrace = slog.Level(-8)

// Levels is a default level plus per-module overrides. The module is the
// "module" attribute of a logger made with Module.
type Levels struct {
	Default slog.Level
	Modules map[string]slog.Level
}

// For returns the level for a module, or the default.
func (l Levels) For(module string) slog.Level {
	if lvl, ok := l.Modules[module]; ok {
		return lvl
	}

	return l.Default
}

func (l Levels) min() slog.Level {
	m := l.Default
	for _, lvl := range l.Modules {
		m = min(m, lvl)
	}

	return m
}

var levelNames = map[slog.Level]string{
	LevelTrace:      "TRACE",
	slog.LevelDebug: "DEBUG",
	slog.LevelInfo:  "INFO",
	slog.LevelWarn:  "WARN",
	slog.LevelError: "ERROR",
}

// LevelName is "TRACE", "DEBUG", "INFO", "WARN" or "ERROR"; other values fall
// back to slog's form, e.g. "INFO+2".
func LevelName(l slog.Level) string {
	if name, ok := levelNames[l]; ok {
		return name
	}

	return l.String()
}

// ParseLevel accepts trace, debug, info, warn and error, in any case.
func ParseLevel(s string) (slog.Level, error) {
	for lvl, name := range levelNames {
		if strings.EqualFold(s, name) {
			return lvl, nil
		}
	}

	return 0, fmt.Errorf("unknown log level %q", s)
}

// ParseLevels parses "info,jobs=debug,auth=trace": an optional default
// (info if left out) and module=level pairs.
func ParseLevels(s string) (Levels, error) {
	levels := Levels{Default: slog.LevelInfo, Modules: map[string]slog.Level{}}

	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		module, name, isModule := strings.Cut(part, "=")
		if !isModule {
			name = module
		}

		lvl, err := ParseLevel(strings.TrimSpace(name))
		if err != nil {
			return Levels{}, err
		}

		if isModule {
			levels.Modules[strings.TrimSpace(module)] = lvl
		} else {
			levels.Default = lvl
		}
	}

	return levels, nil
}

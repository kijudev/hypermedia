// Package env reads typed settings from the environment and .env files.
//
// Lookups never stop at the first problem: every missing or invalid value
// is recorded as "KEY: <error>" (see errors.go), and Err reports them all at
// once, wrapped in an apperr.Internal: a broken config is the operator's
// problem, never a user's.
package env

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"hypermedia/pkg/apperr"
)

// Source looks up settings and collects errors along the way.
type Source struct {
	lookup func(key string) (string, bool)
	errs   []error
}

// New creates a Source backed by an arbitrary lookup, e.g. a map in tests.
func New(lookup func(key string) (string, bool)) *Source {
	return &Source{lookup: lookup}
}

// FromMap creates a Source backed by a fixed set of values.
func FromMap(vars map[string]string) *Source {
	return New(func(key string) (string, bool) {
		v, ok := vars[key]

		return v, ok
	})
}

// FromOS creates a Source backed by the process environment, falling back to
// the given .env files. The real environment wins; among files, later ones win.
func FromOS(files ...string) (*Source, error) {
	merged := map[string]string{}

	for _, path := range files {
		vars, err := ReadDotenv(path)
		if err != nil {
			return nil, err
		}

		for k, v := range vars {
			merged[k] = v
		}
	}

	return New(func(key string) (string, bool) {
		if v, ok := os.LookupEnv(key); ok {
			return v, true
		}

		v, ok := merged[key]

		return v, ok
	}), nil
}

// Err returns nil, or an apperr.Internal wrapping every recorded problem.
func (e *Source) Err() error {
	if len(e.errs) == 0 {
		return nil
	}

	return apperr.Internal("invalid configuration").Wrap(errors.Join(e.errs...))
}

func (e *Source) fail(key string, err error) {
	e.errs = append(e.errs, fmt.Errorf("%s: %w", key, err))
}

// get returns the trimmed value; empty counts as unset.
func (e *Source) get(key string) (string, bool) {
	v, ok := e.lookup(key)
	v = strings.TrimSpace(v)

	return v, ok && v != ""
}

// Parse is the building block for typed lookups: it returns def when key is
// unset, and records fail (returning def) when parse fails. The parser's own
// error is dropped, as it may echo the value, which may be a secret, so
// standard parsers can be passed directly:
//
//	env.Parse(src, "BASE_URL", def, env.ErrURL, url.ParseRequestURI)
func Parse[T any](e *Source, key string, def T, fail error, parse func(string) (T, error)) T {
	raw, ok := e.get(key)
	if !ok {
		return def
	}

	v, err := parse(raw)
	if err != nil {
		e.fail(key, fail)

		return def
	}

	return v
}

// Must is like Parse, but records ErrRequired when key is unset.
func Must[T any](e *Source, key string, fail error, parse func(string) (T, error)) T {
	var zero T
	if _, ok := e.get(key); !ok {
		e.fail(key, ErrRequired)

		return zero
	}

	return Parse(e, key, zero, fail, parse)
}

// OneOf accepts only the listed values.
func OneOf[T ~string](e *Source, key string, def T, allowed ...T) T {
	raw, ok := e.get(key)
	if !ok {
		return def
	}

	if v := T(raw); slices.Contains(allowed, v) {
		return v
	}

	e.fail(key, fmt.Errorf("%w %v", ErrOneOf, allowed))

	return def
}

func (e *Source) String(key, def string) string {
	raw, ok := e.get(key)
	if !ok {
		return def
	}

	return raw
}

func (e *Source) Required(key string) string {
	raw, ok := e.get(key)
	if !ok {
		e.fail(key, ErrRequired)
	}

	return raw
}

func (e *Source) Int(key string, def int) int {
	return Parse(e, key, def, ErrInt, strconv.Atoi)
}

func (e *Source) Bool(key string, def bool) bool {
	return Parse(e, key, def, ErrBool, strconv.ParseBool)
}

func (e *Source) Duration(key string, def time.Duration) time.Duration {
	return Parse(e, key, def, ErrDuration, time.ParseDuration)
}

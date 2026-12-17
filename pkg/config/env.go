// Package config reads typed settings from the environment and .env files.
//
// Lookups never stop at the first problem: every missing or invalid value
// is recorded, and Err reports them all at once.
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Env looks up settings and collects errors along the way.
type Env struct {
	lookup func(key string) (string, bool)
	errs   []error
}

// New creates an Env backed by an arbitrary lookup, e.g. a map in tests.
func New(lookup func(key string) (string, bool)) *Env {
	return &Env{lookup: lookup}
}

// FromMap creates an Env backed by a fixed set of values.
func FromMap(vars map[string]string) *Env {
	return New(func(key string) (string, bool) {
		v, ok := vars[key]
		return v, ok
	})
}

// FromOS creates an Env backed by the process environment, falling back to
// the given .env files. The real environment wins; among files, later ones win.
func FromOS(files ...string) (*Env, error) {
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

// Error describes one bad setting.
type Error struct {
	Key string
	Err error
}

func (e *Error) Error() string { return e.Key + ": " + e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

var ErrMissing = errors.New("required but not set")

// Err returns every recorded problem joined together, or nil.
func (e *Env) Err() error { return errors.Join(e.errs...) }

func (e *Env) fail(key string, err error) {
	e.errs = append(e.errs, &Error{Key: key, Err: err})
}

// get returns the trimmed value; empty counts as unset.
func (e *Env) get(key string) (string, bool) {
	v, ok := e.lookup(key)
	v = strings.TrimSpace(v)
	return v, ok && v != ""
}

// Parse is the building block for typed lookups: it returns def when key is
// unset, and records an error (returning def) when parse fails.
func Parse[T any](e *Env, key string, def T, parse func(string) (T, error)) T {
	raw, ok := e.get(key)
	if !ok {
		return def
	}
	v, err := parse(raw)
	if err != nil {
		e.fail(key, err)
		return def
	}
	return v
}

// Must is like Parse, but records ErrMissing when key is unset.
func Must[T any](e *Env, key string, parse func(string) (T, error)) T {
	var zero T
	if _, ok := e.get(key); !ok {
		e.fail(key, ErrMissing)
		return zero
	}
	return Parse(e, key, zero, parse)
}

// OneOf accepts only the listed values.
func OneOf[T ~string](e *Env, key string, def T, allowed ...T) T {
	return Parse(e, key, def, func(s string) (T, error) {
		if v := T(s); slices.Contains(allowed, v) {
			return v, nil
		}
		return def, fmt.Errorf("must be one of %v", allowed)
	})
}

func (e *Env) String(key, def string) string {
	return Parse(e, key, def, parseString)
}

func (e *Env) Required(key string) string {
	return Must(e, key, parseString)
}

func (e *Env) Int(key string, def int) int {
	return Parse(e, key, def, parseInt)
}

func (e *Env) Bool(key string, def bool) bool {
	return Parse(e, key, def, parseBool)
}

func (e *Env) Duration(key string, def time.Duration) time.Duration {
	return Parse(e, key, def, parseDuration)
}

// Parsers keep messages free of the value itself, which may be a secret.

func parseString(s string) (string, error) { return s, nil }

func parseInt(s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("must be an integer")
	}
	return v, nil
}

func parseBool(s string) (bool, error) {
	v, err := strconv.ParseBool(s)
	if err != nil {
		return false, errors.New("must be true or false")
	}
	return v, nil
}

func parseDuration(s string) (time.Duration, error) {
	v, err := time.ParseDuration(s)
	if err != nil {
		return 0, errors.New("must be a duration like 5s or 1m30s")
	}
	return v, nil
}

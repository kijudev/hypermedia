// Package unit tests the pkg/ and internal/ packages through their exported
// APIs.
package unit

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"hypermedia/pkg/clock"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/migrate"
	"hypermedia/pkg/sqlite"
)

// testStart is the fake clock's starting time in every test.
var testStart = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

const (
	waitTimeout = 5 * time.Second
	waitStep    = 5 * time.Millisecond
)

// quietLog discards everything; tests assert on behaviour, not log lines.
func quietLog() *slog.Logger {
	return logging.New(logging.Options{Out: io.Discard})
}

// newDB opens a fresh database file in a temp dir with every module's
// migrations applied.
func newDB(t *testing.T) *sqlite.DB {
	t.Helper()

	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	if _, err := migrate.Up(t.Context(), db.Write, migrate.Module{Name: "jobs", FS: jobs.Migrations}); err != nil {
		t.Fatal(err)
	}

	return db
}

func newClock() *clock.Fake {
	return clock.NewFake(testStart)
}

// eventually polls cond until it holds or waitTimeout passes; tick runs
// before each check (e.g. to move a fake clock forward).
func eventually(t *testing.T, what string, tick func(), cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(waitTimeout)
	for time.Now().Before(deadline) {
		if tick != nil {
			tick()
		}

		if cond() {
			return
		}

		time.Sleep(waitStep)
	}

	t.Fatalf("timed out waiting for %s", what)
}

// runInBackground runs fn(ctx) until the test ends or stop is called, and
// returns stop, which cancels it and waits for its error.
func runInBackground(t *testing.T, fn func(ctx context.Context) error) (stop func() error) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() { done <- fn(ctx) }()

	return func() error {
		cancel()

		return <-done
	}
}

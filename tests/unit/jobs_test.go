package unit

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/msg"
	"hypermedia/pkg/sqlite"
)

const (
	testMaxAttempts  = 3
	testPollInterval = 5 * time.Millisecond
	clockStep        = 30 * time.Second
)

type greet struct{ N int }

func (greet) Kind() string { return "test.greet" }

type flaky struct{}

func (flaky) Kind() string { return "test.flaky" }

type broken struct{}

func (broken) Kind() string { return "test.broken" }

type tick struct{}

func (tick) Kind() string { return "test.tick" }

func jobStatus(t *testing.T, db *sqlite.DB, id string) (status string, attempts int) {
	t.Helper()

	err := db.Read.QueryRowContext(t.Context(), `SELECT status, attempts FROM jobs WHERE id = ?`, id).Scan(&status, &attempts)
	if err != nil {
		t.Fatal(err)
	}

	return status, attempts
}

func TestJobs(t *testing.T) {
	db := newDB(t)
	c := newClock()
	q := jobs.New(jobs.Options{DB: db, PollInterval: testPollInterval, MaxAttempts: testMaxAttempts, Clock: c, Logger: quietLog()})
	ctx := t.Context()

	var sum, flakyRuns, ticks atomic.Int32
	jobs.Handle(q, "greet", func(ctx context.Context, j greet) error { sum.Add(int32(j.N)); return nil })
	jobs.Handle(q, "flaky", func(ctx context.Context, j flaky) error {
		if flakyRuns.Add(1) < testMaxAttempts {
			return errors.New("transient")
		}

		return nil
	})
	jobs.Handle(q, "broken", func(ctx context.Context, j broken) error { return msg.Permanent(errors.New("bad input")) })
	jobs.Handle(q, "tick", func(ctx context.Context, j tick) error { ticks.Add(1); return nil })
	jobs.Every(q, time.Hour, tick{})

	// unique: the second enqueue returns the first job
	a, _ := q.Enqueue(ctx, greet{N: 1}, jobs.Unique("one"))
	if b, _ := q.Enqueue(ctx, greet{N: 1}, jobs.Unique("one")); a != b {
		t.Error("unique key should dedupe")
	}

	// transactional: only the committed one exists
	db.Tx(ctx, func(tx dbtx.DBTX) error { q.WithTx(tx).Enqueue(ctx, greet{N: 1000}); return errors.New("rollback") })
	db.Tx(ctx, func(tx dbtx.DBTX) error { _, err := q.WithTx(tx).Enqueue(ctx, greet{N: 10}); return err })

	delayed, _ := q.Enqueue(ctx, greet{N: 100}, jobs.Delay(10*time.Minute))
	flakyID, _ := q.Enqueue(ctx, flaky{})
	brokenID, _ := q.Enqueue(ctx, broken{})

	if err := q.Start(ctx); err != nil {
		t.Fatal(err)
	}

	advance := func() { c.Advance(clockStep) }

	eventually(t, "all greetings", advance, func() bool { return sum.Load() == 111 })
	eventually(t, "flaky succeeds on its last attempt", advance, func() bool { s, _ := jobStatus(t, db, flakyID); return s == "done" })
	eventually(t, "recurring runs again", advance, func() bool { return ticks.Load() >= 2 })

	if s, _ := jobStatus(t, db, delayed); s != "done" {
		t.Errorf("delayed job: %s", s)
	}

	if s, n := jobStatus(t, db, brokenID); s != "failed" || n != 1 {
		t.Errorf("permanent error should fail at once: %s after %d", s, n)
	}

	if err := q.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestLostWorkerOnLastAttemptFails(t *testing.T) {
	db := newDB(t)
	c := newClock()
	q := jobs.New(jobs.Options{DB: db, PollInterval: testPollInterval, MaxAttempts: testMaxAttempts, Clock: c, Logger: quietLog()})

	var ran atomic.Bool
	jobs.Handle(q, "greet", func(ctx context.Context, j greet) error { ran.Store(true); return nil })

	// A job that crashed the process on its last attempt: running, lock expired.
	expired := c.Now().Add(-time.Hour).Unix()
	_, err := db.Write.ExecContext(t.Context(), `
		INSERT INTO jobs (id, kind, payload, status, attempts, max_attempts, run_at, locked_until, created_at)
		VALUES ('job_lost', 'test.greet', '{}', 'running', ?, ?, 0, ?, 0)`, testMaxAttempts, testMaxAttempts, expired)
	if err != nil {
		t.Fatal(err)
	}

	if err := q.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	eventually(t, "lost job failed", nil, func() bool { s, _ := jobStatus(t, db, "job_lost"); return s == "failed" })
	q.Shutdown(t.Context())

	if ran.Load() {
		t.Error("a job lost on its last attempt must not run again")
	}
}

package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"hypermedia/pkg/sqlite"
)

// scheduleRecurring makes sure every recurring job has a run waiting.
func (q *Queue) scheduleRecurring(ctx context.Context) error {
	now := q.opts.Clock.Now()

	for kind, r := range q.every {
		if _, ok := q.handlers[kind]; !ok {
			return fmt.Errorf("jobs: Every(%s) without a handler", kind)
		}

		if err := q.scheduleNext(ctx, q.conn.Write, r, now); err != nil {
			return fmt.Errorf("jobs: schedule %s: %w", kind, err)
		}
	}

	return nil
}

// next schedules the following run of kind if it is recurring.
func (q *Queue) next(ctx context.Context, db sqlite.DBTX, kind string, now time.Time) error {
	q.mu.Lock()
	r, ok := q.every[kind]
	q.mu.Unlock()

	if !ok {
		return nil
	}

	return q.scheduleNext(ctx, db, r, now.Add(r.interval))
}

// scheduleNext enqueues a run at runAt unless one is already waiting.
func (q *Queue) scheduleNext(ctx context.Context, db sqlite.DBTX, r recurring, runAt time.Time) error {
	payload, err := json.Marshal(r.job)
	if err != nil {
		return err
	}

	_, err = insertJob(ctx, db, newJob{
		kind:        r.job.Kind(),
		payload:     payload,
		runAt:       runAt,
		unique:      everyKeyPrefix + r.job.Kind(),
		maxAttempts: q.opts.MaxAttempts,
		now:         q.opts.Clock.Now(),
	})

	return err
}

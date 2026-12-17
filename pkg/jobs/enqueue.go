package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"hypermedia/pkg/msg"
)

type enqueueOptions struct {
	runAt       time.Time
	delay       time.Duration
	unique      string
	maxAttempts int
}

type EnqueueOption func(*enqueueOptions)

// Delay runs the job no earlier than d from now.
func Delay(d time.Duration) EnqueueOption {
	return func(o *enqueueOptions) { o.delay = d }
}

// At runs the job no earlier than t.
func At(t time.Time) EnqueueOption {
	return func(o *enqueueOptions) { o.runAt = t }
}

// Unique skips the enqueue while a pending or running job has the same key;
// Enqueue then returns that job's ID. Once it is done or failed, the key is
// free again.
func Unique(key string) EnqueueOption {
	return func(o *enqueueOptions) { o.unique = key }
}

// MaxAttempts overrides Options.MaxAttempts for this job.
func MaxAttempts(n int) EnqueueOption {
	return func(o *enqueueOptions) { o.maxAttempts = n }
}

// Enqueue stores job to run and returns its ID.
func (q *Queue) Enqueue(ctx context.Context, job msg.Message, opts ...EnqueueOption) (string, error) {
	now := q.opts.Clock.Now()
	o := enqueueOptions{runAt: now, maxAttempts: q.opts.MaxAttempts}

	for _, opt := range opts {
		opt(&o)
	}

	if o.delay > 0 {
		o.runAt = now.Add(o.delay)
	}

	payload, err := json.Marshal(job)
	if err != nil {
		return "", fmt.Errorf("jobs: encode %s: %w", job.Kind(), err)
	}

	id, err := insertJob(ctx, q.conn.Write, newJob{
		kind:        job.Kind(),
		payload:     payload,
		runAt:       o.runAt,
		unique:      o.unique,
		maxAttempts: o.maxAttempts,
		now:         now,
	})
	if err != nil {
		return "", fmt.Errorf("jobs: enqueue %s: %w", job.Kind(), err)
	}

	if !q.inTx && !o.runAt.After(now) {
		q.notify()
	}

	return id, nil
}

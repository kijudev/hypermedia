package jobs

import (
	"context"
	"math/rand/v2"
	"slices"
	"time"

	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/msg"
)

// Start schedules recurring jobs and starts Options.Workers goroutines
// working on jobs until Shutdown. ctx is used for scheduling and its values
// for logging; its cancellation does not stop the workers.
func (q *Queue) Start(ctx context.Context) error {
	kinds := q.start()

	if err := q.scheduleRecurring(ctx); err != nil {
		return err
	}

	q.log.InfoContext(ctx, "working", "workers", q.opts.Workers, "kinds", kinds)

	base := context.WithoutCancel(ctx)
	claimCtx, stopClaims := context.WithCancel(base)
	hard, stop := context.WithCancel(base)

	q.mu.Lock()
	q.stopClaims, q.stop = stopClaims, stop
	q.mu.Unlock()

	for range q.opts.Workers {
		q.wg.Add(1)

		go func() {
			defer q.wg.Done()

			q.work(claimCtx, hard, kinds)
		}()
	}

	return nil
}

// Shutdown stops claiming jobs and waits for the running ones. If ctx ends
// first, their contexts are cancelled, they go back to the queue to run again
// later and ctx.Err() is returned. Before Start it does nothing.
func (q *Queue) Shutdown(ctx context.Context) error {
	q.mu.Lock()
	stopClaims, stop := q.stopClaims, q.stop
	q.mu.Unlock()

	if stop == nil {
		return nil
	}

	stopClaims()

	finished := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(finished)
	}()

	select {
	case <-finished:
		stop()

		return nil
	case <-ctx.Done():
		q.log.WarnContext(ctx, "jobs still running at deadline were cancelled")
		stop()
		<-finished

		return ctx.Err()
	}
}

// start freezes registration and returns the kinds this queue handles.
func (q *Queue) start() []string {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.started = true

	kinds := make([]string, 0, len(q.handlers))
	for kind := range q.handlers {
		kinds = append(kinds, kind)
	}

	slices.Sort(kinds)

	return kinds
}

// work claims and runs jobs until ctx is cancelled.
func (q *Queue) work(ctx, hard context.Context, kinds []string) {
	ticker := time.NewTicker(q.opts.PollInterval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		job, err := q.claim(ctx, kinds)
		if err != nil && ctx.Err() == nil {
			q.log.ErrorContext(ctx, "claim job", logging.Err(err))
		}

		if job != nil {
			q.execute(ctx, hard, job)

			continue
		}

		select {
		case <-ctx.Done():
		case <-q.wake:
		case <-ticker.C:
		}
	}
}

// claim first fails jobs whose worker died on their last attempt, then takes
// the next due job. The single writer connection makes this atomic.
func (q *Queue) claim(ctx context.Context, kinds []string) (*claimed, error) {
	if len(kinds) == 0 {
		return nil, nil
	}

	if err := q.failLost(ctx, kinds); err != nil {
		return nil, err
	}

	now := q.opts.Clock.Now()

	return claimJob(ctx, q.conn.Write, kinds, now, now.Add(q.opts.Timeout+leaseSlack))
}

// execute runs one job and records the outcome. The job's context keeps
// ctx's values, ends after Options.Timeout, and is cancelled early only when
// Shutdown's ctx ends (hard).
func (q *Queue) execute(ctx, hard context.Context, j *claimed) {
	q.mu.Lock()
	h := q.handlers[j.kind]
	q.mu.Unlock()

	ctx = logging.WithAttrs(context.WithoutCancel(ctx),
		"kind", j.kind, "handler", h.name, "job", j.id, "attempt", j.attempt)

	jctx, cancel := context.WithTimeout(ctx, q.opts.Timeout)
	defer cancel()

	stop := context.AfterFunc(hard, cancel)
	defer stop()

	start := time.Now()
	err := h.run(jctx, j.payload)
	took := time.Since(start)

	switch {
	case err == nil:
		q.log.DebugContext(ctx, "job done", "took", took)
		q.record(ctx, func(ctx context.Context, tx dbtx.DBTX) error { return q.done(ctx, tx, j) })
	case hard.Err() != nil:
		q.log.WarnContext(ctx, "job interrupted by shutdown; will run again", "took", took)
		q.record(ctx, func(ctx context.Context, tx dbtx.DBTX) error { return q.release(ctx, tx, j) })
	case msg.IsPermanent(err) || j.attempt >= j.maxAttempts:
		q.log.ErrorContext(ctx, "job failed", "took", took, logging.Err(err))
		q.record(ctx, func(ctx context.Context, tx dbtx.DBTX) error { return q.fail(ctx, tx, j, err) })
	default:
		retryIn := backoff(j.attempt)
		q.log.WarnContext(ctx, "job failed; retrying", "took", took, "retry_in", retryIn, logging.Err(err))
		q.record(ctx, func(ctx context.Context, tx dbtx.DBTX) error { return q.retry(ctx, tx, j, err, retryIn) })
	}
}

// backoff is exponential from backoffBase, capped at backoffMax, with jitter
// so many failing jobs don't retry in lockstep: a random value between half
// and the full step.
func backoff(attempt int) time.Duration {
	d := backoffMax
	if attempt < backoffMaxShift {
		d = min(backoffBase<<(attempt-1), backoffMax)
	}

	return d/2 + rand.N(d/2+1)
}

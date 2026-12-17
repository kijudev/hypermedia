package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/run"
)

const (
	backoffBase = 10 * time.Second
	backoffMax  = time.Hour

	// leaseSlack keeps a job locked a little past its timeout, so a handler
	// that is just finishing isn't claimed again by another worker.
	leaseSlack = 30 * time.Second
)

type claimed struct {
	id          string
	kind        string
	payload     []byte
	attempt     int
	maxAttempts int
}

// Run works on jobs with Options.Workers goroutines until ctx is cancelled.
// Jobs in flight then get until run.Deadline to finish; after that their
// contexts are cancelled and they go back to the queue to run again later.
func (q *Queue) Run(ctx context.Context) error {
	q.mu.Lock()
	q.started = true
	kinds := make([]string, 0, len(q.handlers))

	for kind := range q.handlers {
		kinds = append(kinds, kind)
	}

	q.mu.Unlock()

	slices.Sort(kinds)

	if err := q.scheduleRecurring(ctx); err != nil {
		return err
	}

	q.log.InfoContext(ctx, "working", "workers", q.opts.Workers, "kinds", kinds)

	hard, stop := context.WithCancel(context.WithoutCancel(ctx))
	defer stop()

	var wg sync.WaitGroup
	for range q.opts.Workers {
		wg.Add(1)

		go func() {
			defer wg.Done()

			q.work(ctx, hard, kinds)
		}()
	}

	<-ctx.Done()

	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()

	wait := 5 * time.Second
	if t, ok := run.Deadline(ctx); ok {
		wait = time.Until(t)
	}

	select {
	case <-finished:
	case <-time.After(wait):
		q.log.Warn("jobs still running at deadline; cancelling them")
		stop()
		<-finished
	}

	return nil
}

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

func (q *Queue) scheduleNext(ctx context.Context, db dbtx.DBTX, r recurring, runAt time.Time) error {
	payload, err := json.Marshal(r.job)
	if err != nil {
		return err
	}

	o := enqueueOptions{runAt: runAt, unique: "every:" + r.job.Kind(), maxAttempts: q.opts.MaxAttempts}
	_, err = insert(ctx, db, r.job.Kind(), payload, o, q.opts.Clock.Now())

	return err
}

// work claims and runs jobs until ctx is cancelled.
func (q *Queue) work(ctx, hard context.Context, kinds []string) {
	ticker := time.NewTicker(q.opts.PollInterval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		job, err := q.claim(ctx, kinds)
		if err != nil {
			if ctx.Err() == nil {
				q.log.ErrorContext(ctx, "claim job", logging.Err(err))
			}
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

// claim takes the next due job: a pending one whose time has come, or a
// running one whose lock expired (its worker died). The single writer
// connection makes this atomic.
func (q *Queue) claim(ctx context.Context, kinds []string) (*claimed, error) {
	if len(kinds) == 0 {
		return nil, nil
	}

	now := q.opts.Clock.Now()
	lease := now.Add(q.opts.Timeout + leaseSlack)

	args := []any{lease.Unix(), now.Unix(), now.Unix()}
	for _, k := range kinds {
		args = append(args, k)
	}

	query := `
		UPDATE jobs
		SET status = 'running', attempts = attempts + 1, locked_until = ?
		WHERE id = (
			SELECT id FROM jobs
			WHERE ((status = 'pending' AND run_at <= ?) OR (status = 'running' AND locked_until <= ?))
			  AND kind IN (?` + strings.Repeat(", ?", len(kinds)-1) + `)
			ORDER BY run_at
			LIMIT 1
		)
		RETURNING id, kind, payload, attempts, max_attempts`

	var j claimed
	var payload string

	err := q.conn.Write.QueryRowContext(ctx, query, args...).
		Scan(&j.id, &j.kind, &payload, &j.attempt, &j.maxAttempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	j.payload = []byte(payload)

	return &j, nil
}

// execute runs one job and records the outcome. The job's context keeps
// ctx's values, ends after Options.Timeout, and is cancelled early only when
// shutdown passes its deadline (hard).
func (q *Queue) execute(ctx, hard context.Context, j *claimed) {
	ctx = logging.WithAttrs(context.WithoutCancel(ctx), "job", j.id, "kind", j.kind, "attempt", j.attempt)

	jctx, cancel := context.WithTimeout(ctx, q.opts.Timeout)
	defer cancel()

	stop := context.AfterFunc(hard, cancel)
	defer stop()

	q.mu.Lock()
	h := q.handlers[j.kind]
	q.mu.Unlock()

	start := time.Now()
	err := safeCall(jctx, h, j.payload)
	took := time.Since(start)

	switch {
	case err == nil:
		q.log.DebugContext(ctx, "job done", "took", took)
		q.record(ctx, j, q.done)
	case hard.Err() != nil:
		q.log.WarnContext(ctx, "job interrupted by shutdown; will run again", "took", took)
		q.record(ctx, j, q.release)
	case errors.As(err, new(permanent)) || j.attempt >= j.maxAttempts:
		q.log.ErrorContext(ctx, "job failed", "took", took, logging.Err(err))
		q.record(ctx, j, func(ctx context.Context, db dbtx.DBTX, j *claimed) error {
			return q.fail(ctx, db, j, err)
		})
	default:
		retryIn := backoff(j.attempt)
		q.log.WarnContext(ctx, "job failed; retrying", "took", took, "retry_in", retryIn, logging.Err(err))
		q.record(ctx, j, func(ctx context.Context, db dbtx.DBTX, j *claimed) error {
			return q.retry(ctx, db, j, err, retryIn)
		})
	}
}

// record runs an outcome update in a transaction, so finishing a recurring
// job and scheduling its next run happen together.
func (q *Queue) record(ctx context.Context, j *claimed, update func(context.Context, dbtx.DBTX, *claimed) error) {
	err := q.db.Tx(ctx, func(tx dbtx.DBTX) error {
		return update(ctx, tx, j)
	})
	if err != nil {
		q.log.ErrorContext(ctx, "record job outcome", logging.Err(err))
	}
}

// Updates check the attempt number, so a worker whose lock expired and whose
// job was claimed again can't overwrite the newer run's state.

func (q *Queue) done(ctx context.Context, db dbtx.DBTX, j *claimed) error {
	now := q.opts.Clock.Now()

	ok, err := q.update(ctx, db, j, `
		status = 'done', locked_until = NULL, last_error = NULL, finished_at = ?`, now.Unix())
	if err != nil || !ok {
		return err
	}

	return q.next(ctx, db, j, now)
}

func (q *Queue) fail(ctx context.Context, db dbtx.DBTX, j *claimed, cause error) error {
	now := q.opts.Clock.Now()

	ok, err := q.update(ctx, db, j, `
		status = 'failed', locked_until = NULL, last_error = ?, finished_at = ?`, cause.Error(), now.Unix())
	if err != nil || !ok {
		return err
	}

	return q.next(ctx, db, j, now)
}

func (q *Queue) retry(ctx context.Context, db dbtx.DBTX, j *claimed, cause error, in time.Duration) error {
	runAt := q.opts.Clock.Now().Add(in)
	_, err := q.update(ctx, db, j, `
		status = 'pending', locked_until = NULL, last_error = ?, run_at = ?`, cause.Error(), runAt.Unix())

	return err
}

// release puts a job interrupted by shutdown back, without using up an attempt.
func (q *Queue) release(ctx context.Context, db dbtx.DBTX, j *claimed) error {
	_, err := q.update(ctx, db, j, `
		status = 'pending', locked_until = NULL, attempts = attempts - 1, run_at = ?`, q.opts.Clock.Now().Unix())

	return err
}

func (q *Queue) update(ctx context.Context, db dbtx.DBTX, j *claimed, set string, args ...any) (bool, error) {
	args = append(args, j.id, j.attempt)

	res, err := db.ExecContext(ctx, `UPDATE jobs SET `+set+` WHERE id = ? AND status = 'running' AND attempts = ?`, args...)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if n == 0 && err == nil {
		q.log.WarnContext(ctx, "job was claimed again elsewhere; outcome dropped")
	}

	return n == 1, err
}

// next schedules the following run of a recurring job.
func (q *Queue) next(ctx context.Context, db dbtx.DBTX, j *claimed, now time.Time) error {
	q.mu.Lock()
	r, ok := q.every[j.kind]
	q.mu.Unlock()

	if !ok {
		return nil
	}

	return q.scheduleNext(ctx, db, r, now.Add(r.interval))
}

// safeCall runs a handler, turning a panic into an error.
func safeCall(ctx context.Context, h handler, payload []byte) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()

	return h(ctx, payload)
}

// backoff is exponential from backoffBase, capped at backoffMax, with jitter
// so many failing jobs don't retry in lockstep: a random value between half
// and the full step.
func backoff(attempt int) time.Duration {
	d := backoffMax
	if attempt < 20 {
		d = min(backoffBase<<(attempt-1), backoffMax)
	}

	return d/2 + rand.N(d/2+1)
}

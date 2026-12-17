package jobs

import (
	"context"
	"time"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/sqlite"
)

// record runs an outcome in a transaction, so finishing a recurring job and
// scheduling its next run happen together.
func (q *Queue) record(ctx context.Context, update func(ctx context.Context, tx sqlite.DBTX) error) {
	if err := q.db.Tx(ctx, func(tx sqlite.DBTX) error { return update(ctx, tx) }); err != nil {
		q.log.ErrorContext(ctx, "record job outcome", logging.Err(err))
	}
}

func (q *Queue) done(ctx context.Context, tx sqlite.DBTX, j *claimed) error {
	now := q.opts.Clock.Now()

	owned, err := markDone(ctx, tx, j, now)
	if err != nil || !q.owned(ctx, owned) {
		return err
	}

	return q.next(ctx, tx, j.kind, now)
}

func (q *Queue) fail(ctx context.Context, tx sqlite.DBTX, j *claimed, cause error) error {
	now := q.opts.Clock.Now()

	owned, err := markFailed(ctx, tx, j, cause, now)
	if err != nil || !q.owned(ctx, owned) {
		return err
	}

	return q.next(ctx, tx, j.kind, now)
}

func (q *Queue) retry(ctx context.Context, tx sqlite.DBTX, j *claimed, cause error, in time.Duration) error {
	owned, err := markRetry(ctx, tx, j, cause, q.opts.Clock.Now().Add(in))
	q.owned(ctx, owned)

	return err
}

// release puts a job interrupted by shutdown back, without using up an attempt.
func (q *Queue) release(ctx context.Context, tx sqlite.DBTX, j *claimed) error {
	owned, err := markReleased(ctx, tx, j, q.opts.Clock.Now())
	q.owned(ctx, owned)

	return err
}

// owned logs when a run's outcome is dropped because the job was claimed
// again meanwhile.
func (q *Queue) owned(ctx context.Context, owned bool) bool {
	if !owned {
		q.log.WarnContext(ctx, "job was claimed again elsewhere; outcome dropped")
	}

	return owned
}

// failLost fails jobs whose worker died on their last attempt, so a job that
// crashes the process can't be retried forever, and schedules the next run
// of recurring ones.
func (q *Queue) failLost(ctx context.Context, kinds []string) error {
	return q.db.Tx(ctx, func(tx sqlite.DBTX) error {
		now := q.opts.Clock.Now()

		lostJobs, err := failLostJobs(ctx, tx, kinds, now)
		if err != nil {
			return err
		}

		for _, l := range lostJobs {
			q.log.ErrorContext(ctx, "job failed", "kind", l.kind, "job", l.id, "error", errWorkerLost)

			if err := q.next(ctx, tx, l.kind, now); err != nil {
				return err
			}
		}

		return nil
	})
}

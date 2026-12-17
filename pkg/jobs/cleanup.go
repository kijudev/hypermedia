package jobs

import "context"

// cleanup is the built-in recurring job that deletes old history.
type cleanup struct{}

func (cleanup) Kind() string { return "jobs.cleanup" }

func (q *Queue) cleanup(ctx context.Context, _ cleanup) error {
	now := q.opts.Clock.Now()

	n, err := deleteFinished(ctx, q.conn.Write, now.Add(-q.opts.KeepDone), now.Add(-q.opts.KeepFailed))
	if err != nil {
		return err
	}

	if n > 0 {
		q.log.InfoContext(ctx, "deleted old jobs", "count", n)
	}

	return nil
}

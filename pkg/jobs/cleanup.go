package jobs

import "context"

// cleanup is the built-in recurring job that deletes old history.
type cleanup struct{}

func (cleanup) Kind() string { return "jobs.cleanup" }

func (q *Queue) cleanup(ctx context.Context, _ cleanup) error {
	now := q.opts.Clock.Now()

	res, err := q.conn.Write.ExecContext(ctx, `
		DELETE FROM jobs
		WHERE (status = 'done' AND finished_at < ?) OR (status = 'failed' AND finished_at < ?)`,
		now.Add(-q.opts.KeepDone).Unix(), now.Add(-q.opts.KeepFailed).Unix(),
	)
	if err != nil {
		return err
	}

	if n, _ := res.RowsAffected(); n > 0 {
		q.log.InfoContext(ctx, "deleted old jobs", "count", n)
	}

	return nil
}

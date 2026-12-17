package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"hypermedia/pkg/secure"
	"hypermedia/pkg/sqlite"
)

// All SQL of the package lives here. Outcome updates check the attempt
// number, so a worker whose lock expired and whose job was claimed again
// can't overwrite the newer run's state.

type newJob struct {
	kind        string
	payload     []byte
	runAt       time.Time
	unique      string
	maxAttempts int
	now         time.Time
}

type claimed struct {
	id          string
	kind        string
	payload     []byte
	attempt     int
	maxAttempts int
}

type lost struct {
	id   string
	kind string
}

const (
	queryInsert = `
		INSERT INTO jobs (id, kind, payload, status, max_attempts, run_at, unique_key, created_at)
		VALUES (?, ?, ?, ` + statusPending + `, ?, ?, ?, ?)
		ON CONFLICT (unique_key) WHERE unique_key IS NOT NULL AND status IN (` + statusPending + `, ` + statusRunning + `)
		DO NOTHING`

	queryByUnique = `
		SELECT id FROM jobs
		WHERE unique_key = ? AND status IN (` + statusPending + `, ` + statusRunning + `)`

	// queryClaim takes the next due job: pending and due, or running with an
	// expired lock and attempts left. Kinds are appended as an IN list.
	queryClaim = `
		UPDATE jobs
		SET status = ` + statusRunning + `, attempts = attempts + 1, locked_until = ?
		WHERE id = (
			SELECT id FROM jobs
			WHERE ((status = ` + statusPending + ` AND run_at <= ?)
			    OR (status = ` + statusRunning + ` AND locked_until <= ? AND attempts < max_attempts))
			  AND kind IN %s
			ORDER BY run_at
			LIMIT 1
		)
		RETURNING id, kind, payload, attempts, max_attempts`

	// queryFailLost fails running jobs whose lock expired on their last
	// attempt. Kinds are appended as an IN list.
	queryFailLost = `
		UPDATE jobs
		SET status = ` + statusFailed + `, locked_until = NULL, last_error = ?, finished_at = ?
		WHERE status = ` + statusRunning + ` AND locked_until <= ? AND attempts >= max_attempts
		  AND kind IN %s
		RETURNING id, kind`

	outcomeWhere = ` WHERE id = ? AND status = ` + statusRunning + ` AND attempts = ?`

	queryDone = `
		UPDATE jobs SET status = ` + statusDone + `, locked_until = NULL, last_error = NULL, finished_at = ?` + outcomeWhere

	queryFailed = `
		UPDATE jobs SET status = ` + statusFailed + `, locked_until = NULL, last_error = ?, finished_at = ?` + outcomeWhere

	queryRetry = `
		UPDATE jobs SET status = ` + statusPending + `, locked_until = NULL, last_error = ?, run_at = ?` + outcomeWhere

	queryRelease = `
		UPDATE jobs SET status = ` + statusPending + `, locked_until = NULL, attempts = attempts - 1, run_at = ?` + outcomeWhere

	queryDeleteFinished = `
		DELETE FROM jobs
		WHERE (status = ` + statusDone + ` AND finished_at < ?) OR (status = ` + statusFailed + ` AND finished_at < ?)`
)

// insertJob stores a job and returns its ID; with a unique key that is
// taken, it returns the ID of the job holding it.
func insertJob(ctx context.Context, db sqlite.DBTX, j newJob) (string, error) {
	var unique any
	if j.unique != "" {
		unique = j.unique
	}

	id := secure.GenerateID(idPrefix)

	res, err := db.ExecContext(ctx, queryInsert,
		id, j.kind, string(j.payload), j.maxAttempts, j.runAt.Unix(), unique, j.now.Unix())
	if err != nil {
		return "", err
	}

	if n, _ := res.RowsAffected(); n == 1 {
		return id, nil
	}

	err = db.QueryRowContext(ctx, queryByUnique, j.unique).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("unique job %q vanished", j.unique)
	}

	return id, err
}

// claimJob takes the next due job of one of kinds, or returns nil.
func claimJob(ctx context.Context, db sqlite.DBTX, kinds []string, now, lease time.Time) (*claimed, error) {
	args := append([]any{lease.Unix(), now.Unix(), now.Unix()}, kindArgs(kinds)...)

	var j claimed
	var payload string

	err := db.QueryRowContext(ctx, fmt.Sprintf(queryClaim, inList(len(kinds))), args...).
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

// failLostJobs fails jobs of kinds whose worker died on their last attempt.
func failLostJobs(ctx context.Context, db sqlite.DBTX, kinds []string, now time.Time) ([]lost, error) {
	args := append([]any{errWorkerLost, now.Unix(), now.Unix()}, kindArgs(kinds)...)

	rows, err := db.QueryContext(ctx, fmt.Sprintf(queryFailLost, inList(len(kinds))), args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var out []lost

	for rows.Next() {
		var l lost
		if err := rows.Scan(&l.id, &l.kind); err != nil {
			return nil, err
		}

		out = append(out, l)
	}

	return out, rows.Err()
}

func markDone(ctx context.Context, db sqlite.DBTX, j *claimed, now time.Time) (bool, error) {
	return outcome(ctx, db, queryDone, now.Unix(), j.id, j.attempt)
}

func markFailed(ctx context.Context, db sqlite.DBTX, j *claimed, cause error, now time.Time) (bool, error) {
	return outcome(ctx, db, queryFailed, cause.Error(), now.Unix(), j.id, j.attempt)
}

func markRetry(ctx context.Context, db sqlite.DBTX, j *claimed, cause error, runAt time.Time) (bool, error) {
	return outcome(ctx, db, queryRetry, cause.Error(), runAt.Unix(), j.id, j.attempt)
}

// markReleased puts a job back without using up its attempt.
func markReleased(ctx context.Context, db sqlite.DBTX, j *claimed, now time.Time) (bool, error) {
	return outcome(ctx, db, queryRelease, now.Unix(), j.id, j.attempt)
}

// outcome runs an outcome update and reports whether this run still owned
// the job.
func outcome(ctx context.Context, db sqlite.DBTX, query string, args ...any) (bool, error) {
	res, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()

	return n == 1, err
}

func deleteFinished(ctx context.Context, db sqlite.DBTX, doneBefore, failedBefore time.Time) (int64, error) {
	res, err := db.ExecContext(ctx, queryDeleteFinished, doneBefore.Unix(), failedBefore.Unix())
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// inList is "(?, ?, ?)" for n values.
func inList(n int) string {
	return "(" + strings.TrimSuffix(strings.Repeat("?, ", n), ", ") + ")"
}

func kindArgs(kinds []string) []any {
	args := make([]any, len(kinds))
	for i, k := range kinds {
		args[i] = k
	}

	return args
}

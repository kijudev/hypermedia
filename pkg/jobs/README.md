# jobs

`pkg/jobs` is a durable job queue in SQLite. Jobs survive restarts and crashes, are retried with backoff, and can run later, on a schedule, or only if a transaction commits.

**Delivery is at least once.** A handler can run twice for the same job (e.g. the process crashed after the work but before recording it), so handlers must be safe to repeat: check before acting, use unique keys, make writes idempotent.

## Defining a job

A job is a [msg](../msg/README.md) message: a JSON-serializable struct with a stable kind name. The kind is stored in the database, so it must not change when the Go type is renamed.

```go
type Welcome struct{ UserID, To string }

func (Welcome) Kind() string { return "mail.welcome" }
```

## Handling

Register the one handler per kind while wiring, before `Start`; the name shows up in logs:

```go
jobs.Handle(q, "send-welcome", func(ctx context.Context, j mail.Welcome) error {
	return mailer.Send(ctx, welcomeMessage(j.To))
})
```

| Handler returns      | Result                                                                                            |
| -------------------- | ------------------------------------------------------------------------------------------------- |
| `nil`                | `done`                                                                                            |
| an error             | retried after backoff (10s, 20s, 40s, ... up to 1h, with jitter); `failed` after the last attempt |
| `msg.Permanent(err)` | `failed` at once, no retries (e.g. bad payload)                                                   |
| a panic              | treated as an error                                                                               |

The handler's context carries `kind`, `handler`, `job` and `attempt` as log attributes and ends after `Options.Timeout`.

## Enqueueing

```go
id, err := q.Enqueue(ctx, mail.Welcome{To: email})

q.Enqueue(ctx, job, jobs.Delay(10*time.Minute))  // not before 10 min from now
q.Enqueue(ctx, job, jobs.At(t))                  // not before t
q.Enqueue(ctx, job, jobs.Unique("welcome:"+id))  // skipped while one with this key is pending or running
q.Enqueue(ctx, job, jobs.MaxAttempts(10))        // instead of Options.MaxAttempts
```

With `Unique`, a skipped enqueue returns the existing job's ID. The key is free again once that job is done or failed.

### In a transaction

Enqueue next to the business write, so the job exists only if the transaction commits (see [sqlite](../sqlite/README.md#transactions)):

```go
err := s.db.Tx(ctx, func(tx sqlite.DBTX) error {
	if err := s.repo.WithTx(tx).CreateUser(ctx, u); err != nil {
		return err
	}

	_, err := s.jobs.WithTx(tx).Enqueue(ctx, mail.Welcome{UserID: u.ID, To: u.Email})

	return err
})
```

Workers pick up jobs enqueued in a transaction on their next poll (about a second); other enqueues wake a worker at once.

## Recurring

```go
jobs.Every(q, time.Hour, auth.SweepSessions{})
```

The first run is due when the app starts; each run schedules the next `interval` after it finishes (successfully or finally failed). Only one run is ever waiting, however often the app restarts. The kind needs a handler.

The queue itself runs `jobs.cleanup` hourly: done jobs older than `KeepDone` and failed ones older than `KeepFailed` are deleted.

## Setup

```go
queue := jobs.New(jobs.Options{
	DB:      db, // *sqlite.DB; required
	Logger:  logging.Module(logger, "jobs"),
	Workers: cfg.Jobs.Workers,
	// ... other settings from cfg.Jobs
})

jobs.Migrations // a migrate.Module, for migrate.Up
err := queue.Start(ctx)   // after bus.Start; schedules recurring jobs, starts workers
err = queue.Shutdown(ctx) // after the HTTP server, before bus.Shutdown
```

| Option         | Default | Meaning                                  |
| -------------- | ------- | ---------------------------------------- |
| `DB`           | -       | required; `New` panics without it        |
| `Workers`      | 4       | jobs running at once                     |
| `PollInterval` | 1s      | how often idle workers look for due jobs |
| `Timeout`      | 5m      | per run; the job's context ends then     |
| `MaxAttempts`  | 5       | runs before `failed`                     |
| `KeepDone`     | 7 days  | history of done jobs                     |
| `KeepFailed`   | 30 days | history of failed jobs                   |
| `Clock`        | system  | time source; a fake one in tests         |

## How it works

| Topic         | Behaviour                                                                                                                  |
| ------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Claiming      | one `UPDATE ... RETURNING` on the single writer: the next due job of a kind this process handles                           |
| Lock          | a claimed job is locked for `Timeout` + 30s; if the worker dies, it is claimed again after that                            |
| Lost worker   | a job whose lock expired on its last attempt (e.g. it crashed the process) is `failed` with "worker lost", never run again |
| Stale runs    | outcomes are recorded only if the job wasn't claimed again meanwhile (checked by attempt number)                           |
| Unknown kinds | left alone, e.g. jobs from a newer version of the app                                                                      |
| Shutdown      | no new claims; running jobs get until `Shutdown`'s ctx ends, then are cancelled and put back without using an attempt             |

## Table

`jobs`: `id` (`job_...`), `kind`, `payload` (JSON), `status` (`pending`, `running`, `done`, `failed`), `attempts`, `max_attempts`, `run_at`, `locked_until`, `last_error`, `unique_key`, `created_at`, `finished_at`. Times are Unix seconds.

```sql
-- what failed recently
SELECT kind, last_error, datetime(finished_at, 'unixepoch') FROM jobs WHERE status = 'failed' ORDER BY finished_at DESC;
```

// Package jobs is a durable job queue in SQLite.
//
// Jobs survive restarts and crashes and are retried with backoff. Delivery is
// at least once: a handler may run twice for the same job (e.g. after a crash
// mid-run), so handlers must be safe to repeat.
//
// Jobs are msg.Messages, matched to their one handler by kind:
//
//	type Welcome struct{ To string }
//	func (Welcome) Kind() string { return "mail.welcome" }
//
//	jobs.Handle(q, "send-welcome", func(ctx context.Context, j Welcome) error { ... })
//	q.Enqueue(ctx, Welcome{To: email}, jobs.Delay(time.Minute))
//	q.WithTx(tx).Enqueue(ctx, Welcome{To: email}) // with the business write
//	jobs.Every(q, time.Hour, SweepSessions{})
package jobs

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"hypermedia/pkg/clock"
	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/msg"
	"hypermedia/pkg/secure"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Options struct {
	Workers      int           // goroutines running jobs; DefaultWorkers
	PollInterval time.Duration // how often idle workers look for jobs; DefaultPollInterval
	Timeout      time.Duration // per run of a job; DefaultTimeout
	MaxAttempts  int           // default for Enqueue; DefaultMaxAttempts
	KeepDone     time.Duration // history kept for done jobs; DefaultKeepDone
	KeepFailed   time.Duration // history kept for failed jobs; DefaultKeepFailed
	Clock        clock.Clock   // default clock.System
	Logger       *slog.Logger
}

// DB is the database a Queue uses; *sqlite.DB satisfies it.
type DB interface {
	Conn() dbtx.Conn
	dbtx.Transactor
}

// Queue enqueues jobs and, through Run, works on them. Register handlers and
// recurring jobs before Run.
type Queue struct {
	*core
	conn dbtx.Conn
	inTx bool
}

// core is what every copy of a Queue (see WithTx) shares.
type core struct {
	db   DB
	opts Options
	log  *slog.Logger

	mu       sync.Mutex
	handlers map[string]*handler // by kind
	every    map[string]recurring
	started  bool

	wake chan struct{}
}

type handler struct {
	name string
	run  func(ctx context.Context, payload []byte) error
}

type recurring struct {
	interval time.Duration
	job      msg.Message
}

func New(db DB, opts Options) *Queue {
	if opts.Workers <= 0 {
		opts.Workers = DefaultWorkers
	}

	if opts.PollInterval <= 0 {
		opts.PollInterval = DefaultPollInterval
	}

	if opts.Timeout <= 0 {
		opts.Timeout = DefaultTimeout
	}

	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = DefaultMaxAttempts
	}

	if opts.KeepDone <= 0 {
		opts.KeepDone = DefaultKeepDone
	}

	if opts.KeepFailed <= 0 {
		opts.KeepFailed = DefaultKeepFailed
	}

	if opts.Clock == nil {
		opts.Clock = clock.System{}
	}

	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}

	q := &Queue{
		core: &core{
			db:       db,
			opts:     opts,
			log:      log,
			handlers: map[string]*handler{},
			every:    map[string]recurring{},
			wake:     make(chan struct{}, 1),
		},
		conn: db.Conn(),
	}

	Handle(q, "cleanup", q.cleanup)
	Every(q, cleanupInterval, cleanup{})

	return q
}

// Handle registers fn as the one handler for jobs of kind T, under a name
// used in logs. Call it while wiring the app, before Run; registering a kind
// twice or after Run panics. Payloads that don't decode fail permanently.
func Handle[T msg.Message](q *Queue, name string, fn msg.Handler[T]) {
	kind := msg.KindOf[T]()

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.started {
		panic("jobs: Handle after Run")
	}

	if _, ok := q.handlers[kind]; ok {
		panic("jobs: two handlers for " + kind)
	}

	q.handlers[kind] = &handler{
		name: name,
		run: func(ctx context.Context, payload []byte) error {
			var job T
			if err := json.Unmarshal(payload, &job); err != nil {
				return msg.Permanent(fmt.Errorf("decode payload: %w", err))
			}

			return msg.Call(ctx, fn, job)
		},
	}
}

// Every runs job every interval, starting when the app first runs. Only one
// copy is ever waiting, however many times the app restarts. The next run is
// scheduled when one finishes, whether it succeeded or finally failed.
func Every(q *Queue, interval time.Duration, job msg.Message) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.started {
		panic("jobs: Every after Run")
	}

	q.every[job.Kind()] = recurring{interval: interval, job: job}
}

// WithTx returns a Queue whose Enqueue writes in tx, so the job exists only
// if the transaction commits. Workers pick it up on their next poll.
func (q *Queue) WithTx(tx dbtx.DBTX) *Queue {
	return &Queue{core: q.core, conn: q.conn.WithTx(tx), inTx: true}
}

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

	id, err := insert(ctx, q.conn.Write, job.Kind(), payload, o, now)
	if err != nil {
		return "", fmt.Errorf("jobs: enqueue %s: %w", job.Kind(), err)
	}

	if !q.inTx && !o.runAt.After(now) {
		q.notify()
	}

	return id, nil
}

func insert(ctx context.Context, db dbtx.DBTX, kind string, payload []byte, o enqueueOptions, now time.Time) (string, error) {
	var unique any
	if o.unique != "" {
		unique = o.unique
	}

	id := secure.ID(idPrefix)

	res, err := db.ExecContext(ctx, `
		INSERT INTO jobs (id, kind, payload, status, max_attempts, run_at, unique_key, created_at)
		VALUES (?, ?, ?, 'pending', ?, ?, ?, ?)
		ON CONFLICT (unique_key) WHERE unique_key IS NOT NULL AND status IN ('pending', 'running')
		DO NOTHING`,
		id, kind, string(payload), o.maxAttempts, o.runAt.Unix(), unique, now.Unix(),
	)
	if err != nil {
		return "", err
	}

	if n, _ := res.RowsAffected(); n == 1 {
		return id, nil
	}

	// A job with this key is already waiting or running.
	err = db.QueryRowContext(ctx, `
		SELECT id FROM jobs
		WHERE unique_key = ? AND status IN ('pending', 'running')`, o.unique,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("unique job %q vanished", o.unique)
	}

	return id, err
}

// notify wakes one idle worker without waiting.
func (q *Queue) notify() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

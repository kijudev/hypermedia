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
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"hypermedia/pkg/clock"
	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/msg"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Options struct {
	// Zero values get the defaults noted.
	Workers      int           // goroutines running jobs; DefaultWorkers
	PollInterval time.Duration // how often idle workers look for jobs; DefaultPollInterval
	Timeout      time.Duration // per run of a job; DefaultTimeout
	MaxAttempts  int           // default for Enqueue; DefaultMaxAttempts
	KeepDone     time.Duration // history kept for done jobs; DefaultKeepDone
	KeepFailed   time.Duration // history kept for failed jobs; DefaultKeepFailed
	Clock        clock.Clock   // clock.System
	Logger       *slog.Logger  // slog.Default()
}

func (o Options) withDefaults() Options {
	if o.Workers <= 0 {
		o.Workers = DefaultWorkers
	}

	if o.PollInterval <= 0 {
		o.PollInterval = DefaultPollInterval
	}

	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}

	if o.MaxAttempts <= 0 {
		o.MaxAttempts = DefaultMaxAttempts
	}

	if o.KeepDone <= 0 {
		o.KeepDone = DefaultKeepDone
	}

	if o.KeepFailed <= 0 {
		o.KeepFailed = DefaultKeepFailed
	}

	if o.Clock == nil {
		o.Clock = clock.System{}
	}

	if o.Logger == nil {
		o.Logger = slog.Default()
	}

	return o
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
	opts = opts.withDefaults()

	q := &Queue{
		core: &core{
			db:       db,
			opts:     opts,
			log:      opts.Logger,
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

// notify wakes one idle worker without waiting.
func (q *Queue) notify() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

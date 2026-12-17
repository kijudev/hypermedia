// Package events is an in-memory, asynchronous event bus, typed by Go type.
//
//	type UserRegistered struct{ UserID, Email string }
//
//	events.Subscribe(bus, "send-welcome", func(ctx context.Context, e auth.UserRegistered) error {
//		return q.Enqueue(ctx, mail.Welcome{To: e.Email})
//	})
//
//	err := events.Publish(ctx, bus, auth.UserRegistered{UserID: u.ID, Email: u.Email})
//
// Each subscriber has its own goroutine and buffered queue and gets events in
// publish order. Events live only in memory and are lost on a crash: work
// that must happen goes through a job, enqueued by the handler.
package events

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"sync"
	"time"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/run"
)

// ErrClosed is returned by Publish once the bus is shutting down.
var ErrClosed = errors.New("events: bus closed")

type Options struct {
	// Buffer is each subscriber's queue size; when full, Publish waits.
	// Defaults to DefaultBuffer.
	Buffer int

	// DrainTimeout is how long queued events get to be handled on shutdown
	// when not under run.Run; under it the bus drains until run.Deadline.
	// Defaults to DefaultDrainTimeout.
	DrainTimeout time.Duration
	Logger       *slog.Logger
}

// Bus delivers events to subscribers. Subscribe before Run; Run is a
// run.Component.
type Bus struct {
	opts Options
	log  *slog.Logger

	mu       sync.RWMutex
	subs     map[reflect.Type][]*subscriber
	started  bool
	closed   bool
	inflight sync.WaitGroup // Publish calls that may still send

	done   chan struct{} // closed when shutdown starts: wakes blocked publishers
	sealed chan struct{} // closed once no publisher can send any more
	hard   context.Context
	stop   context.CancelFunc // cancels hard: drain deadline passed
	wg     sync.WaitGroup
}

type envelope struct {
	ctx   context.Context
	event any
}

type subscriber struct {
	name   string
	event  string // event type name, for logs
	queue  chan envelope
	handle func(ctx context.Context, e any) error
}

func New(opts Options) *Bus {
	if opts.Buffer <= 0 {
		opts.Buffer = DefaultBuffer
	}

	if opts.DrainTimeout <= 0 {
		opts.DrainTimeout = DefaultDrainTimeout
	}

	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}

	hard, stop := context.WithCancel(context.Background())

	return &Bus{
		opts:   opts,
		log:    log,
		subs:   map[reflect.Type][]*subscriber{},
		done:   make(chan struct{}),
		sealed: make(chan struct{}),
		hard:   hard,
		stop:   stop,
	}
}

// Subscribe registers fn for events of type T, under a name used in logs.
// Call it while wiring the app, before Run; later calls panic.
func Subscribe[T any](b *Bus, name string, fn func(ctx context.Context, e T) error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.started {
		panic("events: Subscribe after Run")
	}

	t := reflect.TypeFor[T]()
	b.subs[t] = append(b.subs[t], &subscriber{
		name:  name,
		event: t.String(),
		queue: make(chan envelope, b.opts.Buffer),
		handle: func(ctx context.Context, e any) error {
			return fn(ctx, e.(T))
		},
	})
}

// Publish queues e for every subscriber of type T and returns once it is
// queued, not handled. It waits while a subscriber's queue is full, until
// ctx is cancelled (returning ctx.Err()) or the bus shuts down (ErrClosed);
// subscribers before that one already have the event. With no subscribers
// it does nothing.
//
// Handlers get a context with ctx's values (request ID, logging attributes)
// but not its cancellation, so they outlive the request.
func Publish[T any](ctx context.Context, b *Bus, e T) error {
	// The lock is held only to check and register; waiting on a full queue
	// happens outside it, so a Publish before Run can't block Run.
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()

		return ErrClosed
	}

	subs := b.subs[reflect.TypeFor[T]()]
	b.inflight.Add(1)
	b.mu.RUnlock()

	defer b.inflight.Done()

	env := envelope{ctx: context.WithoutCancel(ctx), event: e}

	for _, s := range subs {
		if err := b.send(ctx, s, env); err != nil {
			return err
		}

		logging.Trace(ctx, b.log, "event queued", "event", s.event, "subscriber", s.name)
	}

	return nil
}

// send queues env for s, waiting only when the queue is full.
func (b *Bus) send(ctx context.Context, s *subscriber, env envelope) error {
	select {
	case s.queue <- env:
		return nil
	default:
	}

	select {
	case s.queue <- env:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-b.done:
		return ErrClosed
	}
}

// Run starts the subscribers and blocks until ctx is cancelled. Then it stops
// accepting events and lets subscribers handle what is queued, until
// run.Deadline (or DrainTimeout); events still queued after that are logged
// as lost.
func (b *Bus) Run(ctx context.Context) error {
	b.mu.Lock()
	b.started = true

	for _, subs := range b.subs {
		for _, s := range subs {
			b.wg.Add(1)

			go b.work(s)
		}
	}

	b.mu.Unlock()

	<-ctx.Done()

	// Refuse new publishes, wake the blocked ones and wait for them to
	// return, so nothing can be queued after this point.
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	close(b.done)
	b.inflight.Wait()
	close(b.sealed)

	finished := make(chan struct{})
	go func() {
		b.wg.Wait()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(b.drainTime(ctx)):
		b.stop()
		b.log.Warn("drain timed out; cancelling handlers")
		<-finished
	}

	b.stop()

	if lost := b.queued(); lost > 0 {
		b.log.Error("events lost on shutdown", "count", lost)
	}

	return nil
}

func (b *Bus) drainTime(ctx context.Context) time.Duration {
	if t, ok := run.Deadline(ctx); ok {
		return time.Until(t)
	}

	return b.opts.DrainTimeout
}

// work handles s's events in order until the bus is sealed, then drains.
// Once the drain deadline passes it stops; what is still queued is lost.
func (b *Bus) work(s *subscriber) {
	defer b.wg.Done()

	for b.hard.Err() == nil {
		select {
		case env := <-s.queue:
			b.deliver(s, env)
		case <-b.sealed:
			b.drain(s)

			return
		}
	}
}

// drain handles what is left in s's queue until it is empty or the drain
// deadline passes.
func (b *Bus) drain(s *subscriber) {
	for b.hard.Err() == nil {
		select {
		case env := <-s.queue:
			b.deliver(s, env)
		default:
			return
		}
	}
}

// deliver runs one handler: errors and panics are logged, never propagated.
// The handler's context is cancelled only if the drain deadline passes.
func (b *Bus) deliver(s *subscriber, env envelope) {
	ctx, cancel := context.WithCancel(env.ctx)
	defer cancel()

	stop := context.AfterFunc(b.hard, cancel)
	defer stop()

	attrs := []any{"event", s.event, "subscriber", s.name}

	defer func() {
		if p := recover(); p != nil {
			b.log.ErrorContext(ctx, "event handler panicked", append(attrs, "panic", fmt.Sprint(p))...)
		}
	}()

	start := time.Now()

	if err := s.handle(ctx, env.event); err != nil {
		b.log.ErrorContext(ctx, "event handler failed", append(attrs, logging.Err(err))...)

		return
	}

	logging.Trace(ctx, b.log, "event handled", append(attrs, "took", time.Since(start))...)
}

func (b *Bus) queued() int {
	n := 0

	for _, subs := range b.subs {
		for _, s := range subs {
			n += len(s.queue)
		}
	}

	return n
}

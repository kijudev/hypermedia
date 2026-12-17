// Package events is an in-memory, asynchronous event bus. Events are
// msg.Messages, matched to handlers by kind.
//
//	type UserRegistered struct{ UserID, Email string }
//	func (UserRegistered) Kind() string { return "auth.user_registered" }
//
//	events.Handle(bus, "send-welcome", func(ctx context.Context, e auth.UserRegistered) error {
//		_, err := q.Enqueue(ctx, mail.Welcome{To: e.Email})
//		return err
//	})
//
//	err := bus.Publish(ctx, auth.UserRegistered{UserID: u.ID, Email: u.Email})
//
// An event can have many handlers; each has its own goroutine and buffered
// queue and gets events in publish order. Events live only in memory and are
// lost on a crash: work that must happen goes through a job, enqueued by the
// handler.
package events

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/msg"
	"hypermedia/pkg/run"
)

// ErrClosed is returned by Publish once the bus is shutting down.
var ErrClosed = errors.New("events: bus closed")

type Options struct {
	// Buffer is each handler's queue size; when full, Publish waits.
	// Defaults to DefaultBuffer.
	Buffer int

	// DrainTimeout is how long queued events get to be handled on shutdown
	// when not under run.Run; under it the bus drains until run.Deadline.
	// Defaults to DefaultDrainTimeout.
	DrainTimeout time.Duration
	Logger       *slog.Logger
}

// Bus delivers events to handlers. Register handlers before Run; Run is a
// run.Component.
type Bus struct {
	opts Options
	log  *slog.Logger

	mu       sync.RWMutex
	handlers map[string][]*handler // by kind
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
	event msg.Message
}

type handler struct {
	name   string
	kind   string
	queue  chan envelope
	handle func(ctx context.Context, e msg.Message) error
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
		opts:     opts,
		log:      log,
		handlers: map[string][]*handler{},
		done:     make(chan struct{}),
		sealed:   make(chan struct{}),
		hard:     hard,
		stop:     stop,
	}
}

// Handle registers fn for events of kind T, under a name used in logs; an
// event kind can have many handlers. Call it while wiring the app, before
// Run; later calls panic.
func Handle[T msg.Message](b *Bus, name string, fn msg.Handler[T]) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.started {
		panic("events: Handle after Run")
	}

	kind := msg.KindOf[T]()
	b.handlers[kind] = append(b.handlers[kind], &handler{
		name:  name,
		kind:  kind,
		queue: make(chan envelope, b.opts.Buffer),
		handle: func(ctx context.Context, e msg.Message) error {
			m, ok := e.(T)
			if !ok {
				return fmt.Errorf("kind %s: got %T, handler wants %T", kind, e, m)
			}

			return msg.Call(ctx, fn, m)
		},
	})
}

// Publish queues e for every handler of its kind and returns once it is
// queued, not handled. It waits while a handler's queue is full, until ctx
// is cancelled (returning ctx.Err()) or the bus shuts down (ErrClosed);
// handlers before that one already have the event. With no handlers it does
// nothing.
//
// Handlers get a context with ctx's values (request ID, logging attributes)
// but not its cancellation, so they outlive the request.
func (b *Bus) Publish(ctx context.Context, e msg.Message) error {
	// The lock is held only to check and register; waiting on a full queue
	// happens outside it, so a Publish before Run can't block Run.
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()

		return ErrClosed
	}

	hs := b.handlers[e.Kind()]
	b.inflight.Add(1)
	b.mu.RUnlock()

	defer b.inflight.Done()

	env := envelope{ctx: context.WithoutCancel(ctx), event: e}

	for _, h := range hs {
		if err := b.send(ctx, h, env); err != nil {
			return err
		}

		logging.Trace(ctx, b.log, "event queued", "kind", h.kind, "handler", h.name)
	}

	return nil
}

// send queues env for h, waiting only when the queue is full.
func (b *Bus) send(ctx context.Context, h *handler, env envelope) error {
	select {
	case h.queue <- env:
		return nil
	default:
	}

	select {
	case h.queue <- env:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-b.done:
		return ErrClosed
	}
}

// Run starts the handlers and blocks until ctx is cancelled. Then it stops
// accepting events and lets handlers finish what is queued, until
// run.Deadline (or DrainTimeout); events still queued after that are logged
// as lost.
func (b *Bus) Run(ctx context.Context) error {
	b.mu.Lock()
	b.started = true

	for _, hs := range b.handlers {
		for _, h := range hs {
			b.wg.Add(1)

			go b.work(h)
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

// work handles h's events in order until the bus is sealed, then drains.
// Once the drain deadline passes it stops; what is still queued is lost.
func (b *Bus) work(h *handler) {
	defer b.wg.Done()

	for b.hard.Err() == nil {
		select {
		case env := <-h.queue:
			b.deliver(h, env)
		case <-b.sealed:
			b.drain(h)

			return
		}
	}
}

// drain handles what is left in h's queue until it is empty or the drain
// deadline passes.
func (b *Bus) drain(h *handler) {
	for b.hard.Err() == nil {
		select {
		case env := <-h.queue:
			b.deliver(h, env)
		default:
			return
		}
	}
}

// deliver runs one handler; errors (panics included) are logged, never
// propagated. The handler's context is cancelled only if the drain deadline
// passes.
func (b *Bus) deliver(h *handler, env envelope) {
	ctx, cancel := context.WithCancel(env.ctx)
	defer cancel()

	stop := context.AfterFunc(b.hard, cancel)
	defer stop()

	ctx = logging.WithAttrs(ctx, "kind", h.kind, "handler", h.name)
	start := time.Now()

	if err := h.handle(ctx, env.event); err != nil {
		b.log.ErrorContext(ctx, "event handler failed", logging.Err(err))

		return
	}

	logging.Trace(ctx, b.log, "event handled", "took", time.Since(start))
}

func (b *Bus) queued() int {
	n := 0

	for _, hs := range b.handlers {
		for _, h := range hs {
			n += len(h.queue)
		}
	}

	return n
}

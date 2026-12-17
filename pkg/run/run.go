// Package run starts the app's long-running parts in order and stops them in
// reverse order: on SIGINT/SIGTERM, or as soon as one of them stops.
//
//	err := run.Run(ctx, run.Options{ShutdownTimeout: 10 * time.Second, Logger: logger},
//		run.Component{Name: "events", Run: bus.Run},     // stopped last
//		run.Component{Name: "http", Run: run.HTTPServer(srv)}, // stopped first
//	)
package run

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Component is one long-running part. Run must block until ctx is cancelled,
// then clean up by Deadline(ctx) and return. Returning earlier, with or
// without an error, stops the whole app.
type Component struct {
	Name string
	Run  func(ctx context.Context) error
}

type Options struct {
	// ShutdownTimeout is how long all components together get to stop after
	// shutdown starts. After that Run gives up on them and returns an error.
	// Defaults to DefaultShutdownTimeout.
	ShutdownTimeout time.Duration
	Logger          *slog.Logger // defaults to slog.Default()
}

func (o Options) withDefaults() Options {
	if o.ShutdownTimeout <= 0 {
		o.ShutdownTimeout = DefaultShutdownTimeout
	}

	if o.Logger == nil {
		o.Logger = slog.Default()
	}

	return o
}

// Run starts the components in order and blocks until shutdown. Shutdown
// starts on SIGINT/SIGTERM or when any component returns; components are then
// stopped one at a time in reverse order (the last started stops first), each
// one waited for before the next is cancelled, all within ShutdownTimeout.
//
// It returns the errors of components that failed, joined; a clean shutdown
// returns nil. After the first signal, signals go back to their default, so a
// second Ctrl-C kills the process at once.
func Run(ctx context.Context, opts Options, components ...Component) error {
	opts = opts.withDefaults()
	log := opts.Logger

	sigCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	dl := &deadline{}
	base := context.WithValue(ctx, deadlineKey{}, dl)

	cancels := make([]context.CancelFunc, len(components))
	errs := make([]error, len(components))
	finished := make([]bool, len(components))
	stopped := make(chan int, len(components))

	defer func() {
		for _, cancel := range cancels {
			cancel()
		}
	}()

	for i, c := range components {
		cctx, cancel := context.WithCancel(base)
		cancels[i] = cancel

		go func() {
			errs[i] = safeRun(cctx, c)
			stopped <- i
		}()

		log.Info("started", "component", c.Name)
	}

	var failed []error

	collect := func(i int) {
		finished[i] = true
		name, err := components[i].Name, errs[i]

		if err != nil && !errors.Is(err, context.Canceled) {
			log.Error("stopped", "component", name, "error", err)
			failed = append(failed, fmt.Errorf("%s: %w", name, err))

			return
		}

		log.Info("stopped", "component", name)
	}

	select {
	case <-sigCtx.Done():
		log.Info("shutting down", "reason", "signal")
	case i := <-stopped:
		collect(i)
		log.Info("shutting down", "reason", "component stopped", "component", components[i].Name)
	}

	stopSignals()

	dl.set(time.Now().Add(opts.ShutdownTimeout * deadlinePercent / 100))

	timeout := time.NewTimer(opts.ShutdownTimeout)
	defer timeout.Stop()

	for i := len(components) - 1; i >= 0; i-- {
		if finished[i] {
			continue
		}

		log.Debug("stopping", "component", components[i].Name)
		cancels[i]()

		for !finished[i] {
			select {
			case j := <-stopped:
				collect(j)
			case <-timeout.C:
				var running []string
				for j, done := range finished {
					if !done {
						running = append(running, components[j].Name)
					}
				}

				log.Error("shutdown timed out", "still_running", running)

				return errors.Join(append(failed, fmt.Errorf("shutdown timed out: %v still running", running))...)
			}
		}
	}

	return errors.Join(failed...)
}

type deadlineKey struct{}

type deadline struct {
	mu sync.Mutex
	t  time.Time
}

func (d *deadline) set(t time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.t = t
}

// Deadline tells a component, once its context is cancelled, by when it must
// have finished stopping. ok is false before shutdown starts or outside Run.
func Deadline(ctx context.Context) (t time.Time, ok bool) {
	d, _ := ctx.Value(deadlineKey{}).(*deadline)
	if d == nil {
		return time.Time{}, false
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	return d.t, !d.t.IsZero()
}

// safeRun turns a panic in a component into an error, so it shuts the app
// down cleanly instead of crashing it.
func safeRun(ctx context.Context, c Component) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()

	return c.Run(ctx)
}

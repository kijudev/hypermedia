// Package run starts the app's long-running parts together and stops them
// together: on SIGINT/SIGTERM, or as soon as one of them stops.
//
//	err := run.Run(ctx, run.Options{ShutdownTimeout: 10 * time.Second, Logger: logger},
//		run.Component{Name: "http", Run: run.HTTPServer(srv, 10*time.Second)},
//		run.Component{Name: "jobs", Run: workers.Run},
//	)
package run

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Component is one long-running part. Run must block until ctx is cancelled,
// then clean up and return. Returning earlier, with or without an error,
// stops the whole app.
type Component struct {
	Name string
	Run  func(ctx context.Context) error
}

type Options struct {
	// ShutdownTimeout is how long components get to return after shutdown
	// starts. After that Run gives up on them and returns an error.
	ShutdownTimeout time.Duration
	Logger          *slog.Logger
}

type result struct {
	name string
	err  error
}

// Run starts every component and blocks until all have returned or the
// shutdown timeout has passed. It returns the errors of components that
// failed, joined; a clean shutdown returns nil.
//
// After the first SIGINT/SIGTERM, signals go back to their default, so a
// second Ctrl-C kills the process at once.
func Run(ctx context.Context, opts Options, components ...Component) error {
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	sigCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	done := make(chan result, len(components))
	for _, c := range components {
		go func() {
			done <- result{name: c.Name, err: safeRun(ctx, c)}
		}()

		log.Info("started", "component", c.Name)
	}

	var errs []error

	collect := func(r result) {
		if r.err != nil && !errors.Is(r.err, context.Canceled) {
			log.Error("stopped", "component", r.name, "error", r.err)
			errs = append(errs, fmt.Errorf("%s: %w", r.name, r.err))

			return
		}

		log.Info("stopped", "component", r.name)
	}

	remaining := len(components)

	select {
	case <-sigCtx.Done():
		log.Info("shutting down", "reason", "signal")
	case r := <-done:
		remaining--
		collect(r)
		log.Info("shutting down", "reason", "component stopped", "component", r.name)
	}

	stopSignals()
	cancel()

	timeout := time.After(opts.ShutdownTimeout)

	for ; remaining > 0; remaining-- {
		select {
		case r := <-done:
			collect(r)
		case <-timeout:
			log.Error("shutdown timed out", "still_running", remaining)

			return errors.Join(append(errs, fmt.Errorf("shutdown timed out with %d components running", remaining))...)
		}
	}

	return errors.Join(errs...)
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

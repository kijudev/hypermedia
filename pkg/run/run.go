// Package run starts an app's long-running services in order and stops them
// in reverse, on SIGINT/SIGTERM or when one of them fails:
//
//	ctx, fail := context.WithCancelCause(context.Background())
//	defer fail(nil)
//
//	err := run.Run(ctx, run.Options{Logger: logger}, bus, queue,
//		web.NewServer(web.ServerOptions{Addr: addr, Handler: h, Fail: fail}))
//
// A service that fails while running calls fail(err); Run then shuts
// everything down and returns err.
package run

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"hypermedia/pkg/logging"
)

// Service is a long-running part of the app. Start returns once it is
// running; Shutdown stops it, giving up when ctx ends.
type Service interface {
	Start(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

type Options struct {
	// ShutdownTimeout is shared by every Shutdown; DefaultShutdownTimeout.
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

// Run starts services in order and blocks until SIGINT/SIGTERM or until ctx
// is cancelled (a service failed: its cause is returned). Then it stops them
// in reverse order, all within ShutdownTimeout. If a service fails to start,
// the ones already started are stopped. After the first signal, signals go
// back to their default, so a second Ctrl-C kills the process at once.
func Run(ctx context.Context, opts Options, services ...Service) error {
	opts = opts.withDefaults()
	log := opts.Logger

	sigCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	for i, s := range services {
		if err := s.Start(ctx); err != nil {
			return errors.Join(err, shutdown(ctx, opts, services[:i]))
		}
	}

	<-sigCtx.Done()
	stopSignals()

	err := context.Cause(ctx)
	if err != nil {
		log.ErrorContext(ctx, "shutting down", "reason", "service failed", logging.Err(err))
	} else {
		log.InfoContext(ctx, "shutting down", "reason", "signal")
	}

	return errors.Join(err, shutdown(ctx, opts, services))
}

// shutdown stops services in reverse order; together they get the timeout.
func shutdown(ctx context.Context, opts Options, services []Service) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), opts.ShutdownTimeout)
	defer cancel()

	var errs []error
	for i := len(services) - 1; i >= 0; i-- {
		errs = append(errs, services[i].Shutdown(ctx))
	}

	err := errors.Join(errs...)
	if err == nil {
		opts.Logger.InfoContext(ctx, "stopped")
	}

	return err
}

// Wait waits for wg until ctx ends; then it returns ctx.Err() without
// waiting further. Shutdown methods use it to drain within their deadline.
func Wait(ctx context.Context, wg *sync.WaitGroup) error {
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()

	select {
	case <-finished:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

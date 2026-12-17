// Command web runs the app's HTTP server with its background workers.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hypermedia/pkg/logging"
)

func main() {
	if err := start(); err != nil {
		slog.Error("exit", logging.Err(err))
		os.Exit(1)
	}
}

func start() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	logger := logging.New(logging.Options{
		Levels: cfg.Log.Levels,
		Format: cfg.Log.Format,
		Source: cfg.Log.Source,
	})
	slog.SetDefault(logger)

	// fail cancels ctx with a cause when a service fails while running.
	ctx, fail := context.WithCancelCause(context.Background())
	defer fail(nil)

	a, err := newApp(ctx, cfg, logger)
	if err != nil {
		return err
	}

	defer a.Close()

	logger.InfoContext(ctx, "starting", "mode", cfg.Mode)

	// Each service is started after what it uses and stopped before it:
	// requests publish events and enqueue jobs, jobs publish events.
	return run(ctx, logger, cfg.ShutdownTimeout,
		a.Bus,
		a.Jobs,
		newHTTPService(cfg.Server.Addr, a.Handler(), logger, fail),
	)
}

// service is a long-running part of the app. Start returns once it is
// running; Shutdown stops it, giving up when ctx ends.
type service interface {
	Start(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

// run starts services in order and blocks until SIGINT/SIGTERM or until ctx
// is cancelled with a cause (a service failed). Then it stops them in reverse
// order, all within timeout. If a service fails to start, the ones already
// started are stopped. After the first signal, signals go back to their
// default, so a second Ctrl-C kills the process at once.
func run(ctx context.Context, log *slog.Logger, timeout time.Duration, services ...service) error {
	sigCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	for i, s := range services {
		if err := s.Start(ctx); err != nil {
			return errors.Join(err, shutdown(ctx, log, timeout, services[:i]))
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

	return errors.Join(err, shutdown(ctx, log, timeout, services))
}

// shutdown stops services in reverse order; together they get timeout.
func shutdown(ctx context.Context, log *slog.Logger, timeout time.Duration, services []service) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	var errs []error
	for i := len(services) - 1; i >= 0; i-- {
		errs = append(errs, services[i].Shutdown(ctx))
	}

	err := errors.Join(errs...)
	if err == nil {
		log.InfoContext(ctx, "stopped")
	}

	return err
}

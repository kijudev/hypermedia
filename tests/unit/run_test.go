package unit

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"hypermedia/pkg/run"
)

const shortShutdown = 300 * time.Millisecond

func TestRunStopsInReverseOrder(t *testing.T) {
	var mu sync.Mutex
	var stopped []string

	waiter := func(name string) run.Component {
		return run.Component{Name: name, Run: func(ctx context.Context) error {
			<-ctx.Done()

			if _, ok := run.Deadline(ctx); !ok {
				return errors.New("no deadline during shutdown")
			}

			mu.Lock()
			defer mu.Unlock()

			stopped = append(stopped, name)

			return nil
		}}
	}

	failing := run.Component{Name: "failing", Run: func(ctx context.Context) error { return errors.New("boom") }}

	err := run.Run(t.Context(), run.Options{ShutdownTimeout: shortShutdown, Logger: quietLog()},
		waiter("a"), waiter("b"), failing, waiter("c"))

	if err == nil || !strings.Contains(err.Error(), "failing: boom") {
		t.Errorf("want the failure returned, got %v", err)
	}

	if got := strings.Join(stopped, ","); got != "c,b,a" {
		t.Errorf("stop order %s, want c,b,a", got)
	}
}

func TestRunTimesOutOnStuckComponent(t *testing.T) {
	trigger := run.Component{Name: "trigger", Run: func(ctx context.Context) error { return nil }}
	stuck := run.Component{Name: "stuck", Run: func(ctx context.Context) error { select {} }}

	err := run.Run(t.Context(), run.Options{ShutdownTimeout: shortShutdown, Logger: quietLog()}, stuck, trigger)
	if err == nil || !strings.Contains(err.Error(), "stuck") {
		t.Errorf("want a timeout naming stuck, got %v", err)
	}
}

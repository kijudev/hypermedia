package unit

import (
	"context"
	"errors"
	"sync"
	"testing"

	"hypermedia/pkg/events"
)

type registered struct{ N int }

func (registered) Kind() string { return "test.registered" }

type ctxKey struct{}

const eventCount = 20

func TestEventsDeliveredInOrder(t *testing.T) {
	bus := events.NewBus(events.Options{Buffer: 2, Logger: quietLog()})

	var mu sync.Mutex
	var got []int
	var value any

	events.Handle(bus, "collect", func(ctx context.Context, e registered) error {
		mu.Lock()
		defer mu.Unlock()

		got = append(got, e.N)
		value = ctx.Value(ctxKey{})

		return nil
	})
	events.Handle(bus, "fails", func(ctx context.Context, e registered) error {
		if e.N == 1 {
			panic("boom") // must not stop the bus
		}

		return errors.New("always")
	})

	if err := bus.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	reqCtx, endRequest := context.WithCancel(context.WithValue(t.Context(), ctxKey{}, "req-1"))
	for i := range eventCount {
		if err := bus.Publish(reqCtx, registered{N: i}); err != nil {
			t.Fatal(err)
		}
	}

	endRequest() // handlers outlive the request

	if err := bus.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}

	if len(got) != eventCount || got[0] != 0 || got[eventCount-1] != eventCount-1 || value != "req-1" {
		t.Fatalf("got %v, ctx value %v", got, value)
	}

	if err := bus.Publish(t.Context(), registered{}); !errors.Is(err, events.ErrClosed) {
		t.Errorf("publish after shutdown: %v", err)
	}
}

func TestEventsShutdownCancelsStuckHandler(t *testing.T) {
	bus := events.NewBus(events.Options{Logger: quietLog()})

	started := make(chan struct{})
	events.Handle(bus, "stuck", func(ctx context.Context, e registered) error {
		close(started)
		<-ctx.Done()

		return ctx.Err()
	})

	if err := bus.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := bus.Publish(t.Context(), registered{}); err != nil {
		t.Fatal(err)
	}

	<-started

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := bus.Shutdown(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("want the ctx error, got %v", err)
	}
}

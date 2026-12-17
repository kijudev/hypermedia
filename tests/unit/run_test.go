package unit

import (
	"context"
	"errors"
	"slices"
	"sync"
	"syscall"
	"testing"

	"hypermedia/pkg/run"
)

// fakeService records Start and Shutdown calls in a shared log.
type fakeService struct {
	name     string
	log      *callLog
	startErr error
}

type callLog struct {
	mu    sync.Mutex
	calls []string
}

func (l *callLog) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.calls = append(l.calls, s)
}

func (l *callLog) get() []string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return slices.Clone(l.calls)
}

func (f *fakeService) Start(context.Context) error {
	f.log.add("start " + f.name)

	return f.startErr
}

func (f *fakeService) Shutdown(context.Context) error {
	f.log.add("stop " + f.name)

	return nil
}

func TestRunStopsInReverseOnFailure(t *testing.T) {
	calls := &callLog{}
	boom := errors.New("boom")

	ctx, fail := context.WithCancelCause(t.Context())
	defer fail(nil)

	a := &fakeService{name: "a", log: calls}
	b := &fakeService{name: "b", log: calls}

	done := make(chan error, 1)
	go func() { done <- run.Run(ctx, run.Options{Logger: quietLog()}, a, b) }()

	eventually(t, "both started", nil, func() bool { return len(calls.get()) == 2 })
	fail(boom)

	if err := <-done; !errors.Is(err, boom) {
		t.Errorf("Run returned %v, want the failure cause", err)
	}

	want := []string{"start a", "start b", "stop b", "stop a"}
	if got := calls.get(); !slices.Equal(got, want) {
		t.Errorf("calls %v, want %v", got, want)
	}
}

func TestRunStopsStartedWhenStartFails(t *testing.T) {
	calls := &callLog{}
	boom := errors.New("port taken")

	err := run.Run(t.Context(), run.Options{Logger: quietLog()},
		&fakeService{name: "a", log: calls},
		&fakeService{name: "b", log: calls, startErr: boom},
		&fakeService{name: "c", log: calls},
	)
	if !errors.Is(err, boom) {
		t.Errorf("Run returned %v, want the start error", err)
	}

	want := []string{"start a", "start b", "stop a"}
	if got := calls.get(); !slices.Equal(got, want) {
		t.Errorf("calls %v, want %v", got, want)
	}
}

func TestRunStopsCleanlyOnSignal(t *testing.T) {
	calls := &callLog{}

	done := make(chan error, 1)
	go func() {
		done <- run.Run(t.Context(), run.Options{Logger: quietLog()}, &fakeService{name: "a", log: calls})
	}()

	// Run registers for signals before starting services, so once "a" has
	// started, SIGINT goes to Run instead of ending the test process.
	eventually(t, "started", nil, func() bool { return len(calls.get()) == 1 })

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}

	if err := <-done; err != nil {
		t.Errorf("Run returned %v, want nil after a signal", err)
	}

	if got := calls.get(); !slices.Equal(got, []string{"start a", "stop a"}) {
		t.Errorf("calls %v", got)
	}
}

func TestWaitGivesUpWhenCtxEnds(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := run.Wait(ctx, &wg); !errors.Is(err, context.Canceled) {
		t.Errorf("Wait returned %v, want context.Canceled", err)
	}

	wg.Done()

	if err := run.Wait(t.Context(), &wg); err != nil {
		t.Errorf("Wait after Done: %v", err)
	}
}

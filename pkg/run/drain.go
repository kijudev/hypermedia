package run

import (
	"context"
	"sync"
	"time"
)

// Drain is for a component that has stopped taking new work and waits for
// work in flight (tracked by wg) to finish. It waits until Deadline(ctx), or
// for fallback outside Run. If time runs out it calls cancel, which must make
// the work stop, waits for wg again and reports true.
func Drain(ctx context.Context, wg *sync.WaitGroup, fallback time.Duration, cancel func()) (timedOut bool) {
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()

	wait := fallback
	if t, ok := Deadline(ctx); ok {
		wait = time.Until(t)
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-finished:
		return false
	case <-timer.C:
		cancel()
		<-finished

		return true
	}
}

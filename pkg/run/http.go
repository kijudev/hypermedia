package run

import (
	"context"
	"errors"
	"net/http"
)

// HTTPServer runs srv as a Component. On shutdown it stops accepting
// connections and waits for requests in flight until Deadline(ctx);
// connections still open after that (long-lived SSE streams) are closed.
func HTTPServer(srv *http.Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		errc := make(chan error, 1)
		go func() {
			errc <- srv.ListenAndServe()
		}()

		select {
		case err := <-errc:
			return err
		case <-ctx.Done():
		}

		sctx, cancel := shutdownContext(ctx)
		defer cancel()

		if err := srv.Shutdown(sctx); err != nil {
			if !errors.Is(err, context.DeadlineExceeded) {
				return err
			}

			return srv.Close()
		}

		if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	}
}

// shutdownContext is a context for cleaning up after ctx was cancelled: it
// keeps ctx's values and ends at Deadline(ctx), or after httpShutdownTimeout
// outside Run.
func shutdownContext(ctx context.Context) (context.Context, context.CancelFunc) {
	base := context.WithoutCancel(ctx)

	if t, ok := Deadline(ctx); ok {
		return context.WithDeadline(base, t)
	}

	return context.WithTimeout(base, httpShutdownTimeout)
}

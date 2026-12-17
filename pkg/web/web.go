// Package web is the HTTP layer that knows nothing about the app:
// middleware (request IDs, access logs, panic recovery, security headers,
// body limits), the error-to-HTTP mapping, a Renderer for pages, Datastar
// patches, redirects and errors, and the HTTP Server. Middleware are plain
// func(http.Handler) http.Handler, so they fit chi's r.Use and net/http
// alike.
//
//	rn := web.NewRenderer(web.RendererOptions{ErrorPage: errorPage})
//
//	r.Use(
//		web.RequestID,
//		web.AccessLog(log),
//		web.Recover(log, rn.Error),
//		http.NewCrossOriginProtection().Handler,
//		web.SecureHeaders,
//		web.MaxBody(web.DefaultMaxBody),
//	)
package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/secure"
)

type requestIDKey struct{}

// RequestID gives every request a new ID (req_...): it is sent back in the
// X-Request-Id header, added to the context's log attributes as request_id
// and available through RequestIDFrom. IDs sent by clients are ignored.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := secure.GenerateID(requestIDPrefix)
		w.Header().Set(requestIDHeader, id)

		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		ctx = logging.WithAttrs(ctx, "request_id", id)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFrom returns the ID RequestID gave this request, or "".
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)

	return id
}

// AccessLog logs one line per finished request: method, path, status, bytes
// and duration. Server errors (5xx) are logged at ERROR, the rest at INFO.
func AccessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()

			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK // nothing written
			}

			level := slog.LevelInfo
			if status >= http.StatusInternalServerError {
				level = slog.LevelError
			}

			log.Log(r.Context(), level, "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", status,
				"bytes", ww.BytesWritten(),
				"took", time.Since(start),
			)
		})
	}
}

// Recover turns a panic in a handler into a logged error with its stack and
// a 500 response, so one bad request can't crash the server. The response is
// written by render with ErrPanic, or as plain text if render is nil.
// http.ErrAbortHandler is passed on: it is net/http's way to abort a response.
func Recover(log *slog.Logger, render func(w http.ResponseWriter, r *http.Request, err error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				p := recover()
				if p == nil {
					return
				}

				if p == http.ErrAbortHandler {
					panic(p)
				}

				log.ErrorContext(r.Context(), "handler panicked",
					logging.Err(fmt.Errorf("panic: %v", p)), "stack", string(debug.Stack()))

				if render == nil {
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

					return
				}

				render(w, r, ErrPanic)
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// SecureHeaders sets headers every response should have: no MIME sniffing,
// no referrer to other sites, and no framing by other pages (clickjacking).
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", "frame-ancestors 'none'")

		next.ServeHTTP(w, r)
	})
}

// MaxBody limits request bodies to n bytes; reading past that fails with
// *http.MaxBytesError and the connection is closed after the response.
func MaxBody(n int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, n)

			next.ServeHTTP(w, r)
		})
	}
}

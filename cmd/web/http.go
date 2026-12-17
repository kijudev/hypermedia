package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/auth"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/sqlite"
	"hypermedia/pkg/web"
)

//go:embed static
var staticFiles embed.FS

// routesDeps is what the handlers need.
type routesDeps struct {
	DB   *sqlite.DB
	Auth *auth.Service
	Log  *slog.Logger
}

// routes returns the app's HTTP handlers.
func routes(d routesDeps) http.Handler {
	errs := errorRenderer{log: d.Log}

	router := chi.NewRouter()
	router.Use(
		web.RequestID,        // first, so every log line below carries request_id
		web.AccessLog(d.Log), // sees the status Recover writes
		web.Recover(d.Log, errs.render),
		http.NewCrossOriginProtection().Handler, // CSRF: rejects cross-origin unsafe requests
		web.SecureHeaders,
		web.MaxBody(web.DefaultMaxBody),
	)

	// Static files need no session: skip its database lookups.
	router.Handle("/static/*", http.FileServerFS(staticFiles))

	// session puts the current user in the context, for pages and the
	// layout they share.
	session := loadSession(d.Auth, errs)

	router.NotFound(session(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errs.render(w, r, apperr.NotFound("Page not found."))
	})).ServeHTTP)

	router.Group(func(router chi.Router) {
		router.Use(session)

		authHandlers{auth: d.Auth, errs: errs}.mount(router)

		router.Get("/", func(w http.ResponseWriter, r *http.Request) {
			if err := index().Render(r.Context(), w); err != nil {
				d.Log.ErrorContext(r.Context(), "render index", logging.Err(err))
			}
		})

		router.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
			var version string
			if err := d.DB.Read.QueryRowContext(r.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
				errs.render(w, r, fmt.Errorf("hello: %w", err))

				return
			}

			sse := datastar.NewSSE(w, r)
			if err := sse.PatchElementTempl(hello(version)); err != nil {
				d.Log.ErrorContext(r.Context(), "patch hello", logging.Err(err))
			}
		})
	})

	return router
}

// httpService runs the HTTP server as a service. Start listens before it
// returns, so a taken port fails Start; a Serve error after that calls fail,
// which starts shutdown.
type httpService struct {
	srv  *http.Server
	log  *slog.Logger
	fail context.CancelCauseFunc
}

func newHTTPService(addr string, h http.Handler, logger *slog.Logger, fail context.CancelCauseFunc) *httpService {
	return &httpService{
		srv: &http.Server{
			Addr:              addr,
			Handler:           h,
			ReadHeaderTimeout: readHeaderTimeout,
			IdleTimeout:       idleTimeout,
			ErrorLog:          slog.NewLogLogger(logging.Module(logger, "http").Handler(), slog.LevelError),
		},
		log:  logger,
		fail: fail,
	}
}

func (h *httpService) Start(ctx context.Context) error {
	var lc net.ListenConfig

	ln, err := lc.Listen(ctx, "tcp", h.srv.Addr)
	if err != nil {
		return err
	}

	h.log.InfoContext(ctx, "listening", "addr", ln.Addr().String())

	go func() {
		if err := h.srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			h.fail(err)
		}
	}()

	return nil
}

// Shutdown stops accepting connections and waits for requests in flight;
// connections still open when ctx ends are closed.
func (h *httpService) Shutdown(ctx context.Context) error {
	err := h.srv.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(err, h.srv.Close())
	}

	return err
}

package main

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/auth"
	"hypermedia/pkg/auth/authweb"
	"hypermedia/pkg/sqlite"
	"hypermedia/pkg/ui"
	"hypermedia/pkg/ui/gallery"
	"hypermedia/pkg/views"
	"hypermedia/pkg/web"
)

// routesDeps is what the handlers need.
type routesDeps struct {
	DB     *sqlite.DB
	Auth   *auth.Service
	Log    *slog.Logger
	Dev    bool // mounts development-only routes, like the ui gallery
	Secret []byte
}

// routes returns the app's HTTP handlers.
func routes(d routesDeps) http.Handler {
	rn := web.NewRenderer(web.RendererOptions{ErrorPage: errorPage, Toast: ui.Toast, Secret: d.Secret, Logger: d.Log})
	sessions := authweb.New(authweb.Options{Auth: d.Auth, Renderer: rn})

	router := chi.NewRouter()
	router.Use(
		web.RequestID,        // first, so every log line below carries request_id
		web.AccessLog(d.Log), // sees the status Recover writes
		web.Recover(d.Log, rn.Error),
		http.NewCrossOriginProtection().Handler, // CSRF: rejects cross-origin unsafe requests
		web.SecureHeaders,
		web.MaxBody(web.DefaultMaxBody),
	)

	// Static files need no session: skip its database lookups.
	router.Handle(ui.StaticPrefix+"*", ui.Static())
	router.Handle(views.StaticPrefix+"*", views.Static())

	// The 404 page shares the layout, which shows the current user.
	router.NotFound(sessions.Load(rn.LoadFlash(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rn.Error(w, r, apperr.NotFound("Page not found."))
	}))).ServeHTTP)

	router.Group(func(router chi.Router) {
		router.Use(sessions.Load, rn.LoadFlash)

		authHandlers{auth: d.Auth, rn: rn, sessions: sessions}.mount(router)

		router.Get("/", page(rn, views.Index))

		if d.Dev {
			router.Mount(galleryPrefix, gallery.New(gallery.Options{Prefix: galleryPrefix, Renderer: rn, Page: shell}))
		}

		router.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
			var version string
			if err := d.DB.Read.QueryRowContext(r.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
				rn.Error(w, r, fmt.Errorf("hello: %w", err))

				return
			}

			rn.Patch(w, r, views.Hello(version))
		})
	})

	return router
}

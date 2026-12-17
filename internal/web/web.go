// Package web holds the app's HTTP handlers and templ views.
package web

import (
	"log/slog"
	"net/http"

	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/sqlite"
)

// Deps is what the handlers need.
type Deps struct {
	DB  *sqlite.DB
	Log *slog.Logger
}

// Handler returns the app's routes.
func Handler(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := Index().Render(r.Context(), w); err != nil {
			d.Log.ErrorContext(r.Context(), "render index", logging.Err(err))
		}
	})

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		var version string
		if err := d.DB.Read.QueryRowContext(r.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			d.Log.ErrorContext(r.Context(), "hello", logging.Err(err))

			return
		}

		sse := datastar.NewSSE(w, r)
		if err := sse.PatchElementTempl(Hello(version)); err != nil {
			d.Log.ErrorContext(r.Context(), "patch hello", logging.Err(err))
		}
	})

	return mux
}

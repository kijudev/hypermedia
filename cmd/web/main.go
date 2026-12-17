package main

import (
	"context"
	"log"
	"net/http"

	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/internal/config"
	"hypermedia/pkg/migrate"
	"hypermedia/pkg/sqlite"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	// Each module's migrations are added here as it lands, in dependency order.
	applied, err := migrate.Up(ctx, db.Write)
	for _, m := range applied {
		log.Printf("migrated %s %s (%s)", m.Module, m.Path, m.Duration)
	}

	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		Index().Render(r.Context(), w)
	})

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		var version string
		if err := db.Read.QueryRowContext(r.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sse := datastar.NewSSE(w, r)
		sse.PatchElementTempl(Hello(version))
	})

	log.Printf("listening on %s (%s)", cfg.ServerAddr, cfg.AppMode)
	log.Fatal(http.ListenAndServe(cfg.ServerAddr, mux))
}

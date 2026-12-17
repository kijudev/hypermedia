package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/starfederation/datastar-go/datastar"
	_ "modernc.org/sqlite"

	"hypermedia/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", "file:"+cfg.DBPath+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		Index().Render(r.Context(), w)
	})

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		var version string
		if err := db.QueryRowContext(r.Context(), "SELECT sqlite_version()").Scan(&version); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sse := datastar.NewSSE(w, r)
		sse.PatchElementTempl(Hello(version))
	})

	log.Printf("listening on %s (%s)", cfg.ServerAddr, cfg.AppMode)
	log.Fatal(http.ListenAndServe(cfg.ServerAddr, mux))
}

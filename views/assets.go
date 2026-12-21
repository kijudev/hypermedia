package views

import (
	"embed"
	"io/fs"
	"net/http"
	"sync"

	"hypermedia/pkg/web"
)

//go:embed static
var static embed.FS

// assets hashes the app's embedded files on first use.
var assets = sync.OnceValue(func() *web.Assets {
	files, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}

	return web.NewAssets(files, StaticPrefix)
})

// Asset is the hashed URL of an app file, e.g. "style.css".
func Asset(name string) string {
	return assets().URL(name)
}

// Static serves the app's files under StaticPrefix.
func Static() http.Handler {
	return assets()
}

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

var assets = sync.OnceValue(func() *web.Assets {
	files, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}

	return web.NewAssets(files, StaticPrefix)
})

func Asset(name string) string {
	return assets().URL(name)
}

func Static() http.Handler {
	return assets()
}

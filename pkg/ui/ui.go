package ui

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

// stylesheets are the kit's CSS files in load order: tokens.css first, as
// it declares the cascade layers; base styles; then one file per component.
var stylesheets = []string{
	"css/tokens.css",
	"css/reset.css",
	"css/base.css",
	"css/layout.css",
	"css/button.css",
	"css/form.css",
	"css/dialog.css",
	"css/popover.css",
	"css/combobox.css",
	"css/toast.css",
}

func Asset(name string) string {
	return assets().URL(name)
}

func Static() http.Handler {
	return assets()
}

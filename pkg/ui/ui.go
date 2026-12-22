// Package ui is the component kit: templ components, their stylesheet and
// the Datastar client, embedded. It knows nothing about the app.
//
//	<head>@ui.Head() ...app stylesheet...</head>
//	router.Handle(ui.StaticPrefix+"*", ui.Static())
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

// assets hashes the embedded files on first use; they never change while
// the binary runs.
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

// Asset is the hashed URL of an embedded file: "css/button.css" or
// "datastar.js".
func Asset(name string) string {
	return assets().URL(name)
}

// Static serves the embedded files under StaticPrefix.
func Static() http.Handler {
	return assets()
}

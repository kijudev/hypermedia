// Package ui is the component kit: templ components, their stylesheet and
// the Datastar client, embedded. It knows nothing about the app.
//
//	<link rel="stylesheet" href={ ui.Asset("ui.css") }/>
//	<script type="module" src={ ui.Asset("datastar.js") }></script>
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

// Asset is the hashed URL of an embedded file: "ui.css" or "datastar.js".
func Asset(name string) string {
	return assets().URL(name)
}

// Static serves the embedded files under StaticPrefix.
func Static() http.Handler {
	return assets()
}

package web

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

// Assets serves static files (usually embedded) under a URL prefix with
// content-hashed URLs: URL adds ?v=<hash>, and a request carrying the
// current hash is cached for good, so a deploy busts caches by itself.
type Assets struct {
	prefix string
	hashes map[string]string // file name -> hash
	files  http.Handler
}

// NewAssets hashes every file in fsys once, to be served under prefix
// ("/static/ui/"). It panics if fsys can't be read, which embedded files
// never fail.
func NewAssets(fsys fs.FS, prefix string) *Assets {
	hashes := map[string]string{}

	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}

		sum := sha256.Sum256(data)
		hashes[name] = hex.EncodeToString(sum[:])[:assetHashLen]

		return nil
	})
	if err != nil {
		panic(fmt.Sprintf("web: hash assets under %s: %v", prefix, err))
	}

	return &Assets{
		prefix: prefix,
		hashes: hashes,
		files:  http.StripPrefix(prefix, http.FileServerFS(fsys)),
	}
}

// URL is the hashed URL of the file name ("app.css" -> "/static/app/app.css?v=...").
// An unknown name gets no hash, so its link shows up as a 404.
func (a *Assets) URL(name string) string {
	hash, ok := a.hashes[name]
	if !ok {
		return a.prefix + name
	}

	return a.prefix + name + "?" + assetVersionParam + "=" + hash
}

// ServeHTTP serves a known file: cached for good with its current hash,
// revalidated otherwise. Anything else, directories included, is a 404.
func (a *Assets) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, a.prefix)

	hash, ok := a.hashes[name]
	if !ok {
		http.NotFound(w, r)

		return
	}

	if r.URL.Query().Get(assetVersionParam) == hash {
		w.Header().Set("Cache-Control", assetCacheImmutable)
	} else {
		w.Header().Set("Cache-Control", assetCacheRevalidate)
	}

	a.files.ServeHTTP(w, r)
}

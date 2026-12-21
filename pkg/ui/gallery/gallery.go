// Package gallery is the ui kit's showcase: every component in its states,
// plus a live demo form for busy states and server validation, with and
// without JS. Mount it in development only:
//
//	router.Mount("/dev/ui", gallery.New(gallery.Options{Prefix: "/dev/ui", ...}))
package gallery

import (
	"net/http"
	"time"

	"github.com/a-h/templ"

	"hypermedia/pkg/ui"
	"hypermedia/pkg/validate"
	"hypermedia/pkg/web"
)

type Options struct {
	// Prefix is where the gallery is mounted, e.g. "/dev/ui"; required.
	Prefix string

	// Renderer writes the responses; required.
	Renderer *web.Renderer

	// Page wraps body in the app's page shell, so the gallery shows the
	// app's styles and token overrides; required.
	Page func(r *http.Request, title string, body templ.Component) templ.Component
}

type gallery struct {
	opts Options
}

// New returns the gallery's handler, serving Prefix and below. It panics
// without the required options.
func New(opts Options) http.Handler {
	if opts.Prefix == "" || opts.Renderer == nil || opts.Page == nil {
		panic("gallery: Options.Prefix, Renderer and Page are required")
	}

	g := gallery{opts: opts}

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+opts.Prefix, g.index)
	mux.HandleFunc("GET "+opts.Prefix+"/{$}", g.index)
	mux.HandleFunc("POST "+opts.Prefix+formPath, g.submit)

	return mux
}

func (g gallery) index(w http.ResponseWriter, r *http.Request) {
	g.opts.Renderer.Page(w, r, g.page(r, web.FormState{}))
}

func (g gallery) page(r *http.Request, demo web.FormState) templ.Component {
	return g.opts.Page(r, "UI gallery", galleryPage(g.opts.Prefix+formPath, demo))
}

// submit validates the demo form after demoDelay: errors go back to the
// form, success reloads the gallery.
func (g gallery) submit(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(demoDelay):
	case <-r.Context().Done():
		return
	}

	v := validate.New()
	v.String("name", r.FormValue("name")).Required().MinLen(demoMinName)
	v.String("email", r.FormValue("email")).Required().Email()
	v.String("role", r.FormValue("role")).Required().OneOf(values(roles)...)
	v.String("plan", r.FormValue("plan")).Required().OneOf(values(plans)...)
	v.Check(r.FormValue("agree") == "true", "agree", validate.CodeRequired)

	if err := v.Err("Please fix the highlighted fields."); err != nil {
		g.opts.Renderer.FormError(w, r, err, func(f web.FormState) templ.Component {
			return g.page(r, f)
		})

		return
	}

	g.opts.Renderer.Redirect(w, r, g.opts.Prefix)
}

var (
	roles = []ui.Option{{Value: "admin", Label: "Admin"}, {Value: "editor", Label: "Editor"}, {Value: "viewer", Label: "Viewer"}}
	plans = []ui.Option{{Value: "free", Label: "Free"}, {Value: "pro", Label: "Pro"}}
)

func values(opts []ui.Option) []string {
	vs := make([]string, 0, len(opts))
	for _, o := range opts {
		vs = append(vs, o.Value)
	}

	return vs
}

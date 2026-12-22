package main

import (
	"net/http"

	"github.com/a-h/templ"

	"hypermedia/pkg/auth/authweb"
	"hypermedia/pkg/views"
	"hypermedia/pkg/web"
)

// layoutData is what the page shell shows for r: the current user, if any,
// and the toasts a redirect left.
func layoutData(r *http.Request) views.LayoutData {
	l := views.LayoutData{Toasts: web.Flashes(r.Context())}
	if u, ok := authweb.CurrentUser(r.Context()); ok {
		l.User = &u
	}

	return l
}

// errorPage is web.RendererOptions.ErrorPage.
func errorPage(r *http.Request, status int, message, requestID string) templ.Component {
	return views.ErrorPage(layoutData(r), status, message, requestID)
}

// page is a handler that renders a page needing only the layout data.
func page(rn *web.Renderer, view func(views.LayoutData) templ.Component) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rn.Page(w, r, view(layoutData(r)))
	}
}

// formView is a page holding a form; web.FormState refills it after a
// failed post without JS.
type formView func(views.LayoutData, web.FormState) templ.Component

// formPage is a handler that renders a form page, fresh.
func formPage(rn *web.Renderer, view formView) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rn.Page(w, r, view(layoutData(r), web.FormState{}))
	}
}

// formError answers a failed post of view's form (web.Renderer.FormError).
func formError(rn *web.Renderer, w http.ResponseWriter, r *http.Request, err error, view formView) {
	rn.FormError(w, r, err, func(f web.FormState) templ.Component {
		return view(layoutData(r), f)
	})
}

// shell is gallery.Options.Page: a body inside the app's page shell.
func shell(r *http.Request, title string, body templ.Component) templ.Component {
	return views.Shell(layoutData(r), title, body)
}

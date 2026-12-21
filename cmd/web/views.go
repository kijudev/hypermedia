package main

import (
	"net/http"

	"github.com/a-h/templ"

	"hypermedia/pkg/auth/authweb"
	"hypermedia/pkg/web"
	"hypermedia/views"
)

// layoutData is what the page shell shows for r: the current user, if any.
func layoutData(r *http.Request) views.LayoutData {
	var l views.LayoutData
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

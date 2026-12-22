package main

import (
	"net/http"

	"github.com/a-h/templ"

	"hypermedia/pkg/auth"
	"hypermedia/pkg/views"
	"hypermedia/pkg/web"
)

func layoutData(r *http.Request) views.LayoutData {
	l := views.LayoutData{Toasts: web.Flashes(r.Context())}
	if u, ok := auth.CurrentUser(r.Context()); ok {
		l.User = &u
	}

	return l
}

func errorPage(r *http.Request, status int, message, requestID string) templ.Component {
	return views.ErrorPage(layoutData(r), status, message, requestID)
}

func page(rn *web.Renderer, view func(views.LayoutData) templ.Component) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rn.Page(w, r, view(layoutData(r)))
	}
}

type formView func(views.LayoutData, web.FormState) templ.Component

func formPage(rn *web.Renderer, view formView) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rn.Page(w, r, view(layoutData(r), web.FormState{}))
	}
}

func formError(rn *web.Renderer, w http.ResponseWriter, r *http.Request, err error, view formView) {
	rn.FormError(w, r, err, func(f web.FormState) templ.Component {
		return view(layoutData(r), f)
	})
}

func shell(r *http.Request, title string, body templ.Component) templ.Component {
	return views.Shell(layoutData(r), title, body)
}

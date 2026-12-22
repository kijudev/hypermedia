package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"hypermedia/pkg/auth"
	"hypermedia/pkg/views"
	"hypermedia/pkg/web"
)

type authHandlers struct {
	auth     *auth.Service
	rn       *web.Renderer
	sessions *auth.Web
}

func (h authHandlers) mount(router chi.Router) {
	router.With(h.sessions.RequireGuest).Get("/login", formPage(h.rn, views.LoginPage))
	router.Post("/login", h.login)
	router.With(h.sessions.RequireGuest).Get("/register", formPage(h.rn, views.RegisterPage))
	router.Post("/register", h.register)
	router.Post("/logout", h.logout)
}

func (h authHandlers) login(w http.ResponseWriter, r *http.Request) {
	in, err := h.auth.Login(r.Context(), r.FormValue(auth.FieldEmail), r.FormValue(auth.FieldPassword), auth.MetaFrom(r))
	if err != nil {
		formError(h.rn, w, r, err, views.LoginPage)

		return
	}

	auth.SetCookie(w, in)
	h.rn.Redirect(w, r, "/", web.Toast{Kind: web.Success, Text: "Welcome back."})
}

func (h authHandlers) register(w http.ResponseWriter, r *http.Request) {
	in, err := h.auth.Register(r.Context(), r.FormValue(auth.FieldEmail), r.FormValue(auth.FieldPassword), auth.MetaFrom(r))
	if err != nil {
		formError(h.rn, w, r, err, views.RegisterPage)

		return
	}

	auth.SetCookie(w, in)
	h.rn.Redirect(w, r, "/", web.Toast{Kind: web.Success, Text: "Your account is ready."})
}

func (h authHandlers) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.auth.Logout(r.Context(), auth.Token(r)); err != nil {
		h.rn.Error(w, r, err)

		return
	}

	auth.ClearCookie(w)
	h.rn.Redirect(w, r, "/", web.Toast{Kind: web.Info, Text: "You are logged out."})
}

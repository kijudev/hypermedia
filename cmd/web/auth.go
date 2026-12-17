package main

import (
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"hypermedia/pkg/auth"
	"hypermedia/pkg/logging"
)

// authHandlers are the login, register and logout routes.
type authHandlers struct {
	auth   *auth.Service
	errs   errorRenderer
	maxAge time.Duration // session cookie lifetime
}

func (h authHandlers) mount(router chi.Router) {
	router.Get("/login", h.loginPage)
	router.Post("/login", h.login)
	router.Get("/register", h.registerPage)
	router.Post("/register", h.register)
	router.Post("/logout", h.logout)
}

func (h authHandlers) loginPage(w http.ResponseWriter, r *http.Request) {
	h.guestPage(w, r, loginPage())
}

func (h authHandlers) registerPage(w http.ResponseWriter, r *http.Request) {
	h.guestPage(w, r, registerPage())
}

// guestPage renders c, or sends logged-in users home.
func (h authHandlers) guestPage(w http.ResponseWriter, r *http.Request, c templ.Component) {
	if _, _, ok := currentUser(r.Context()); ok {
		redirect(w, r, "/")

		return
	}

	if err := c.Render(r.Context(), w); err != nil {
		h.errs.log.DebugContext(r.Context(), "render page", logging.Err(err))
	}
}

func (h authHandlers) login(w http.ResponseWriter, r *http.Request) {
	_, token, err := h.auth.Login(r.Context(), r.FormValue("email"), r.FormValue("password"), requestMeta(r))
	if err != nil {
		h.errs.render(w, r, err)

		return
	}

	setSessionCookie(w, token, h.maxAge)
	redirect(w, r, "/")
}

func (h authHandlers) register(w http.ResponseWriter, r *http.Request) {
	_, token, err := h.auth.Register(r.Context(), r.FormValue("email"), r.FormValue("password"), requestMeta(r))
	if err != nil {
		h.errs.render(w, r, err)

		return
	}

	setSessionCookie(w, token, h.maxAge)
	redirect(w, r, "/")
}

func (h authHandlers) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.auth.Logout(r.Context(), sessionToken(r)); err != nil {
		h.errs.render(w, r, err)

		return
	}

	clearSessionCookie(w)
	redirect(w, r, "/")
}

package main

import (
	"context"
	"net"
	"net/http"

	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/auth"
	"hypermedia/pkg/web"
)

// sessionCookie holds the session token. The __Host- prefix makes browsers
// require Secure and Path=/ and refuse a Domain, so subdomains can't set it.
// Browsers treat http://localhost as secure, so it works in dev too.
const sessionCookie = "__Host-session"

// setSessionCookie stores a new session's token in a cookie that expires
// with the session. MaxAge is relative, so the client's clock doesn't matter.
func setSessionCookie(w http.ResponseWriter, in auth.SignedIn) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    in.Token,
		Path:     "/",
		MaxAge:   int(in.Session.ExpiresAt.Sub(in.Session.CreatedAt).Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// sessionToken is the request's session token, or "".
func sessionToken(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}

	return c.Value
}

type currentKey struct{}

type current struct {
	user    auth.User
	session auth.Session
}

// currentUser returns the logged-in user and session put there by
// loadSession; ok is false for anonymous requests.
func currentUser(ctx context.Context) (auth.User, auth.Session, bool) {
	c, ok := ctx.Value(currentKey{}).(current)

	return c.user, c.session, ok
}

// loadSession authenticates the session cookie and puts the user into the
// request context. A cookie that no longer works is cleared and the request
// goes on anonymous.
func loadSession(svc *auth.Service, errs errorRenderer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := sessionToken(r)
			if token == "" {
				next.ServeHTTP(w, r)

				return
			}

			u, sess, err := svc.Authenticate(r.Context(), token)
			if apperr.Is(err, apperr.KindUnauthorized) {
				clearSessionCookie(w)
				next.ServeHTTP(w, r)

				return
			}

			if err != nil {
				errs.render(w, r, err)

				return
			}

			ctx := context.WithValue(r.Context(), currentKey{}, current{user: u, session: sess})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// requestMeta describes the client for the sessions list. The IP is the
// direct peer (RemoteAddr); behind a proxy that is the proxy.
func requestMeta(r *http.Request) auth.Meta {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	return auth.Meta{UserAgent: r.UserAgent(), IP: ip}
}

// redirect sends the client to url: a script patch for Datastar, a 303 for
// plain requests.
func redirect(w http.ResponseWriter, r *http.Request, url string) {
	if web.IsDatastar(r) {
		_ = datastar.NewSSE(w, r).Redirect(url)

		return
	}

	http.Redirect(w, r, url, http.StatusSeeOther)
}

// Package authweb connects auth to HTTP: the session cookie, middleware that
// puts the current user in the request context, and guards for pages.
//
//	sessions := authweb.New(authweb.Options{Auth: svc, Renderer: rn})
//
//	router.Use(sessions.Load)                      // current user, if any
//	router.With(sessions.RequireUser).Get(...)     // else redirect to /login
//	router.With(sessions.RequireGuest).Get(...)    // else redirect home
//
//	in, err := svc.Login(ctx, email, password, authweb.MetaFrom(r))
//	authweb.SetCookie(w, in)
//
//	u, ok := authweb.CurrentUser(ctx) // in handlers and templates
//
// It is a package of its own so auth stays free of net/http and web stays
// free of auth.
package authweb

import (
	"context"
	"net"
	"net/http"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/auth"
	"hypermedia/pkg/web"
)

type Options struct {
	Auth     *auth.Service // required
	Renderer *web.Renderer // required: errors and redirects

	// Zero values get the defaults noted.
	LoginPath string // where RequireUser sends anonymous users; DefaultLoginPath
	HomePath  string // where RequireGuest sends logged-in users; DefaultHomePath
}

func (o Options) withDefaults() Options {
	if o.LoginPath == "" {
		o.LoginPath = DefaultLoginPath
	}

	if o.HomePath == "" {
		o.HomePath = DefaultHomePath
	}

	return o
}

// Sessions is the session middleware.
type Sessions struct {
	opts Options
	rn   *web.Renderer
}

// New builds Sessions; it panics without Options.Auth or Renderer.
func New(opts Options) *Sessions {
	if opts.Auth == nil || opts.Renderer == nil {
		panic("authweb: Options.Auth and Renderer are required")
	}

	opts = opts.withDefaults()

	return &Sessions{opts: opts, rn: opts.Renderer}
}

// Load authenticates the session cookie and puts the user and session into
// the request context. A cookie that no longer works is cleared and the
// request goes on anonymous; other errors (the database) are rendered.
func (s *Sessions) Load(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := Token(r)
		if token == "" {
			next.ServeHTTP(w, r)

			return
		}

		u, sess, err := s.opts.Auth.Authenticate(r.Context(), token)
		if apperr.Is(err, apperr.KindUnauthorized) {
			ClearCookie(w)
			next.ServeHTTP(w, r)

			return
		}

		if err != nil {
			s.rn.Error(w, r, err)

			return
		}

		ctx := context.WithValue(r.Context(), currentKey{}, current{user: u, session: sess})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireUser sends anonymous requests to LoginPath. It needs Load before it.
func (s *Sessions) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := CurrentUser(r.Context()); !ok {
			s.rn.Redirect(w, r, s.opts.LoginPath)

			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireGuest sends logged-in users to HomePath, e.g. away from the login
// page. It needs Load before it.
func (s *Sessions) RequireGuest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := CurrentUser(r.Context()); ok {
			s.rn.Redirect(w, r, s.opts.HomePath)

			return
		}

		next.ServeHTTP(w, r)
	})
}

type currentKey struct{}

type current struct {
	user    auth.User
	session auth.Session
}

// CurrentUser returns the logged-in user put in ctx by Load; ok is false
// for anonymous requests.
func CurrentUser(ctx context.Context) (auth.User, bool) {
	c, ok := ctx.Value(currentKey{}).(current)

	return c.user, ok
}

// CurrentSession returns the session put in ctx by Load, e.g. to mark the
// current one in a sessions list or to change the password.
func CurrentSession(ctx context.Context) (auth.Session, bool) {
	c, ok := ctx.Value(currentKey{}).(current)

	return c.session, ok
}

// SetCookie stores a new session's token in a cookie that expires with the
// session. MaxAge is relative, so the client's clock doesn't matter.
func SetCookie(w http.ResponseWriter, in auth.SignedIn) {
	c := cookie()
	c.Value = in.Token
	c.MaxAge = int(in.Session.ExpiresAt.Sub(in.Session.CreatedAt).Seconds())

	http.SetCookie(w, c)
}

// ClearCookie tells the browser to delete the session cookie.
func ClearCookie(w http.ResponseWriter) {
	c := cookie()
	c.MaxAge = -1

	http.SetCookie(w, c)
}

// cookie is the session cookie without value and lifetime. The __Host-
// prefix makes browsers require Secure and Path=/ and refuse a Domain, so
// subdomains can't set it. Browsers treat http://localhost as secure, so it
// works in dev too.
func cookie() *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

// Token is the request's session token, or "".
func Token(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}

	return c.Value
}

// MetaFrom describes the client for the sessions list. The IP is the direct
// peer (RemoteAddr); behind a proxy that is the proxy.
func MetaFrom(r *http.Request) auth.Meta {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	return auth.Meta{UserAgent: r.UserAgent(), IP: ip}
}

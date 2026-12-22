package auth

import (
	"context"
	"net"
	"net/http"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/web"
)

type WebOptions struct {
	Service   *Service
	Renderer  *web.Renderer
	LoginPath string
	HomePath  string
}

func (o WebOptions) withDefaults() WebOptions {
	if o.LoginPath == "" {
		o.LoginPath = DefaultLoginPath
	}

	if o.HomePath == "" {
		o.HomePath = DefaultHomePath
	}

	return o
}

type Web struct {
	opts WebOptions
	rn   *web.Renderer
}

// NewWeb builds a Web; it panics without WebOptions.Service or Renderer.
func NewWeb(opts WebOptions) *Web {
	if opts.Service == nil || opts.Renderer == nil {
		panic("auth: WebOptions.Service and Renderer are required")
	}

	opts = opts.withDefaults()

	return &Web{opts: opts, rn: opts.Renderer}
}

// Load authenticates the session cookie and puts the user and session into
// the request context. A cookie that no longer works is cleared and the
// request goes on anonymous; other errors (the database) are rendered.
func (s *Web) Load(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := Token(r)
		if token == "" {
			next.ServeHTTP(w, r)

			return
		}

		u, sess, err := s.opts.Service.Authenticate(r.Context(), token)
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
func (s *Web) RequireUser(next http.Handler) http.Handler {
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
func (s *Web) RequireGuest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := CurrentUser(r.Context()); ok {
			s.rn.Redirect(w, r, s.opts.HomePath)

			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequirePermission sends anonymous requests to LoginPath and answers
// users without p with a 403. It needs Load before it. Service methods
// check permissions again; this is for pages and redirects.
func (s *Web) RequirePermission(p Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := CurrentUser(r.Context())
			if !ok {
				s.rn.Redirect(w, r, s.opts.LoginPath)

				return
			}

			if !u.Can(p) {
				s.rn.Error(w, r, errForbidden)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// UserCreateFrom reads a posted user form. A posted role is safe: Register
// ignores it, CreateUser checks who is acting.
func UserCreateFrom(r *http.Request) UserCreate {
	return UserCreate{
		Email:    r.FormValue(FieldEmail),
		Name:     r.FormValue(FieldName),
		Password: r.FormValue(FieldPassword),
		Role:     Role(r.FormValue(FieldRole)),
	}
}

func UserUpdateFrom(r *http.Request) UserUpdate {
	return UserUpdate{Email: r.FormValue(FieldEmail), Name: r.FormValue(FieldName)}
}

type currentKey struct{}

type current struct {
	user    User
	session Session
}

func CurrentUser(ctx context.Context) (User, bool) {
	c, ok := ctx.Value(currentKey{}).(current)

	return c.user, ok
}

func CurrentSession(ctx context.Context) (Session, bool) {
	c, ok := ctx.Value(currentKey{}).(current)

	return c.session, ok
}

// SetCookie stores a new session's token in a cookie that expires with the
// session. MaxAge is relative, so the client's clock doesn't matter.
func SetCookie(w http.ResponseWriter, in SignedIn) {
	c := cookie()
	c.Value = in.Token
	c.MaxAge = int(in.Session.ExpiresAt.Sub(in.Session.CreatedAt).Seconds())

	http.SetCookie(w, c)
}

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

func Token(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}

	return c.Value
}

// MetaFrom describes the client for the sessions list. The IP is the direct
// peer (RemoteAddr); behind a proxy that is the proxy.
func MetaFrom(r *http.Request) Meta {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	return Meta{UserAgent: r.UserAgent(), IP: ip}
}

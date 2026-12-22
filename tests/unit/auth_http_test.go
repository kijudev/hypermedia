package unit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"hypermedia/pkg/auth"
)

func TestAuthWebSessions(t *testing.T) {
	ctx := t.Context()
	svc, _ := newAuth(t, newClock(), cheap)
	sessions := auth.NewWeb(auth.WebOptions{Service: svc, Renderer: newRenderer()})

	in, err := svc.Register(ctx, signUp(testEmail, testPassword), testMeta)
	if err != nil {
		t.Fatal(err)
	}

	// SetCookie: the cookie lives as long as the session.
	rec := httptest.NewRecorder()
	auth.SetCookie(rec, in)

	cookie := rec.Result().Cookies()[0]
	if cookie.Name != auth.CookieName || cookie.Value != in.Token || cookie.MaxAge != int(testMaxAge.Seconds()) {
		t.Errorf("cookie %+v", cookie)
	}

	var seen string
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, _ := auth.CurrentUser(r.Context())
		seen = u.Email
	})

	serve := func(h http.Handler, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
		}

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)

		return rec
	}

	// Load: a valid cookie gives the user.
	serve(sessions.Load(page), in.Token)
	if seen != testEmail {
		t.Errorf("current user %q, want %q", seen, testEmail)
	}

	// A dead cookie is cleared and the request goes on anonymous.
	seen = "unset"
	rec = serve(sessions.Load(page), "bogus")

	if seen != "" || len(rec.Result().Cookies()) != 1 || rec.Result().Cookies()[0].MaxAge >= 0 {
		t.Errorf("bogus cookie: user %q, cookies %v", seen, rec.Result().Cookies())
	}

	if rec := serve(sessions.Load(sessions.RequireUser(page)), ""); rec.Header().Get("Location") != auth.DefaultLoginPath {
		t.Errorf("RequireUser, anonymous: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	if rec := serve(sessions.Load(sessions.RequireGuest(page)), in.Token); rec.Header().Get("Location") != auth.DefaultHomePath {
		t.Errorf("RequireGuest, logged in: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	seen = ""
	if serve(sessions.Load(sessions.RequireUser(page)), in.Token); seen != testEmail {
		t.Error("RequireUser should let a logged-in user through")
	}

	manage := sessions.RequirePermission(auth.PermManageUsers)
	if rec := serve(sessions.Load(manage(page)), ""); rec.Header().Get("Location") != auth.DefaultLoginPath {
		t.Errorf("RequirePermission, anonymous: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	if rec := serve(sessions.Load(manage(page)), in.Token); rec.Code != http.StatusForbidden {
		t.Errorf("RequirePermission, a plain user: %d", rec.Code)
	}

	if _, _, err := svc.CreateAdmin(ctx, testEmail, ""); err != nil {
		t.Fatal(err)
	}

	seen = ""
	if serve(sessions.Load(manage(page)), in.Token); seen != testEmail {
		t.Error("RequirePermission should let an admin through")
	}
}

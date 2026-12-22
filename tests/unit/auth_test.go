package unit

import (
	"context"
	"sync"
	"testing"
	"time"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/auth"
	"hypermedia/pkg/clock"
	"hypermedia/pkg/msg"
	"hypermedia/pkg/secure"
)

const (
	testEmail    = "ada@example.com"
	testPassword = "correct horse battery"
	testIdle     = time.Hour
	testMaxAge   = 10 * time.Hour
	testSessions = 3
)

var testMeta = auth.Meta{UserAgent: "test", IP: "127.0.0.1"}

func signUp(email, password string) auth.UserCreate {
	return auth.UserCreate{Email: email, Name: "Ada", Password: password}
}

type recorder struct {
	mu     sync.Mutex
	events []msg.Message
}

func (r *recorder) Publish(_ context.Context, e msg.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events = append(r.events, e)

	return nil
}

func newAuth(t *testing.T, c *clock.Fake, pw secure.PasswordOptions) (*auth.Service, *recorder) {
	t.Helper()

	db := newDB(t)
	rec := &recorder{}

	return auth.New(auth.Options{
		DB:          db,
		Passwords:   secure.NewPasswords(pw),
		Publisher:   rec,
		Clock:       c,
		Logger:      quietLog(),
		IdleTimeout: testIdle,
		MaxAge:      testMaxAge,
		MaxSessions: testSessions,
	}), rec
}

func fieldCode(err error, field string) string {
	if e, ok := apperr.As(err); ok {
		for _, f := range e.Fields {
			if f.Field == field {
				return f.Code
			}
		}
	}

	return ""
}

func TestAuthRegisterLoginAuthenticate(t *testing.T) {
	ctx := t.Context()
	svc, rec := newAuth(t, newClock(), cheap)

	in, err := svc.Register(ctx, signUp("  Ada@Example.com ", testPassword), testMeta)
	if err != nil {
		t.Fatal(err)
	}

	u, token := in.User, in.Token
	if u.Email != testEmail || !secure.CheckID("usr", u.ID) {
		t.Errorf("user %+v", u)
	}

	if in.Session.UserID != u.ID || !in.Session.ExpiresAt.Equal(testStart.Add(testMaxAge)) {
		t.Errorf("session %+v", in.Session)
	}

	if len(rec.events) != 1 || rec.events[0] != (auth.UserRegistered{UserID: u.ID, Email: testEmail}) {
		t.Errorf("events %v", rec.events)
	}

	// sign-up logs in
	if got, sess, err := svc.Authenticate(ctx, token); err != nil || got.ID != u.ID || sess.Meta != testMeta {
		t.Errorf("authenticate after register: %+v %+v %v", got, sess, err)
	}

	if _, err := svc.Register(ctx, signUp(testEmail, testPassword), testMeta); fieldCode(err, "email") != "taken" {
		t.Errorf("duplicate email: %v", err)
	}

	if _, err := svc.Register(ctx, signUp("bob@example.com", "password1"), testMeta); fieldCode(err, "password") != "common" {
		t.Errorf("weak password: %v", err)
	}

	if _, err := svc.Login(ctx, testEmail, "wrong password!", testMeta); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("wrong password: %v", err)
	}

	if _, err := svc.Login(ctx, "nobody@example.com", testPassword, testMeta); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("unknown email: %v", err)
	}

	in, err = svc.Login(ctx, testEmail, testPassword, testMeta)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.Logout(ctx, in.Token); err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.Authenticate(ctx, in.Token); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("after logout: %v", err)
	}
}

func TestAuthSessionExpiry(t *testing.T) {
	ctx := t.Context()
	c := newClock()
	svc, _ := newAuth(t, c, cheap)

	in, err := svc.Register(ctx, signUp(testEmail, testPassword), testMeta)
	if err != nil {
		t.Fatal(err)
	}

	token := in.Token

	// Used just often enough, the session survives idle checks...
	for c.Now().Before(testStart.Add(testMaxAge - testIdle)) {
		c.Advance(testIdle - time.Minute)

		if _, _, err := svc.Authenticate(ctx, token); err != nil {
			t.Fatalf("at %v: %v", c.Now(), err)
		}
	}

	// ...but not its absolute age.
	c.Set(testStart.Add(testMaxAge))

	if _, _, err := svc.Authenticate(ctx, token); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("past max age: %v", err)
	}

	// Idle expiry, and the sweep removes such sessions.
	in, _ = svc.Login(ctx, testEmail, testPassword, testMeta)
	token = in.Token
	c.Advance(testIdle)

	if n, err := svc.SweepSessions(ctx); err != nil || n != 1 {
		t.Errorf("sweep: %d %v", n, err)
	}

	if _, _, err := svc.Authenticate(ctx, token); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("idle: %v", err)
	}
}

func TestAuthSessionsCapRevokeAndChangePassword(t *testing.T) {
	ctx := t.Context()
	c := newClock()
	svc, rec := newAuth(t, c, cheap)

	first, err := svc.Register(ctx, signUp(testEmail, testPassword), testMeta)
	if err != nil {
		t.Fatal(err)
	}

	u := first.User

	var tokens []string
	for range testSessions {
		c.Advance(time.Second)

		in, err := svc.Login(ctx, testEmail, testPassword, testMeta)
		if err != nil {
			t.Fatal(err)
		}

		tokens = append(tokens, in.Token)
	}

	// cap: the oldest (from Register) is gone
	if _, _, err := svc.Authenticate(ctx, first.Token); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("oldest session should be trimmed: %v", err)
	}

	sessions, _ := svc.Sessions(ctx, u.ID)
	if len(sessions) != testSessions {
		t.Fatalf("%d sessions, want %d", len(sessions), testSessions)
	}

	if err := svc.RevokeSession(ctx, "usr_someoneelse", sessions[0].ID); !apperr.Is(err, apperr.KindNotFound) {
		t.Errorf("revoking another user's session: %v", err)
	}

	if err := svc.RevokeSession(ctx, u.ID, sessions[0].ID); err != nil {
		t.Fatal(err)
	}

	_, current, err := svc.Authenticate(ctx, tokens[0])
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.ChangePassword(ctx, current, "not it", "a brand new secret"); fieldCode(err, "current_password") != "incorrect" {
		t.Errorf("wrong current password: %v", err)
	}

	changed, err := svc.ChangePassword(ctx, current, testPassword, "a brand new secret")
	if err != nil {
		t.Fatal(err)
	}

	for _, tok := range tokens {
		if _, _, err := svc.Authenticate(ctx, tok); err == nil {
			t.Error("old sessions must end on password change")
		}
	}

	if _, _, err := svc.Authenticate(ctx, changed.Token); err != nil {
		t.Errorf("rotated session: %v", err)
	}

	if last := rec.events[len(rec.events)-1]; last != (auth.PasswordChanged{UserID: u.ID}) {
		t.Errorf("last event %v", last)
	}

	if _, err := svc.Login(ctx, testEmail, "a brand new secret", testMeta); err != nil {
		t.Errorf("login with new password: %v", err)
	}
}

func TestAuthRehashOnLogin(t *testing.T) {
	ctx := t.Context()
	db := newDB(t)
	newSvc := func(pw secure.PasswordOptions) *auth.Service {
		return auth.New(auth.Options{DB: db, Passwords: secure.NewPasswords(pw), Logger: quietLog()})
	}

	if _, err := newSvc(cheap).Register(ctx, signUp(testEmail, testPassword), testMeta); err != nil {
		t.Fatal(err)
	}

	stronger := secure.PasswordOptions{Memory: 2 * cheap.Memory, Time: 1, Threads: 1}
	if _, err := newSvc(stronger).Login(ctx, testEmail, testPassword, testMeta); err != nil {
		t.Fatal(err)
	}

	var hash string
	if err := db.Read.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE email = ?`, testEmail).Scan(&hash); err != nil {
		t.Fatal(err)
	}

	if ok, rehash, _ := secure.NewPasswords(stronger).Verify(testPassword, hash); !ok || rehash {
		t.Errorf("hash should use the new parameters: %s", hash)
	}
}

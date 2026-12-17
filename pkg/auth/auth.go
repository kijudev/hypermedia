// Package auth is email and password login with server-side sessions.
//
//	svc := auth.New(auth.Options{
//		DB:        db, // *sqlite.DB
//		Passwords: secure.NewPasswords(secure.PasswordOptions{}),
//		Publisher: bus,
//	})
//
//	in, err := svc.Register(ctx, email, password, meta) // logs in too
//	user, sess, err := svc.Authenticate(ctx, in.Token)  // per request
//
// The token goes in the user's cookie; the database keeps only its SHA-256.
// Sessions end after IdleTimeout without use or MaxAge after login. Errors
// that reach users are apperr: Invalid with field codes, Unauthorized for a
// failed login or a missing session.
package auth

import (
	"context"
	"embed"
	"errors"
	"time"

	"hypermedia/pkg/migrate"
	"hypermedia/pkg/msg"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations creates the users and sessions tables; apply it with
// migrate.Up.
var Migrations = migrate.Module{Name: "auth", FS: migrations}

// errNotFound is what the repository returns when a lookup finds nothing.
var errNotFound = errors.New("auth: not found")

type User struct {
	ID        string // usr_...
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Session struct {
	ID         string // ses_...; safe to show and to use in URLs
	UserID     string
	CreatedAt  time.Time
	LastSeenAt time.Time // updated at most about once an hour
	ExpiresAt  time.Time // absolute; idle expiry is LastSeenAt + IdleTimeout
	Meta       Meta
}

// SignedIn is a session just started by Register, Login or ChangePassword.
// Token goes in the user's cookie, which should expire with
// Session.ExpiresAt; the database keeps only its hash.
type SignedIn struct {
	User    User
	Session Session
	Token   string
}

// Meta describes the client a session was created from, for the
// "my sessions" list.
type Meta struct {
	UserAgent string
	IP        string
}

// Events, published after the change is committed.

type UserRegistered struct{ UserID, Email string }

func (UserRegistered) Kind() string { return "auth.user_registered" }

// PasswordChanged: every session of the user ended except the new one.
type PasswordChanged struct{ UserID string }

func (PasswordChanged) Kind() string { return "auth.password_changed" }

// SweepSessions is the job that deletes expired sessions. The app registers
// it, so auth doesn't depend on jobs:
//
//	jobs.Handle(q, "sweep-sessions", func(ctx context.Context, _ auth.SweepSessions) error {
//		_, err := svc.SweepSessions(ctx)
//		return err
//	})
//	jobs.Every(q, time.Hour, auth.SweepSessions{})
type SweepSessions struct{}

func (SweepSessions) Kind() string { return "auth.sweep_sessions" }

// Hasher hashes and verifies passwords; *secure.Passwords is one.
type Hasher interface {
	Hash(password string) string
	Verify(password, hash string) (ok, needsRehash bool, err error)
}

// Publisher announces events; *events.Bus is one.
type Publisher interface {
	Publish(ctx context.Context, e msg.Message) error
}

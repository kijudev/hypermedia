// Package auth is email and password login with server-side sessions.
//
//	svc := auth.NewService(auth.Options{
//		DB:        db,                             // dbtx.Transactor
//		Repo:      auth.NewSQLiteRepo(db.Conn()),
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

	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/msg"
)

//go:embed migrations/*.sql
var Migrations embed.FS

// ErrNotFound is what a Repository returns when a lookup finds nothing.
var ErrNotFound = errors.New("auth: not found")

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

// Repository stores users and sessions. Lookups that find nothing return
// ErrNotFound. Times are stored to the second.
type Repository interface {
	WithTx(tx dbtx.DBTX) Repository

	EmailTaken(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, u User, passwordHash string) error
	UserByEmail(ctx context.Context, email string) (u User, passwordHash string, err error)
	UserByID(ctx context.Context, id string) (u User, passwordHash string, err error)
	UpdatePassword(ctx context.Context, userID, passwordHash string, now time.Time) error

	CreateSession(ctx context.Context, s Session, tokenHash []byte) error
	SessionByTokenHash(ctx context.Context, tokenHash []byte) (Session, error)
	UserSessions(ctx context.Context, userID string) ([]Session, error) // most recently seen first
	TouchSession(ctx context.Context, id string, now time.Time) error

	DeleteSession(ctx context.Context, id string) error
	DeleteSessionByTokenHash(ctx context.Context, tokenHash []byte) error

	// DeleteUserSession deletes one session only if it belongs to userID.
	DeleteUserSession(ctx context.Context, userID, id string) (deleted bool, err error)

	// DeleteUserSessions deletes all of a user's sessions except exceptID
	// ("" deletes all).
	DeleteUserSessions(ctx context.Context, userID, exceptID string) error

	// TrimSessions keeps a user's keep most recently seen sessions.
	TrimSessions(ctx context.Context, userID string, keep int) error

	// DeleteExpiredSessions deletes sessions past expires_at or last seen
	// before idleCutoff.
	DeleteExpiredSessions(ctx context.Context, now, idleCutoff time.Time) (int64, error)
}

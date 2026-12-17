package auth

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/clock"
	"hypermedia/pkg/dbtx"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/msg"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/validate"
)

// Errors users see. Login has one error for an unknown email and a wrong
// password, so it doesn't reveal who has an account.
var (
	errInvalidLogin = apperr.Unauthorized("Invalid email or password.")
	errNoSession    = apperr.Unauthorized("Please log in.")
	errNoSuchSess   = apperr.NotFound("Session not found.")
)

// Options holds a Service's dependencies and settings.
type Options struct {
	DB        dbtx.Transactor // required
	Repo      Repository      // required
	Passwords Hasher          // required
	Publisher Publisher       // events; defaults to dropping them
	Clock     clock.Clock     // defaults to clock.System
	Logger    *slog.Logger    // defaults to slog.Default()

	// Zero values get the defaults noted.
	IdleTimeout time.Duration // DefaultIdleTimeout
	MaxAge      time.Duration // DefaultMaxAge
	MaxSessions int           // DefaultMaxSessions
}

func (o Options) withDefaults() Options {
	if o.Publisher == nil {
		o.Publisher = discard{}
	}

	if o.Clock == nil {
		o.Clock = clock.System{}
	}

	if o.Logger == nil {
		o.Logger = slog.Default()
	}

	if o.IdleTimeout <= 0 {
		o.IdleTimeout = DefaultIdleTimeout
	}

	if o.MaxAge <= 0 {
		o.MaxAge = DefaultMaxAge
	}

	if o.MaxSessions <= 0 {
		o.MaxSessions = DefaultMaxSessions
	}

	return o
}

type discard struct{}

func (discard) Publish(context.Context, msg.Message) error { return nil }

type Service struct {
	opts  Options
	repo  Repository
	log   *slog.Logger
	clock clock.Clock

	// touchAfter is how stale last_seen_at may get before it is written.
	touchAfter time.Duration

	// dummyHash is verified against when an email is unknown, so a failed
	// login takes as long either way.
	dummyHash string
}

// NewService builds a Service; it panics without DB, Repo or Passwords.
func NewService(opts Options) *Service {
	if opts.DB == nil || opts.Repo == nil || opts.Passwords == nil {
		panic("auth: Options.DB, Repo and Passwords are required")
	}

	opts = opts.withDefaults()

	return &Service{
		opts:       opts,
		repo:       opts.Repo,
		log:        opts.Logger,
		clock:      opts.Clock,
		touchAfter: min(touchInterval, opts.IdleTimeout/touchIdleParts),
		dummyHash:  opts.Passwords.Hash(secure.GenerateToken()),
	}
}

// Register creates a user and logs them in, returning the session token.
// Bad input and a taken email are apperr.Invalid (field "email" code
// "taken"); the password must pass secure.CheckPassword.
func (s *Service) Register(ctx context.Context, email, password string, meta Meta) (User, string, error) {
	email = normalizeEmail(email)

	v := validate.New()
	v.String("email", email).Required().Email().MaxLen(emailMaxLen)
	checkPassword(v, "password", password, email)

	if err := v.Err(msgFixFields); err != nil {
		return User{}, "", err
	}

	// Hash before the transaction: it is slow and SQLite has one writer.
	hash := s.opts.Passwords.Hash(password)
	now := s.clock.Now()
	u := User{ID: secure.GenerateID(userPrefix), Email: email, CreatedAt: now, UpdatedAt: now}

	var token string

	err := s.opts.DB.Tx(ctx, func(tx dbtx.DBTX) error {
		repo := s.repo.WithTx(tx)

		// Race-free: the transaction holds the single writer from BEGIN.
		taken, err := repo.EmailTaken(ctx, email)
		if err != nil {
			return err
		}

		if taken {
			return apperr.Invalid(msgFixFields, apperr.Field("email", "taken"))
		}

		if err := repo.CreateUser(ctx, u, hash); err != nil {
			return err
		}

		t, err := s.startSession(ctx, repo, u.ID, meta, now)
		token = t

		return err
	})
	if err != nil {
		return User{}, "", err
	}

	s.log.InfoContext(ctx, "user registered", "user", u.ID)
	s.publish(ctx, UserRegistered{UserID: u.ID, Email: u.Email})

	return u, token, nil
}

// Login checks the email and password and starts a session, returning its
// token. A hash made with outdated parameters is replaced on the way.
func (s *Service) Login(ctx context.Context, email, password string, meta Meta) (User, string, error) {
	email = normalizeEmail(email)

	v := validate.New()
	v.String("email", email).Required()
	v.String("password", password).Required()

	if err := v.Err(msgFixFields); err != nil {
		return User{}, "", err
	}

	u, hash, err := s.repo.UserByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		_, _, _ = s.opts.Passwords.Verify(password, s.dummyHash)
		s.log.InfoContext(ctx, "login failed", "reason", "unknown email")

		return User{}, "", errInvalidLogin
	}

	if err != nil {
		return User{}, "", err
	}

	ok, rehash, err := s.opts.Passwords.Verify(password, hash)
	if err != nil {
		return User{}, "", err
	}

	if !ok {
		s.log.InfoContext(ctx, "login failed", "reason", "wrong password", "user", u.ID)

		return User{}, "", errInvalidLogin
	}

	var newHash string
	if rehash {
		newHash = s.opts.Passwords.Hash(password)
	}

	now := s.clock.Now()

	var token string

	err = s.opts.DB.Tx(ctx, func(tx dbtx.DBTX) error {
		repo := s.repo.WithTx(tx)

		if newHash != "" {
			if err := repo.UpdatePassword(ctx, u.ID, newHash, now); err != nil {
				return err
			}
		}

		t, err := s.startSession(ctx, repo, u.ID, meta, now)
		token = t

		return err
	})
	if err != nil {
		return User{}, "", err
	}

	s.log.InfoContext(ctx, "logged in", "user", u.ID, "rehashed", rehash)

	return u, token, nil
}

// Authenticate returns the user and session for a session token. A missing,
// unknown or expired token is apperr.Unauthorized; an expired session is
// deleted.
func (s *Service) Authenticate(ctx context.Context, token string) (User, Session, error) {
	if token == "" {
		return User{}, Session{}, errNoSession
	}

	sess, err := s.repo.SessionByTokenHash(ctx, secure.HashToken(token))
	if errors.Is(err, ErrNotFound) {
		return User{}, Session{}, errNoSession
	}

	if err != nil {
		return User{}, Session{}, err
	}

	now := s.clock.Now()

	if s.expired(sess, now) {
		if err := s.repo.DeleteSession(ctx, sess.ID); err != nil {
			return User{}, Session{}, err
		}

		return User{}, Session{}, errNoSession
	}

	if now.Sub(sess.LastSeenAt) >= s.touchAfter {
		if err := s.repo.TouchSession(ctx, sess.ID, now); err != nil {
			return User{}, Session{}, err
		}

		sess.LastSeenAt = now
	}

	u, _, err := s.repo.UserByID(ctx, sess.UserID)
	if errors.Is(err, ErrNotFound) {
		return User{}, Session{}, errNoSession // deleted meanwhile
	}

	if err != nil {
		return User{}, Session{}, err
	}

	return u, sess, nil
}

// Logout ends the session of token. Unknown tokens are fine: the result is
// the same.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	return s.repo.DeleteSessionByTokenHash(ctx, secure.HashToken(token))
}

// ChangePassword sets a new password after checking the current one, ends
// every session of the user and starts a new one in place of sess,
// returning its token. A wrong current password is apperr.Invalid (field
// "current_password" code "incorrect").
func (s *Service) ChangePassword(ctx context.Context, sess Session, current, next string) (string, error) {
	u, hash, err := s.repo.UserByID(ctx, sess.UserID)
	if errors.Is(err, ErrNotFound) {
		return "", errNoSession
	}

	if err != nil {
		return "", err
	}

	v := validate.New()
	v.String("current_password", current).Required()
	checkPassword(v, "new_password", next, u.Email)

	if err := v.Err(msgFixFields); err != nil {
		return "", err
	}

	ok, _, err := s.opts.Passwords.Verify(current, hash)
	if err != nil {
		return "", err
	}

	if !ok {
		return "", apperr.Invalid(msgFixFields, apperr.Field("current_password", "incorrect"))
	}

	newHash := s.opts.Passwords.Hash(next)
	now := s.clock.Now()

	var token string

	err = s.opts.DB.Tx(ctx, func(tx dbtx.DBTX) error {
		repo := s.repo.WithTx(tx)

		if err := repo.UpdatePassword(ctx, u.ID, newHash, now); err != nil {
			return err
		}

		if err := repo.DeleteUserSessions(ctx, u.ID, ""); err != nil {
			return err
		}

		t, err := s.startSession(ctx, repo, u.ID, sess.Meta, now)
		token = t

		return err
	})
	if err != nil {
		return "", err
	}

	s.log.InfoContext(ctx, "password changed", "user", u.ID)
	s.publish(ctx, PasswordChanged{UserID: u.ID})

	return token, nil
}

// Sessions lists a user's sessions, most recently seen first, expired ones
// left out.
func (s *Service) Sessions(ctx context.Context, userID string) ([]Session, error) {
	all, err := s.repo.UserSessions(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := s.clock.Now()

	live := all[:0]
	for _, sess := range all {
		if !s.expired(sess, now) {
			live = append(live, sess)
		}
	}

	return live, nil
}

// RevokeSession ends one of the user's sessions. A session that doesn't
// exist or belongs to someone else is apperr.NotFound.
func (s *Service) RevokeSession(ctx context.Context, userID, sessionID string) error {
	if !secure.CheckID(sessionPrefix, sessionID) {
		return errNoSuchSess
	}

	deleted, err := s.repo.DeleteUserSession(ctx, userID, sessionID)
	if err != nil {
		return err
	}

	if !deleted {
		return errNoSuchSess
	}

	return nil
}

// RevokeOtherSessions ends every session of the user except keepID (the
// current one).
func (s *Service) RevokeOtherSessions(ctx context.Context, userID, keepID string) error {
	return s.repo.DeleteUserSessions(ctx, userID, keepID)
}

// SweepSessions deletes expired sessions and returns how many; run it as a
// recurring job (see SweepSessions the type).
func (s *Service) SweepSessions(ctx context.Context) (int64, error) {
	now := s.clock.Now()

	n, err := s.repo.DeleteExpiredSessions(ctx, now, now.Add(-s.opts.IdleTimeout))
	if err != nil {
		return 0, err
	}

	logging.Trace(ctx, s.log, "swept sessions", "deleted", n)

	return n, nil
}

// startSession creates a session on repo (bound to a transaction), trims
// the user's sessions to MaxSessions and returns the token.
func (s *Service) startSession(ctx context.Context, repo Repository, userID string, meta Meta, now time.Time) (string, error) {
	token := secure.GenerateToken()

	if len(meta.UserAgent) > userAgentMaxLen {
		meta.UserAgent = strings.ToValidUTF8(meta.UserAgent[:userAgentMaxLen], "")
	}

	sess := Session{
		ID:         secure.GenerateID(sessionPrefix),
		UserID:     userID,
		CreatedAt:  now,
		LastSeenAt: now,
		ExpiresAt:  now.Add(s.opts.MaxAge),
		Meta:       meta,
	}

	if err := repo.CreateSession(ctx, sess, secure.HashToken(token)); err != nil {
		return "", err
	}

	if err := repo.TrimSessions(ctx, userID, s.opts.MaxSessions); err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) expired(sess Session, now time.Time) bool {
	return !now.Before(sess.ExpiresAt) || !now.Before(sess.LastSeenAt.Add(s.opts.IdleTimeout))
}

// publish announces e. The change is already committed, so a failure (the
// bus shutting down) is logged, not returned.
func (s *Service) publish(ctx context.Context, e msg.Message) {
	if err := s.opts.Publisher.Publish(ctx, e); err != nil {
		s.log.WarnContext(ctx, "publish event", "kind", e.Kind(), logging.Err(err))
	}
}

// checkPassword adds field's errors: required, then the password policy.
func checkPassword(v *validate.Validator, field, password, email string) {
	v.String(field, password).Required()

	code, params := secure.CheckPassword(password, email)
	v.Check(code == "", field, code, params...)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

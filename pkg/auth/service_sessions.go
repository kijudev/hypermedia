package auth

import (
	"context"
	"errors"
	"hypermedia/pkg/apperr"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/sqlite"
	"hypermedia/pkg/validate"
	"strings"
	"time"
)

// Login checks the email and password and starts a session. A hash made
// with outdated parameters is replaced on the way.
func (s *Service) Login(ctx context.Context, email, password string, meta Meta) (SignedIn, error) {
	email = normalizeEmail(email)

	v := validate.New()
	v.String(FieldEmail, email).Required()
	v.String(FieldPassword, password).Required()

	if err := v.Err(msgFixFields); err != nil {
		return SignedIn{}, err
	}

	u, hash, err := s.repo.UserByEmail(ctx, email)
	if errors.Is(err, errNotFound) {
		_, _, _ = s.opts.Passwords.Verify(password, s.dummyHash)
		s.log.InfoContext(ctx, "login failed", "reason", "unknown email")

		return SignedIn{}, errInvalidLogin
	}

	if err != nil {
		return SignedIn{}, err
	}

	ok, rehash, err := s.opts.Passwords.Verify(password, hash)
	if err != nil {
		return SignedIn{}, err
	}

	if !ok {
		s.log.InfoContext(ctx, "login failed", "reason", "wrong password", "user", u.ID)

		return SignedIn{}, errInvalidLogin
	}

	var newHash string
	if rehash {
		newHash = s.opts.Passwords.Hash(password)
	}

	now := s.clock.Now()

	var in SignedIn

	err = s.opts.DB.Tx(ctx, func(tx sqlite.DBTX) error {
		repo := s.repo.WithTx(tx)

		if newHash != "" {
			if err := repo.UpdatePassword(ctx, u.ID, newHash, now); err != nil {
				return err
			}
		}

		var err error
		in, err = s.startSession(ctx, repo, u, meta, now)

		return err
	})
	if err != nil {
		return SignedIn{}, err
	}

	s.log.InfoContext(ctx, "logged in", "user", u.ID, "rehashed", rehash)

	return in, nil
}

// Authenticate returns the user and session for a session token. A missing,
// unknown or expired token is apperr.Unauthorized; an expired session is
// deleted.
func (s *Service) Authenticate(ctx context.Context, token string) (User, Session, error) {
	if token == "" {
		return User{}, Session{}, errNoSession
	}

	sess, err := s.repo.SessionByTokenHash(ctx, secure.HashToken(token))
	if errors.Is(err, errNotFound) {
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
	if errors.Is(err, errNotFound) {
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
// every session of the user and starts a new one in place of sess. A wrong
// current password is apperr.Invalid (field "current_password",
// validate.CodeIncorrect).
func (s *Service) ChangePassword(ctx context.Context, sess Session, current, next string) (SignedIn, error) {
	u, hash, err := s.repo.UserByID(ctx, sess.UserID)
	if errors.Is(err, errNotFound) {
		return SignedIn{}, errNoSession
	}

	if err != nil {
		return SignedIn{}, err
	}

	v := validate.New()
	v.String(FieldCurrentPassword, current).Required()
	checkPassword(v, FieldNewPassword, next, u.Email)

	if err := v.Err(msgFixFields); err != nil {
		return SignedIn{}, err
	}

	ok, _, err := s.opts.Passwords.Verify(current, hash)
	if err != nil {
		return SignedIn{}, err
	}

	if !ok {
		return SignedIn{}, apperr.Invalid(msgFixFields, apperr.Field(FieldCurrentPassword, validate.CodeIncorrect))
	}

	newHash := s.opts.Passwords.Hash(next)
	now := s.clock.Now()

	var in SignedIn

	err = s.opts.DB.Tx(ctx, func(tx sqlite.DBTX) error {
		repo := s.repo.WithTx(tx)

		if err := repo.UpdatePassword(ctx, u.ID, newHash, now); err != nil {
			return err
		}

		if err := repo.DeleteUserSessions(ctx, u.ID, ""); err != nil {
			return err
		}

		var err error
		in, err = s.startSession(ctx, repo, u, sess.Meta, now)

		return err
	})
	if err != nil {
		return SignedIn{}, err
	}

	s.log.InfoContext(ctx, "password changed", "user", u.ID)
	s.publish(ctx, PasswordChanged{UserID: u.ID})

	return in, nil
}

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

func (s *Service) RevokeOtherSessions(ctx context.Context, userID, keepID string) error {
	return s.repo.DeleteUserSessions(ctx, userID, keepID)
}

func (s *Service) SweepSessions(ctx context.Context) (int64, error) {
	now := s.clock.Now()

	n, err := s.repo.DeleteExpiredSessions(ctx, now, now.Add(-s.opts.IdleTimeout))
	if err != nil {
		return 0, err
	}

	logging.Trace(ctx, s.log, "swept sessions", "deleted", n)

	return n, nil
}

func (s *Service) startSession(ctx context.Context, repo *repository, u User, meta Meta, now time.Time) (SignedIn, error) {
	token := secure.GenerateToken()

	if len(meta.UserAgent) > userAgentMaxLen {
		meta.UserAgent = strings.ToValidUTF8(meta.UserAgent[:userAgentMaxLen], "")
	}

	sess := Session{
		ID:         secure.GenerateID(sessionPrefix),
		UserID:     u.ID,
		CreatedAt:  now,
		LastSeenAt: now,
		ExpiresAt:  now.Add(s.opts.MaxAge),
		Meta:       meta,
	}

	if err := repo.CreateSession(ctx, sess, secure.HashToken(token)); err != nil {
		return SignedIn{}, err
	}

	if err := repo.TrimSessions(ctx, u.ID, s.opts.MaxSessions); err != nil {
		return SignedIn{}, err
	}

	return SignedIn{User: u, Session: sess, Token: token}, nil
}

func (s *Service) expired(sess Session, now time.Time) bool {
	return !now.Before(sess.ExpiresAt) || !now.Before(sess.LastSeenAt.Add(s.opts.IdleTimeout))
}

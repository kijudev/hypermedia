package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"hypermedia/pkg/sqlite"
)

// repository stores users and sessions. Lookups that find nothing return
// errNotFound. Times are stored as Unix seconds.
type repository struct {
	conn sqlite.Conn
}

// WithTx returns a copy bound to tx; inside a transaction use only that one.
func (r *repository) WithTx(tx sqlite.DBTX) *repository {
	return &repository{conn: r.conn.WithTx(tx)}
}

// EmailTaken reports whether another user than exceptID ("" for none) has
// email.
func (r *repository) EmailTaken(ctx context.Context, email, exceptID string) (bool, error) {
	var taken bool
	err := r.conn.Read.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM users WHERE email = ? AND id != ?)`, email, exceptID).Scan(&taken)

	return taken, err
}

func (r *repository) CreateUser(ctx context.Context, u User, passwordHash string) error {
	_, err := r.conn.Write.ExecContext(ctx, `
		INSERT INTO users (id, email, name, role, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Email, u.Name, u.Role, passwordHash, u.CreatedAt.Unix(), u.UpdatedAt.Unix())

	return err
}

const userColumns = `id, email, name, role, password_hash, created_at, updated_at`

func (r *repository) UserByEmail(ctx context.Context, email string) (User, string, error) {
	return scanUser(r.conn.Read.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE email = ?`, email))
}

func (r *repository) UserByID(ctx context.Context, id string) (User, string, error) {
	return scanUser(r.conn.Read.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id = ?`, id))
}

func (r *repository) Users(ctx context.Context) ([]User, error) {
	rows, err := r.conn.Read.QueryContext(ctx, `SELECT `+userColumns+` FROM users ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var out []User
	for rows.Next() {
		u, _, err := scanUser(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, u)
	}

	return out, rows.Err()
}

func (r *repository) UpdateProfile(ctx context.Context, u User) error {
	_, err := r.conn.Write.ExecContext(ctx,
		`UPDATE users SET email = ?, name = ?, updated_at = ? WHERE id = ?`, u.Email, u.Name, u.UpdatedAt.Unix(), u.ID)

	return err
}

func (r *repository) SetRole(ctx context.Context, id string, role Role, now time.Time) error {
	_, err := r.conn.Write.ExecContext(ctx,
		`UPDATE users SET role = ?, updated_at = ? WHERE id = ?`, role, now.Unix(), id)

	return err
}

func (r *repository) DeleteUser(ctx context.Context, id string) error {
	_, err := r.conn.Write.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)

	return err
}

func (r *repository) CountRole(ctx context.Context, role Role) (int, error) {
	var n int
	err := r.conn.Read.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE role = ?`, role).Scan(&n)

	return n, err
}

func (r *repository) UpdatePassword(ctx context.Context, userID, passwordHash string, now time.Time) error {
	_, err := r.conn.Write.ExecContext(ctx,
		`UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`, passwordHash, now.Unix(), userID)

	return err
}

func (r *repository) CreateSession(ctx context.Context, s Session, tokenHash []byte) error {
	_, err := r.conn.Write.ExecContext(ctx, `
		INSERT INTO sessions (id, token_hash, user_id, created_at, last_seen_at, expires_at, user_agent, ip)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, tokenHash, s.UserID, s.CreatedAt.Unix(), s.LastSeenAt.Unix(), s.ExpiresAt.Unix(),
		s.Meta.UserAgent, s.Meta.IP)

	return err
}

const sessionColumns = `id, user_id, created_at, last_seen_at, expires_at, user_agent, ip`

func (r *repository) SessionByTokenHash(ctx context.Context, tokenHash []byte) (Session, error) {
	row := r.conn.Read.QueryRowContext(ctx, `SELECT `+sessionColumns+` FROM sessions WHERE token_hash = ?`, tokenHash)

	s, err := scanSession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, errNotFound
	}

	return s, err
}

func (r *repository) UserSessions(ctx context.Context, userID string) ([]Session, error) {
	rows, err := r.conn.Read.QueryContext(ctx, `
		SELECT `+sessionColumns+` FROM sessions
		WHERE user_id = ? ORDER BY last_seen_at DESC, rowid DESC`, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var out []Session
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, s)
	}

	return out, rows.Err()
}

func (r *repository) TouchSession(ctx context.Context, id string, now time.Time) error {
	_, err := r.conn.Write.ExecContext(ctx, `UPDATE sessions SET last_seen_at = ? WHERE id = ?`, now.Unix(), id)

	return err
}

func (r *repository) DeleteSession(ctx context.Context, id string) error {
	_, err := r.conn.Write.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id)

	return err
}

func (r *repository) DeleteSessionByTokenHash(ctx context.Context, tokenHash []byte) error {
	_, err := r.conn.Write.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)

	return err
}

// DeleteUserSession deletes one session only if it belongs to userID.
func (r *repository) DeleteUserSession(ctx context.Context, userID, id string) (bool, error) {
	res, err := r.conn.Write.ExecContext(ctx, `DELETE FROM sessions WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()

	return n > 0, err
}

// DeleteUserSessions deletes all of a user's sessions except exceptID
// ("" deletes all).
func (r *repository) DeleteUserSessions(ctx context.Context, userID, exceptID string) error {
	_, err := r.conn.Write.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id != ?`, userID, exceptID)

	return err
}

func (r *repository) TrimSessions(ctx context.Context, userID string, keep int) error {
	// rowid breaks ties within the same second in favour of the newest.
	_, err := r.conn.Write.ExecContext(ctx, `
		DELETE FROM sessions WHERE user_id = ? AND id NOT IN (
			SELECT id FROM sessions WHERE user_id = ?
			ORDER BY last_seen_at DESC, rowid DESC LIMIT ?
		)`, userID, userID, keep)

	return err
}

func (r *repository) DeleteExpiredSessions(ctx context.Context, now, idleCutoff time.Time) (int64, error) {
	res, err := r.conn.Write.ExecContext(ctx,
		`DELETE FROM sessions WHERE expires_at <= ? OR last_seen_at <= ?`, now.Unix(), idleCutoff.Unix())
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

func scanUser(row scanner) (User, string, error) {
	var (
		u                User
		hash             string
		created, updated int64
	)

	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &hash, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, "", errNotFound
	}

	if err != nil {
		return User{}, "", err
	}

	u.CreatedAt, u.UpdatedAt = unix(created), unix(updated)

	return u, hash, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSession(row scanner) (Session, error) {
	var (
		s                      Session
		created, seen, expires int64
	)

	err := row.Scan(&s.ID, &s.UserID, &created, &seen, &expires, &s.Meta.UserAgent, &s.Meta.IP)
	if err != nil {
		return Session{}, err
	}

	s.CreatedAt, s.LastSeenAt, s.ExpiresAt = unix(created), unix(seen), unix(expires)

	return s, nil
}

func unix(sec int64) time.Time {
	return time.Unix(sec, 0).UTC()
}

-- +goose Up
CREATE TABLE sessions (
    id           TEXT PRIMARY KEY,            -- ses_..., the public handle
    token_hash   BLOB NOT NULL UNIQUE,        -- SHA-256 of the cookie token
    user_id      TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    expires_at   INTEGER NOT NULL,            -- absolute expiry
    user_agent   TEXT NOT NULL,
    ip           TEXT NOT NULL
) STRICT;

-- a user's sessions, most recently seen first (list, cap)
CREATE INDEX sessions_user ON sessions (user_id, last_seen_at);

-- sweep: absolute and idle expiry
CREATE INDEX sessions_expires ON sessions (expires_at);
CREATE INDEX sessions_last_seen ON sessions (last_seen_at);

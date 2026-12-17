-- +goose Up
CREATE TABLE users (
    id            TEXT PRIMARY KEY,           -- usr_...
    email         TEXT NOT NULL UNIQUE,       -- trimmed, lowercased
    password_hash TEXT NOT NULL,              -- Argon2id PHC string
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
) STRICT;

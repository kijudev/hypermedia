-- +goose Up
CREATE TABLE jobs (
    id           TEXT PRIMARY KEY,
    kind         TEXT NOT NULL,
    payload      TEXT NOT NULL,
    status       TEXT NOT NULL CHECK (status IN ('pending', 'running', 'done', 'failed')),
    attempts     INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL,
    run_at       INTEGER NOT NULL,
    locked_until INTEGER,
    last_error   TEXT,
    unique_key   TEXT,
    created_at   INTEGER NOT NULL,
    finished_at  INTEGER
) STRICT;

-- claiming: next pending job, or a running one whose lock expired
CREATE INDEX jobs_pending ON jobs (run_at) WHERE status = 'pending';
CREATE INDEX jobs_running ON jobs (locked_until) WHERE status = 'running';

-- cleanup of old history
CREATE INDEX jobs_finished ON jobs (status, finished_at) WHERE status IN ('done', 'failed');

-- jobs.Unique: one waiting or running job per key
CREATE UNIQUE INDEX jobs_unique ON jobs (unique_key)
    WHERE unique_key IS NOT NULL AND status IN ('pending', 'running');

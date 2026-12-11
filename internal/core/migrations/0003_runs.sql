CREATE TABLE runs (
    id               TEXT PRIMARY KEY,
    project_id       TEXT NOT NULL,
    recipe           TEXT NOT NULL,
    runner           TEXT NOT NULL,
    started_at       TEXT NOT NULL,
    ended_at         TEXT,
    exit_code        INTEGER,
    state            TEXT NOT NULL CHECK (state IN ('running', 'passed', 'failed', 'cancelled', 'lost')),
    pid              INTEGER,
    log_path         TEXT NOT NULL,
    cancel_requested INTEGER NOT NULL DEFAULT 0
) STRICT;

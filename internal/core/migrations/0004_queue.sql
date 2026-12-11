-- A run waits as 'queued' until the budget of the machine has a place for it. SQLite cannot change a CHECK
-- constraint, so the table is rebuilt; rowid keeps the order of the runs, which is the order of the queue.
CREATE TABLE runs_new (
    id               TEXT PRIMARY KEY,
    project_id       TEXT NOT NULL,
    recipe           TEXT NOT NULL,
    runner           TEXT NOT NULL,
    started_at       TEXT NOT NULL,
    ended_at         TEXT,
    exit_code        INTEGER,
    state            TEXT NOT NULL CHECK (state IN ('queued', 'running', 'passed', 'failed', 'cancelled', 'lost')),
    pid              INTEGER,
    log_path         TEXT NOT NULL,
    cancel_requested INTEGER NOT NULL DEFAULT 0,
    queued_at        TEXT,
    reason           TEXT,
    notice           TEXT
) STRICT;

INSERT INTO runs_new (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, pid, log_path,
                      cancel_requested, queued_at)
SELECT id, project_id, recipe, runner, started_at, ended_at, exit_code, state, pid, log_path, cancel_requested,
       started_at
FROM runs ORDER BY rowid;

DROP TABLE runs;
ALTER TABLE runs_new RENAME TO runs;

-- Only settings that were changed are stored; the others keep their defaults.
CREATE TABLE budget (
    name  TEXT PRIMARY KEY,
    value INTEGER NOT NULL
) STRICT;

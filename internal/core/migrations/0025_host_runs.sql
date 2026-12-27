-- The random ID of this data directory. The service names it to its clients, which know a host again by it, whatever
-- its name and address are by then.
CREATE TABLE instance (id TEXT NOT NULL) STRICT;
INSERT INTO instance (id) VALUES (lower(hex(randomblob(16))));

-- The runs this machine started on a host. They are not in the table runs, as they take no place and no ports here,
-- have no process here and say nothing about the runs of this machine. Their results are in run_results.
-- instance is the ID of the data directory of the host, empty where its service names none; host_run is the ID of the
-- run there, which means nothing on any other host. project_id is empty for a project this machine does not know.
-- A run that is queued or running while no process here follows it waits for its result. log_due is 1 as long as the log
-- may lack a part.
CREATE TABLE host_runs (
    id            TEXT PRIMARY KEY,
    host          TEXT NOT NULL,
    address       TEXT NOT NULL,
    instance      TEXT NOT NULL,
    host_run      TEXT NOT NULL,
    project_id    TEXT NOT NULL,
    project       TEXT NOT NULL,
    recipe        TEXT NOT NULL,
    runner        TEXT NOT NULL,
    args          TEXT NOT NULL,
    commit_id     TEXT NOT NULL,
    target_branch TEXT NOT NULL,
    target_commit TEXT NOT NULL,
    created_at    TEXT NOT NULL,
    started_at    TEXT NOT NULL,
    ended_at      TEXT,
    exit_code     INTEGER,
    state         TEXT NOT NULL CHECK (state IN ('queued', 'running', 'passed', 'failed', 'cancelled', 'lost')),
    position      INTEGER NOT NULL,
    reason        TEXT NOT NULL DEFAULT '',
    notice        TEXT NOT NULL DEFAULT '',
    repeat_run    TEXT NOT NULL DEFAULT '',
    repeat_state  TEXT NOT NULL DEFAULT '',
    variables     TEXT NOT NULL DEFAULT '[]',
    log_path      TEXT NOT NULL,
    log_due       INTEGER NOT NULL DEFAULT 1
) STRICT;

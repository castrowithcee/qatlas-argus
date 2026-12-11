ALTER TABLE projects ADD COLUMN junit_pattern TEXT NOT NULL DEFAULT '';

CREATE TABLE run_results (
    run_id   TEXT PRIMARY KEY,
    passed   INTEGER NOT NULL,
    failed   INTEGER NOT NULL,
    skipped  INTEGER NOT NULL,
    format   TEXT NOT NULL,
    failures TEXT NOT NULL
) STRICT;

CREATE TABLE code_commits (
    project_id   TEXT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    commit_id    TEXT NOT NULL,
    committed_at TEXT NOT NULL,
    subject      TEXT NOT NULL,
    recorded_at  TEXT NOT NULL,
    files        INTEGER NOT NULL,
    lines        INTEGER NOT NULL,
    code         INTEGER NOT NULL,
    comment      INTEGER NOT NULL,
    blank        INTEGER NOT NULL,
    PRIMARY KEY (project_id, commit_id)
) STRICT;

CREATE TABLE code_files (
    project_id TEXT NOT NULL,
    commit_id  TEXT NOT NULL,
    path       TEXT NOT NULL,
    language   TEXT NOT NULL,
    lines      INTEGER NOT NULL,
    code       INTEGER NOT NULL,
    comment    INTEGER NOT NULL,
    blank      INTEGER NOT NULL,
    PRIMARY KEY (project_id, commit_id, path),
    FOREIGN KEY (project_id, commit_id) REFERENCES code_commits (project_id, commit_id) ON DELETE CASCADE
) STRICT;

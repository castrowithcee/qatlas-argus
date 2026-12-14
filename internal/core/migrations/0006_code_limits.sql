-- Limits, exceptions and the frozen list of the code check live in the database of qargus, never in the
-- project. The tables are keyed by rule name and key, so rules for functions can join without a migration.
-- A NULL value turns the rule off.
CREATE TABLE code_limits (
    project_id TEXT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    rule       TEXT NOT NULL,
    value      INTEGER,
    PRIMARY KEY (project_id, rule)
) STRICT;

CREATE TABLE code_exceptions (
    project_id TEXT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    rule       TEXT NOT NULL,
    key        TEXT NOT NULL,
    value      INTEGER,
    reason     TEXT NOT NULL CHECK (reason <> ''),
    PRIMARY KEY (project_id, rule, key)
) STRICT;

CREATE TABLE code_frozen (
    project_id TEXT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    rule       TEXT NOT NULL,
    key        TEXT NOT NULL,
    value      INTEGER NOT NULL,
    PRIMARY KEY (project_id, rule, key)
) STRICT;

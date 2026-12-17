-- When a run of a project last started, in seconds since 1970: the time of last use of the cache directory of
-- the project, which the clean-up deletes once no run has used it for its period. The period is a setting of the
-- retention, stored like the others.
CREATE TABLE cache_use (
    project_id TEXT PRIMARY KEY,
    used_at    INTEGER NOT NULL
) STRICT;

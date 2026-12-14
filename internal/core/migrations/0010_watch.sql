-- Automatic runs: the branch and tag patterns a project is watched for (comma-separated, empty means off),
-- the recipe to run, the seconds between two queries of the remote, and the message of the last failed query.
ALTER TABLE projects ADD COLUMN watch_branches TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN watch_tags TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN watch_recipe TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN watch_interval INTEGER NOT NULL DEFAULT 60;
ALTER TABLE projects ADD COLUMN watch_error TEXT NOT NULL DEFAULT '';
-- 1 once the refs of the remote were noted without a run; 0 means the next query only notes them.
ALTER TABLE projects ADD COLUMN watch_seeded INTEGER NOT NULL DEFAULT 0;
-- The commit last seen on each watched ref of a project.
CREATE TABLE watch_seen (
    project_id TEXT NOT NULL,
    ref        TEXT NOT NULL,
    commit_id  TEXT NOT NULL,
    PRIMARY KEY (project_id, ref)
) STRICT;
-- Where a run came from: manual or poll.
ALTER TABLE runs ADD COLUMN origin TEXT NOT NULL DEFAULT 'manual';

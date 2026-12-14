-- The commit a run tested (empty for a run in the project directory) and the remote a project's commits are
-- tested from (empty means origin).
ALTER TABLE runs ADD COLUMN commit_id TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN remote TEXT NOT NULL DEFAULT '';

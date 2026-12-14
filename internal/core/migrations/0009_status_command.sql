-- The program a project calls to report the state of a run on a commit (empty means none).
ALTER TABLE projects ADD COLUMN status_command TEXT NOT NULL DEFAULT '';

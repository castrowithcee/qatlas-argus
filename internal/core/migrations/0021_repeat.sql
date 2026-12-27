-- 1 once a failed run on a commit of the project is repeated one time (0 means never).
ALTER TABLE projects ADD COLUMN repeat_failed INTEGER NOT NULL DEFAULT 0;
-- The failed run a run repeats; empty for every other run, as every older run was.
ALTER TABLE runs ADD COLUMN repeat_of TEXT NOT NULL DEFAULT '';
-- 1 from the end of a failed run that is to be repeated until its status is about to be reported, after the repeat.
ALTER TABLE runs ADD COLUMN repeat_pending INTEGER NOT NULL DEFAULT 0;
CREATE INDEX runs_repeat_of ON runs (repeat_of);
-- The runs of the same code, which the search for flaky tests compares.
CREATE INDEX runs_commit ON runs (project_id, commit_id);

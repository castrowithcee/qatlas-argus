-- The ref of a run that the automatic runs started for a branch, such as refs/heads/main; NULL for every other
-- run, so older runs are never taken for superseded ones.
ALTER TABLE runs ADD COLUMN ref TEXT;
-- The reason another process gave when it asked the owner of a run to cancel it; NULL for a plain cancel.
ALTER TABLE runs ADD COLUMN cancel_reason TEXT;
-- 1 when a new automatic run also cancels the running older runs of its branch and recipe, not only the waiting ones.
ALTER TABLE projects ADD COLUMN watch_cancel_running INTEGER NOT NULL DEFAULT 0;

-- 1 once the project also calls its status command when a run on a commit is queued (0 means only from its start on).
ALTER TABLE projects ADD COLUMN status_queued INTEGER NOT NULL DEFAULT 0;

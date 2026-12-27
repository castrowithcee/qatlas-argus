-- The files the size limit removed from the folder of a run; a run of an older database lost none.
ALTER TABLE runs ADD COLUMN files_removed INTEGER NOT NULL DEFAULT 0;
ALTER TABLE runs ADD COLUMN files_removed_bytes INTEGER NOT NULL DEFAULT 0;

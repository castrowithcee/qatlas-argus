-- What this machine knows of the files of a run on a host without asking the host. host_files and host_bytes are what the
-- host last said it has, host_removed and host_removed_bytes what its size limit removed. files_fetched is 1 once a
-- fetch has completed, files_omitted counts the files it left out, and files_gone is 1 when the host no longer had them.
ALTER TABLE host_runs ADD COLUMN host_files INTEGER NOT NULL DEFAULT 0;
ALTER TABLE host_runs ADD COLUMN host_bytes INTEGER NOT NULL DEFAULT 0;
ALTER TABLE host_runs ADD COLUMN host_removed INTEGER NOT NULL DEFAULT 0;
ALTER TABLE host_runs ADD COLUMN host_removed_bytes INTEGER NOT NULL DEFAULT 0;
ALTER TABLE host_runs ADD COLUMN files_fetched INTEGER NOT NULL DEFAULT 0;
ALTER TABLE host_runs ADD COLUMN files_omitted INTEGER NOT NULL DEFAULT 0;
ALTER TABLE host_runs ADD COLUMN files_gone INTEGER NOT NULL DEFAULT 0;

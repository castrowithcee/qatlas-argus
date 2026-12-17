-- The number of TCP ports on 127.0.0.1 a run of the project gets; 0 means none. A project that had no such
-- setting gets none.
ALTER TABLE projects ADD COLUMN port_count INTEGER NOT NULL DEFAULT 0;
-- The ports given to a run as a comma-separated list. NULL means none. A port counts as taken while its run is
-- queued or running, so it is free again once the run has ended or is marked lost.
ALTER TABLE runs ADD COLUMN ports TEXT;

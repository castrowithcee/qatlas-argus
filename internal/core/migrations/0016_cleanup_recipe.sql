-- The recipe a project runs after every run to clean up what the run left behind, such as containers (empty
-- means none). A project that had no such setting gets none.
ALTER TABLE projects ADD COLUMN cleanup_recipe TEXT NOT NULL DEFAULT '';
-- The cleanup recipe still to run for a run that was marked lost; empty means nothing is pending. The recipe is
-- the one the project had when the run was marked lost.
ALTER TABLE runs ADD COLUMN cleanup_pending TEXT NOT NULL DEFAULT '';

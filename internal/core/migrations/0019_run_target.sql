-- The branch a run merged its commit with before the test and the commit of that branch it was merged with; both
-- are empty for a run on the commit alone or in the project directory, as every older run was. The rules for
-- automatic runs may name such a branch as target; a stored rule without one stays as it is.
ALTER TABLE runs ADD COLUMN target_branch TEXT NOT NULL DEFAULT '';
ALTER TABLE runs ADD COLUMN target_commit TEXT NOT NULL DEFAULT '';

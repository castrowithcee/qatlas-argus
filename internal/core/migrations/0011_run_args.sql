-- The arguments of a run as a JSON list. NULL means unknown: the run was recorded before arguments were kept,
-- or by an older qargus that still runs.
ALTER TABLE runs ADD COLUMN args TEXT;

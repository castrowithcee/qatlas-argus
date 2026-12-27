-- The names of the variables of the vault a run got, as a JSON list; never a value. An older run got none.
ALTER TABLE runs ADD COLUMN variables TEXT NOT NULL DEFAULT '[]';

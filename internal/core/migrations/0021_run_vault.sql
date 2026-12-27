-- The names of the variables of the vault a run got, as a JSON list; never a value. An older run got none.
ALTER TABLE runs ADD COLUMN variables TEXT NOT NULL DEFAULT '[]';

-- The full name of the branch or tag whose new commit an automatic run is for; empty for every other run and an older
-- one. A run that ends while it waits for the vault gives the commit back to the automatic runs with it.
ALTER TABLE runs ADD COLUMN watched_ref TEXT NOT NULL DEFAULT '';

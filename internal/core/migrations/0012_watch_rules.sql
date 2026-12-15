-- The rules of the automatic runs in their order, as a JSON list of objects with branches and tags (both
-- comma-separated patterns) and recipe. A project that had a setting gets it as its one rule. The noted refs
-- stay, so nothing runs again. The columns watch_branches, watch_tags and watch_recipe are no longer read; they
-- stay for an older qargus that still finishes its runs during an update.
ALTER TABLE projects ADD COLUMN watch_rules TEXT NOT NULL DEFAULT '[]';
UPDATE projects SET watch_rules = json_array(json_object('branches', watch_branches, 'tags', watch_tags, 'recipe', watch_recipe))
WHERE watch_branches <> '' OR watch_tags <> '' OR watch_recipe <> '';

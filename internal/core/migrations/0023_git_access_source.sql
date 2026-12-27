-- Where an access gets its token: 'helper' for the credential helper in helper, or 'vault' for the vault, where the
-- token is kept under the ID of the access and helper is empty. An older access has a helper.
ALTER TABLE git_accesses ADD COLUMN source TEXT NOT NULL DEFAULT 'helper';

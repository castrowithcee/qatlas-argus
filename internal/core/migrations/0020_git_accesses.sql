-- Named accesses to Git servers over HTTPS. The helper is the credential helper Git asks for the password; no
-- password is stored. paths is a JSON list of the paths on the server the access is for, empty for all of it;
-- expires is a day (YYYY-MM-DD) or empty.
CREATE TABLE git_accesses (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    comment    TEXT NOT NULL,
    server     TEXT NOT NULL,
    paths      TEXT NOT NULL,
    helper     TEXT NOT NULL,
    address    TEXT NOT NULL,
    username   TEXT NOT NULL,
    expires    TEXT NOT NULL,
    created_at TEXT NOT NULL
) STRICT;
-- The ID of the access assigned to the project; empty means that the remote decides. A project of an older
-- database has none.
ALTER TABLE projects ADD COLUMN git_access TEXT NOT NULL DEFAULT '';

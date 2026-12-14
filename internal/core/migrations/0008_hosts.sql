-- The hosts qargus reaches over the protocol of its service: a name and a local address (a Unix socket path or
-- a loopback address with a port). The names are unique without regard to case.
CREATE TABLE hosts (
    name       TEXT NOT NULL PRIMARY KEY COLLATE NOCASE,
    address    TEXT NOT NULL,
    created_at TEXT NOT NULL
) STRICT;

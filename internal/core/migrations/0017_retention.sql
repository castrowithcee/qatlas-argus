-- Device settings of the clean-up of qargus' own data, stored like the test budget: only changed values, the
-- others keep their default. The names are logs and history (days kept); last_run is when the clean-up last
-- started, in seconds since 1970, so that processes without a service clean up at most once a day.
CREATE TABLE retention (
    name  TEXT PRIMARY KEY,
    value INTEGER NOT NULL
) STRICT;

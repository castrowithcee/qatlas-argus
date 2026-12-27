-- Which recipes a run started on this machine hands to a host, and the machines in the order they are tried: both
-- comma-separated, the order with names of hosts and ':local' for this machine. The one row is the setting of this
-- machine; a project deviates with its own columns, where NULL takes the value of the machine and '' is an empty one.
CREATE TABLE offload (patterns TEXT NOT NULL, hosts TEXT NOT NULL) STRICT;
INSERT INTO offload (patterns, hosts) VALUES ('', '');
ALTER TABLE projects ADD COLUMN offload_patterns TEXT;
ALTER TABLE projects ADD COLUMN offload_order TEXT;

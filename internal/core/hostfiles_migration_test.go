package core

import (
	"io/fs"
	"path/filepath"
	"testing"
)

// TestEntriesOfRunsOnHostsGetNoFiles keeps the runs on hosts of an older database, with no files known of them.
func TestEntriesOfRunsOnHostsGetNoFiles(t *testing.T) {
	names, err := fs.Glob(migrationFiles, "migrations/*_host_run_files.sql")
	if err != nil || len(names) != 1 {
		t.Fatalf("%v, %v", names, err)
	}
	s := openAfter(t, filepath.Base(names[0]), `INSERT INTO host_runs (id, host, address, instance, host_run, project_id, project, recipe, runner,
		args, commit_id, target_branch, target_commit, created_at, started_at, state, position, log_path)
		VALUES ('h', 'ci', '127.0.0.1:1', 'i', 'x', '', 'shop', 'check', 'just', '[]', '', '', '', '2026-01-01T00:00:00Z',
		'2026-01-01T00:00:00Z', 'passed', 0, '/x.log')`)
	var sum int
	if err := s.SQL().QueryRow(`SELECT host_files + host_bytes + host_removed + host_removed_bytes + files_fetched + files_omitted + files_gone
		FROM host_runs WHERE id = 'h'`).Scan(&sum); err != nil || sum != 0 {
		t.Fatal(sum, err)
	}
}

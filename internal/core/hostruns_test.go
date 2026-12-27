package core

import (
	"context"
	"io/fs"
	"path/filepath"
	"regexp"
	"testing"
)

// TestDatabaseBeforeHostRunsIsMigrated keeps the runs of an older database and gives it an ID that stays.
func TestDatabaseBeforeHostRunsIsMigrated(t *testing.T) {
	names, err := fs.Glob(migrationFiles, "migrations/*_host_runs.sql")
	if err != nil || len(names) != 1 {
		t.Fatalf("%v, %v", names, err)
	}
	s := openAfter(t, filepath.Base(names[0]), `INSERT INTO hosts (name, address, created_at) VALUES ('ci', '127.0.0.1:1234', '2026-01-01T00:00:00Z');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path) VALUES ('r', 'p', 'check', 'just', '2026-01-01T00:00:00Z', 'passed', '/x.log')`)
	var state string
	var onHosts int
	if err := s.SQL().QueryRow(`SELECT state, (SELECT count(*) FROM host_runs) FROM runs WHERE id = 'r'`).Scan(&state, &onHosts); err != nil || state != "passed" || onHosts != 0 {
		t.Fatalf("%s, %d, %v", state, onHosts, err)
	}
	id, err := s.Instance(context.Background())
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id) {
		t.Fatalf("instance %q, %v", id, err)
	}
	again, err := OpenStoreAt(s.Dir())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if same, err := again.Instance(context.Background()); err != nil || same != id {
		t.Fatalf("instance %q, then %q, %v", id, same, err)
	}
}

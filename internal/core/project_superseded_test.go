package core

import (
	"context"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

// TestDatabaseBeforeSupersededRunsIsMigrated opens a database in the state of migration 0012 with a project and
// an automatic run and checks that the run has no ref, so no new run replaces it, and that the project does not
// cancel running runs.
func TestDatabaseBeforeSupersededRunsIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		b, err := fs.ReadFile(migrationFiles, name)
		if err != nil {
			t.Fatal(err)
		}
		if base := filepath.Base(name); base < "0013" {
			old[base] = &fstest.MapFile{Data: b}
		}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at, watch_rules) VALUES
		('a', 'demo', '/x', '2026-01-01T00:00:00Z', '[{"branches":"main","tags":"","recipe":"check"}]');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id, origin)
		VALUES ('r', 'a', 'check', 'just', '2026-01-01T00:00:00Z', 'queued', '/x.log', 'abc', 'poll')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	p, err := s.FindProject(context.Background(), "demo")
	if err != nil || !p.Watch.On() || p.Watch.CancelRunning {
		t.Fatalf("project %+v, err %v", p, err)
	}
	var noRef, noReason bool
	if err := s.SQL().QueryRow("SELECT ref IS NULL, cancel_reason IS NULL FROM runs WHERE id = 'r'").Scan(&noRef, &noReason); err != nil || !noRef || !noReason {
		t.Fatalf("no ref %v, no reason %v, err %v", noRef, noReason, err)
	}
}

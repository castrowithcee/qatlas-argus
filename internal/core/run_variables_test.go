package core

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

// TestDatabaseBeforeRunVariablesIsMigrated opens a database from before the variables of a run with one run and checks
// that the run stays and has none.
func TestDatabaseBeforeRunVariablesIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, name := range names {
		if filepath.Base(name)[4:] == "_run_variables.sql" {
			break
		}
		b, err := fs.ReadFile(migrationFiles, name)
		if err != nil {
			t.Fatal(err)
		}
		old[filepath.Base(name)] = &fstest.MapFile{Data: b}
	}
	if len(old) == len(names) {
		t.Fatal("no migration adds the variables")
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES ('r', 'a', 'check', 'just', '2026-01-01T00:00:00Z', 'passed', '/x.log')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	var recipe, variables string
	if err := s.SQL().QueryRow("SELECT recipe, variables FROM runs WHERE id = 'r'").Scan(&recipe, &variables); err != nil || recipe != "check" || variables != "[]" {
		t.Fatalf("recipe %q, variables %q, err %v", recipe, variables, err)
	}
}

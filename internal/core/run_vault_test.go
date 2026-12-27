package core

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

// TestDatabaseBeforeRunVaultIsMigrated opens a database from before runs got values of the vault with one run and checks
// that the run stays and has neither variables nor a watched ref.
func TestDatabaseBeforeRunVaultIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, name := range names {
		if filepath.Base(name)[4:] == "_run_vault.sql" {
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
	var recipe, variables, ref string
	if err := s.SQL().QueryRow("SELECT recipe, variables, watched_ref FROM runs WHERE id = 'r'").Scan(&recipe, &variables, &ref); err != nil || recipe != "check" || variables != "[]" || ref != "" {
		t.Fatalf("recipe %q, variables %q, ref %q, err %v", recipe, variables, ref, err)
	}
}

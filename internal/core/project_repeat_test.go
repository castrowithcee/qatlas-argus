package core

import (
	"context"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

// openAfter opens a database that has only the migrations before the named one and took the statements then.
func openAfter(t *testing.T, before, statements string) *Store {
	t.Helper()
	dir := useTempDir(t)
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, name := range names {
		b, err := fs.ReadFile(migrationFiles, name)
		if err != nil {
			t.Fatal(err)
		}
		if base := filepath.Base(name); base < before {
			old[base] = &fstest.MapFile{Data: b}
		}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(statements)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestDatabaseBeforeRepeatsIsMigrated(t *testing.T) {
	s := openAfter(t, "0020", `INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', '2026-01-01T00:00:00Z');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id)
		VALUES ('r', 'a', 'check', 'just', '2026-01-01T00:00:00Z', 'failed', '/x.log', 'abc')`)
	var of string
	var pending int
	if err := s.SQL().QueryRow("SELECT repeat_of, repeat_pending FROM runs WHERE id = 'r'").Scan(&of, &pending); err != nil || of != "" || pending != 0 {
		t.Fatalf("repeat of %q, pending %d, err %v", of, pending, err)
	}
	ctx := context.Background()
	want := func(on bool) {
		t.Helper()
		if p, err := s.FindProject(ctx, "demo"); err != nil || p.RepeatFailed != on {
			t.Fatalf("project %+v, want %v, err %v", p, on, err)
		}
	}
	want(false)
	if p, err := s.SetRepeatFailed(ctx, "demo", true); err != nil || !p.RepeatFailed {
		t.Fatalf("set %+v, err %v", p, err)
	}
	want(true)
	off := false
	if err := s.ChangeProject(ctx, "a", ProjectChange{RepeatFailed: &off}, func(Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	want(false)
}

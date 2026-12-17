package core

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func TestSetCleanupRecipeChecksNameAndRecipe(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	s := openTemp(t)
	ctx := context.Background()
	dir := mkProject(t, "shop")
	put(t, dir, "Makefile", "down:\n\t@echo down\n")
	p, err := s.AddProject(ctx, dir, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"-x", "a b", "missing"} {
		_, err := s.SetCleanupRecipe(ctx, p.Name, bad)
		var se *SettingError
		if !errors.Is(err, ErrInvalid) || !errors.As(err, &se) || se.Setting != SettingCleanupRecipe {
			t.Errorf("%q: err %v, want invalid setting cleanup_recipe", bad, err)
		}
	}
	if got, err := s.SetCleanupRecipe(ctx, p.Name, " down "); err != nil || got.CleanupRecipe != "down" {
		t.Fatalf("set: %+v, %v", got, err)
	}
	if got, _ := s.FindProject(ctx, p.Name); got.CleanupRecipe != "down" {
		t.Fatalf("stored: %+v", got)
	}
	empty := ""
	if err := s.ChangeProject(ctx, p.ID, ProjectChange{CleanupRecipe: &empty}, func(Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.FindProject(ctx, p.Name); got.CleanupRecipe != "" {
		t.Fatalf("cleared: %+v", got)
	}
}

// TestDatabaseBeforeCleanupRecipeTakesIt opens a database in the state before the cleanup recipe, with a project
// and a run.
func TestDatabaseBeforeCleanupRecipeTakesIt(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= "0016" {
			continue
		}
		b, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		old[e.Name()] = &fstest.MapFile{Data: b}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'old', '/a', '2026-01-01T00:00:00Z')`)
	if err == nil {
		_, err = db.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
			VALUES ('r1', 'a', 'test', 'make', '2026-01-02T03:04:05Z', 'lost', '/x.log')`)
	}
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if p, err := s.FindProject(context.Background(), "old"); err != nil || p.CleanupRecipe != "" {
		t.Fatalf("old project: %+v, %v", p, err)
	}
	var pending string
	if err := s.SQL().QueryRow(`SELECT cleanup_pending FROM runs WHERE id = 'r1'`).Scan(&pending); err != nil || pending != "" {
		t.Fatalf("old run: pending %q, %v", pending, err)
	}
}

package core

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func TestSetPortsValidatesAndClears(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	p, err := s.AddProject(ctx, mkProject(t, "shop"), "")
	if err != nil || p.Ports != 0 {
		t.Fatalf("new project: %+v, %v", p, err)
	}
	for _, bad := range []int{-1, MaxPorts + 1} {
		_, err := s.SetPorts(ctx, p.Name, bad)
		var se *SettingError
		if !errors.Is(err, ErrInvalid) || !errors.As(err, &se) || se.Setting != SettingPorts {
			t.Errorf("%d: err %v, want invalid setting ports", bad, err)
		}
	}
	for _, n := range []int{MaxPorts, 2, 0} {
		if got, err := s.SetPorts(ctx, p.Name, n); err != nil || got.Ports != n {
			t.Fatalf("%d: %+v, %v", n, got, err)
		}
		if got, err := s.FindProject(ctx, p.Name); err != nil || got.Ports != n {
			t.Fatalf("%d stored: %+v, %v", n, got, err)
		}
	}
	n := 3
	if err := s.ChangeProject(ctx, p.ID, ProjectChange{Ports: &n}, func(Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.FindProject(ctx, p.Name); got.Ports != 3 {
		t.Fatalf("changed with the others: %+v", got)
	}
}

// TestDatabaseOfMigration0012TakesPorts opens a database in the state before the ports.
func TestDatabaseOfMigration0012TakesPorts(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= "0013" {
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
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if p, err := s.FindProject(context.Background(), "old"); err != nil || p.Ports != 0 {
		t.Fatalf("old project: %+v, %v", p, err)
	}
	if p, err := s.SetPorts(context.Background(), "old", 4); err != nil || p.Ports != 4 {
		t.Fatalf("set: %+v, %v", p, err)
	}
}

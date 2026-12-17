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

func TestSetStatusCommandValidatesAndClears(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	p, err := s.AddProject(ctx, mkProject(t, "shop"), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"-x", "a\nb", "a\x00b", "tab\tb", "a\tb"} {
		if _, err := s.SetStatusCommand(ctx, p.Name, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: err %v, want invalid", bad, err)
		}
	}
	for _, good := range []string{"report-status", "/opt/tools/report", `C:\tools\report.cmd`, `C:\Program Files\tools\report.exe`} {
		if got, err := s.SetStatusCommand(ctx, p.Name, good); err != nil || got.StatusCommand != good {
			t.Fatalf("%q: %v, %v", good, got, err)
		}
	}
	if got, err := s.FindProject(ctx, p.Name); err != nil || got.StatusCommand != `C:\Program Files\tools\report.exe` {
		t.Fatalf("stored %v, %v", got, err)
	}
	if got, err := s.SetStatusCommand(ctx, p.Name, " "); err != nil || got.StatusCommand != "" {
		t.Fatalf("clear: %v, %v", got, err)
	}
	if _, err := s.SetStatusCommand(ctx, "nope", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

// TestDatabaseOfMigration0008TakesTheStatusCommand opens a database in the state before the status command.
func TestDatabaseOfMigration0008TakesTheStatusCommand(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= "0009" {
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
	if _, err := db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p1', 'shop', '/srv/shop', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if ps, err := s.Projects(ctx); err != nil || len(ps) != 1 || ps[0].StatusCommand != "" {
		t.Fatalf("projects %v, %v", ps, err)
	}
	if p, err := s.SetStatusCommand(ctx, "shop", "report"); err != nil || p.StatusCommand != "report" {
		t.Fatalf("set %v, %v", p, err)
	}
}

// TestDatabaseBeforeStatusQueuedKeepsTheStatusCommand opens a database in the state of migration 0012 with a
// project that has a status command: it takes the setting for the queued state, off.
func TestDatabaseBeforeStatusQueuedKeepsTheStatusCommand(t *testing.T) {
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
	if _, err := db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at, status_command) VALUES ('p1', 'shop', '/srv/shop', '2026-01-01T00:00:00Z', 'report')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if p, err := s.FindProject(ctx, "shop"); err != nil || p.StatusCommand != "report" || p.StatusQueued {
		t.Fatalf("project %+v, %v", p, err)
	}
	if p, err := s.SetStatusQueued(ctx, "shop", true); err != nil || !p.StatusQueued {
		t.Fatalf("set %+v, %v", p, err)
	}
	if p, _ := s.FindProject(ctx, "shop"); !p.StatusQueued || p.StatusCommand != "report" {
		t.Fatalf("stored %+v", p)
	}
}

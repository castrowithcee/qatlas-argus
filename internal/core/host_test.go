package core

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func TestHostsAddListFindRemove(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	sock := filepath.Join(t.TempDir(), "a.sock")
	if _, err := s.AddHost(ctx, "ci", sock); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddHost(ctx, "Build-2", "LocalHost:8080"); err != nil {
		t.Fatal(err)
	}
	all, err := s.Hosts(ctx)
	if err != nil || len(all) != 2 || all[0].Name != "Build-2" || all[0].Address != "localhost:8080" || all[1].Address != sock {
		t.Fatalf("hosts %+v, %v", all, err)
	}
	if h, err := s.FindHost(ctx, "BUILD-2"); err != nil || h.Name != "Build-2" {
		t.Fatalf("find: %+v, %v", h, err)
	}
	if _, err := s.AddHost(ctx, "CI", sock); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, _, err := s.RemoveHost(ctx, "ci"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindHost(ctx, "ci"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("find removed: %v", err)
	}
	if _, _, err := s.RemoveHost(ctx, "ci"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("remove unknown: %v", err)
	}
}

func TestHostAddressAndNameAreChecked(t *testing.T) {
	s := openTemp(t)
	sock := filepath.Join(t.TempDir(), "a.sock")
	for _, addr := range []string{"192.0.2.1:1234", "example.invalid:80", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:99999",
		"127.0.0.2:80", "[::2]:80", "localhost:http", "http://localhost:80", "rel/a.sock", "", "0.0.0.0:80"} {
		if _, err := s.AddHost(context.Background(), "h", addr); !errors.Is(err, ErrInvalid) {
			t.Errorf("address %q: err %v, want invalid", addr, err)
		}
	}
	for _, addr := range []string{"127.0.0.1:1234", "[::1]:1234", "localhost:1234", sock} {
		if _, _, err := HostNetwork(addr); err != nil {
			t.Errorf("address %q: %v", addr, err)
		}
	}
	for _, name := range []string{"", "-ci", ".ci", "a b", "a/b", strings.Repeat("a", 64), "ä"} {
		if _, err := s.AddHost(context.Background(), name, sock); !errors.Is(err, ErrInvalid) {
			t.Errorf("name %q: err %v, want invalid", name, err)
		}
	}
}

// TestDatabaseOfMigration0007TakesTheHostsTable opens a database in the state before the hosts table, with data,
// and expects the current schema to take it over.
func TestDatabaseOfMigration0007TakesTheHostsTable(t *testing.T) {
	dir := useTempDir(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= "0008" {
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
	if ps, err := s.Projects(ctx); err != nil || len(ps) != 1 {
		t.Fatalf("projects %v, %v", ps, err)
	}
	if _, err := s.AddHost(ctx, "ci", "127.0.0.1:1234"); err != nil {
		t.Fatal(err)
	}
}

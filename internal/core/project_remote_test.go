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

// TestDatabaseBeforeRunCommitIsMigrated opens a database as the release before commits wrote it, with a project
// and a run, and checks that both stay with an empty remote and an empty commit.
func TestDatabaseBeforeRunCommitIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	for _, name := range []string{"0001_projects.sql", "0002_code_history.sql", "0003_runs.sql", "0004_queue.sql",
		"0005_results.sql", "0006_code_limits.sql"} {
		b, err := fs.ReadFile(migrationFiles, "migrations/"+name)
		if err != nil {
			t.Fatal(err)
		}
		old[name] = &fstest.MapFile{Data: b}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', '2026-01-01T00:00:00Z');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES ('r', 'a', 'check', 'just', '2026-01-01T00:00:00Z', 'passed', '/x.log')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	p, err := s.FindProject(context.Background(), "demo")
	if err != nil || p.Remote != "" || p.RemoteName() != DefaultRemote {
		t.Fatalf("project %+v, err %v", p, err)
	}
	var commit string
	if err := s.SQL().QueryRow("SELECT commit_id FROM runs WHERE id = 'r'").Scan(&commit); err != nil || commit != "" {
		t.Fatalf("commit %q, err %v", commit, err)
	}
}

func TestSetRemote(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	if _, err := s.AddProject(ctx, mkProject(t, "shop"), ""); err != nil {
		t.Fatal(err)
	}
	p, err := s.SetRemote(ctx, "SHOP", " upstream ")
	if err != nil || p.Remote != "upstream" || p.RemoteName() != "upstream" {
		t.Fatalf("set: %+v, %v", p, err)
	}
	if got, _ := s.FindProject(ctx, "shop"); got.Remote != "upstream" {
		t.Fatalf("stored %q", got.Remote)
	}
	for _, bad := range []string{"-x", "a..b", "a b"} {
		if _, err := s.SetRemote(ctx, "shop", bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("remote %q: %v", bad, err)
		}
	}
	if _, err := s.SetRemote(ctx, "nope", "origin"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown project: %v", err)
	}
	if p, err = s.SetRemote(ctx, "shop", ""); err != nil || p.RemoteName() != DefaultRemote {
		t.Fatalf("clear: %+v, %v", p, err)
	}
}

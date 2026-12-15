package core

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func sp(s string) *string { return &s }
func ip(i int) *int       { return &i }

// TestDatabaseBeforeWatchIsMigrated opens a database in the state of migration 0009 with a project and a run
// and checks that the project is not watched, polls every 60 seconds, and that the run is manual
// with unknown arguments.
func TestDatabaseBeforeWatchIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	for _, name := range []string{"0001_projects.sql", "0002_code_history.sql", "0003_runs.sql", "0004_queue.sql",
		"0005_results.sql", "0006_code_limits.sql", "0007_run_commit.sql", "0008_hosts.sql", "0009_status_command.sql"} {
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
	if err != nil || p.Watch.On() || p.Watch.Interval != DefaultWatchInterval || p.Watch.Error != "" {
		t.Fatalf("project %+v, err %v", p, err)
	}
	var origin string
	var unknown bool
	if err := s.SQL().QueryRow("SELECT origin, args IS NULL FROM runs WHERE id = 'r'").Scan(&origin, &unknown); err != nil || origin != "manual" || !unknown {
		t.Fatalf("origin %q, unknown arguments %v, err %v", origin, unknown, err)
	}
}

func TestSetWatch(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	if _, err := s.AddProject(ctx, mkProject(t, "shop"), ""); err != nil {
		t.Fatal(err)
	}
	p, err := s.SetWatch(ctx, "SHOP", WatchChange{Branches: sp("main, release/*"), Tags: sp("v*"), Recipe: sp("check"), Interval: ip(30)})
	if err != nil || !p.Watch.On() || p.Watch.Interval != 30 || !reflect.DeepEqual(p.Watch.Branches, []string{"main", "release/*"}) {
		t.Fatalf("set: %+v, %v", p.Watch, err)
	}
	if got, _ := s.FindProject(ctx, "shop"); !reflect.DeepEqual(got.Watch, p.Watch) {
		t.Fatalf("stored %+v, want %+v", got.Watch, p.Watch)
	}
	p, err = s.SetWatch(ctx, "shop", WatchChange{Branches: sp(""), Tags: sp("")})
	if err != nil || p.Watch.On() || len(p.Watch.Branches)+len(p.Watch.Tags) != 0 || p.Watch.Recipe != "check" {
		t.Fatalf("off: %+v, %v", p.Watch, err)
	}
}

func TestSetWatchRefuses(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	if _, err := s.AddProject(ctx, mkProject(t, "shop"), ""); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]WatchChange{
		"interval 29":   {Interval: ip(29)},
		"interval 0":    {Interval: ip(0)},
		"no recipe":     {Branches: sp("main")},
		"dash pattern":  {Branches: sp("-x"), Recipe: sp("check")},
		"control":       {Tags: sp("v\x01*"), Recipe: sp("check")},
		"dotdot":        {Tags: sp("a..b"), Recipe: sp("check")},
		"recipe dash":   {Recipe: sp("-check")},
		"recipe spaces": {Recipe: sp("a b")},
	} {
		if _, err := s.SetWatch(ctx, "shop", c); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err %v", name, err)
		}
	}
	if p, _ := s.FindProject(ctx, "shop"); p.Watch.Interval != DefaultWatchInterval || p.Watch.Recipe != "" {
		t.Fatalf("a refused change was stored: %+v", p.Watch)
	}
}

func TestWatchesRef(t *testing.T) {
	w := Watch{Branches: []string{"main", "release/*"}, Tags: []string{"v*"}}
	for ref, want := range map[string]bool{
		"refs/heads/main": true, "refs/heads/release/1.x": true, "refs/heads/mainx": false, "refs/heads/v1": false,
		"refs/tags/v1.0": true, "refs/tags/main": false, "refs/pull/1/head": false, "main": false,
	} {
		if got := w.WatchesRef(ref); got != want {
			t.Errorf("%s: %v", ref, got)
		}
	}
}

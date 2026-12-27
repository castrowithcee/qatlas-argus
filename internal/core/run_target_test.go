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

// TestDatabaseBeforeTargetsIsMigrated opens a database in the state of migration 0018 with a rule and a run on a
// commit and expects both to stay as they were, without a target.
func TestDatabaseBeforeTargetsIsMigrated(t *testing.T) {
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
		if base := filepath.Base(name); base < "0019" {
			old[base] = &fstest.MapFile{Data: b}
		}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at, watch_rules) VALUES
		('a', 'demo', '/x', '2026-01-01T00:00:00Z', '[{"branches":"main","tags":"","recipe":"check"}]');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id)
		VALUES ('r', 'a', 'check', 'just', '2026-01-01T00:00:00Z', 'passed', '/x.log', 'abc')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	p, err := s.FindProject(context.Background(), "demo")
	if err != nil || !reflect.DeepEqual(p.Watch.Rules, []WatchRule{{Branches: []string{"main"}, Recipe: "check"}}) {
		t.Fatalf("rules %+v, err %v", p.Watch.Rules, err)
	}
	var commit, branch, target string
	if err := s.SQL().QueryRow("SELECT commit_id, target_branch, target_commit FROM runs WHERE id = 'r'").Scan(&commit, &branch, &target); err != nil ||
		commit != "abc" || branch+target != "" {
		t.Fatalf("commit %q, target %q at %q, err %v", commit, branch, target, err)
	}
}

func TestWatchRuleKeepsItsTarget(t *testing.T) {
	ctx := context.Background()
	s, p := watchedProject(t)
	set := func(c WatchChange) (WatchRule, error) {
		got, err := s.SetWatch(ctx, "shop", c)
		if err != nil {
			return WatchRule{}, err
		}
		if stored, err := s.FindProject(ctx, "shop"); err != nil || !reflect.DeepEqual(stored.Watch, got.Watch) {
			t.Fatalf("stored %+v, want %+v, err %v", stored.Watch, got.Watch, err)
		}
		return got.Watch.Rules[0], nil
	}
	rule := WatchRule{Branches: p.Watch.Rules[0].Branches, Tags: p.Watch.Rules[0].Tags, Recipe: "check", Target: "main"}
	if r, err := set(WatchChange{Rules: &[]WatchRule{rule}}); err != nil || r.Target != "main" {
		t.Fatalf("set: %+v, err %v", r, err)
	}
	if seeded, seen := seenRefs(t, s, p.ID); seeded != 1 || seen != 1 {
		t.Errorf("a target made the query note the refs again: seeded %d, seen %d", seeded, seen)
	}
	if r, err := set(WatchChange{Recipe: sp("all")}); err != nil || r.Target != "main" || r.Recipe != "all" {
		t.Fatalf("another recipe: %+v, err %v", r, err)
	}
	for _, bad := range []string{"--all", "a b", "main*", "a..b"} {
		rule.Target = bad
		var refused *SettingError
		if _, err := set(WatchChange{Rules: &[]WatchRule{rule}}); !errors.Is(err, ErrInvalid) || !errors.As(err, &refused) || refused.Setting != SettingWatchTarget {
			t.Errorf("target %q: %v", bad, err)
		}
	}
}

func TestTargetFor(t *testing.T) {
	r := WatchRule{Target: "main"}
	for ref, want := range map[string]string{"refs/heads/task/1": "main", "refs/heads/main": "", "refs/tags/v1": "", "refs/tags/main": ""} {
		if got := r.TargetFor(ref); got != want {
			t.Errorf("%s: %q, want %q", ref, got, want)
		}
	}
}

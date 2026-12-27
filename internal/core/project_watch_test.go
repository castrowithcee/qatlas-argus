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
	if err != nil || !p.Watch.On() || p.Watch.Interval != 30 ||
		!reflect.DeepEqual(p.Watch.Rules, []WatchRule{{[]string{"main", "release/*"}, []string{"v*"}, "check", ""}}) {
		t.Fatalf("set: %+v, %v", p.Watch, err)
	}
	if got, _ := s.FindProject(ctx, "shop"); !reflect.DeepEqual(got.Watch, p.Watch) {
		t.Fatalf("stored %+v, want %+v", got.Watch, p.Watch)
	}
	p, err = s.SetWatch(ctx, "shop", WatchChange{Branches: sp(""), Tags: sp("")})
	if err != nil || p.Watch.On() || !reflect.DeepEqual(p.Watch.Rules, []WatchRule{{Recipe: "check"}}) {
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
	if p, _ := s.FindProject(ctx, "shop"); p.Watch.Interval != DefaultWatchInterval || len(p.Watch.Rules) != 0 {
		t.Fatalf("a refused change was stored: %+v", p.Watch)
	}
}

func TestRuleForRef(t *testing.T) {
	w := Watch{Rules: []WatchRule{{Branches: []string{"main", "release/*"}, Tags: []string{"v*"}}}}
	for ref, want := range map[string]bool{
		"refs/heads/main": true, "refs/heads/release/1.x": true, "refs/heads/mainx": false, "refs/heads/v1": false,
		"refs/tags/v1.0": true, "refs/tags/main": false, "refs/pull/1/head": false, "main": false,
	} {
		if _, got := w.RuleFor(ref); got != want {
			t.Errorf("%s: %v", ref, got)
		}
	}
}

func TestTheFirstMatchingRuleCounts(t *testing.T) {
	w := Watch{Rules: []WatchRule{{Recipe: "none"}, {Branches: []string{"task/*"}, Recipe: "fast"}, {Branches: []string{"*"}, Tags: []string{"v*"}, Recipe: "full"}}}
	for ref, want := range map[string]string{"refs/heads/task/1": "fast", "refs/heads/main": "full", "refs/tags/v1": "full", "refs/tags/task/1": ""} {
		if r, _ := w.RuleFor(ref); r.Recipe != want {
			t.Errorf("%s: %q, want %q", ref, r.Recipe, want)
		}
	}
}

// TestOldWatchSettingBecomesOneRule opens a database in the state of migration 0011, the one before the rules.
func TestOldWatchSettingBecomesOneRule(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		b, err := fs.ReadFile(migrationFiles, name)
		if err != nil {
			t.Fatal(err)
		}
		if base := filepath.Base(name); base < "0012" {
			old[base] = &fstest.MapFile{Data: b}
		}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at, watch_branches, watch_tags, watch_recipe, watch_interval, watch_seeded) VALUES
		('a', 'on', '/a', '2026-01-01T00:00:00Z', 'main,release/*', 'v*', 'check', 45, 1),
		('b', 'off', '/b', '2026-01-01T00:00:00Z', '', '', 'check', 60, 0),
		('c', 'never', '/c', '2026-01-01T00:00:00Z', '', '', '', 60, 0);
		INSERT INTO watch_seen (project_id, ref, commit_id) VALUES ('a', 'refs/heads/main', 'a1')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	for name, want := range map[string]Watch{
		"on":    {Rules: []WatchRule{{[]string{"main", "release/*"}, []string{"v*"}, "check", ""}}, Interval: 45},
		"off":   {Rules: []WatchRule{{Recipe: "check"}}, Interval: 60},
		"never": {Interval: 60},
	} {
		if p, err := s.FindProject(context.Background(), name); err != nil || !reflect.DeepEqual(p.Watch, want) {
			t.Errorf("%s: %+v, want %+v, err %v", name, p.Watch, want, err)
		}
	}
	if seeded, seen := seenRefs(t, s, "a"); seeded != 1 || seen != 1 {
		t.Errorf("the noted refs are gone: seeded %d, seen %d", seeded, seen)
	}
}

func TestSetWatchRules(t *testing.T) {
	ctx := context.Background()
	s, p := watchedProject(t)
	set := func(rules ...WatchRule) error {
		_, err := s.SetWatch(ctx, "shop", WatchChange{Rules: &rules})
		return err
	}
	kept := func() bool { seeded, seen := seenRefs(t, s, p.ID); return seeded == 1 && seen == 1 }
	main, task := WatchRule{Branches: []string{"main"}, Recipe: "full"}, WatchRule{Branches: []string{"task/*"}, Recipe: "fast"}
	if err := set(main); err != nil || !kept() {
		t.Fatalf("another recipe: err %v, refs kept %v", err, kept())
	}
	if err := set(task, main); err != nil || kept() {
		t.Fatalf("a new pattern: err %v, refs kept %v", err, kept())
	}
	if err := s.seed(ctx, p, map[string]string{"refs/heads/main": "a1"}); err != nil {
		t.Fatal(err)
	}
	if err := set(main, task); err != nil || !kept() {
		t.Fatalf("another order: err %v, refs kept %v", err, kept())
	}
	refuseRules(t, s, main)
	got, err := s.FindProject(ctx, "shop")
	if err != nil || !reflect.DeepEqual(got.Watch.Rules, []WatchRule{main, task}) {
		t.Fatalf("stored %+v, err %v", got.Watch, err)
	}
	if err := set(); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.FindProject(ctx, "shop"); got.Watch.On() || len(got.Watch.Rules) != 0 {
		t.Fatalf("no rules: %+v", got.Watch)
	}
}

// refuseRules tries changes that shop, which has several rules, must refuse.
func refuseRules(t *testing.T, s *Store, main WatchRule) {
	t.Helper()
	ctx := context.Background()
	set := func(second WatchRule) error {
		_, err := s.SetWatch(ctx, "shop", WatchChange{Rules: &[]WatchRule{main, second}})
		return err
	}
	if _, err := s.SetWatch(ctx, "shop", WatchChange{Recipe: sp("all")}); !errors.Is(err, ErrWatchSeveral) {
		t.Fatalf("the options of one rule on two: %v", err)
	}
	if _, err := s.SetWatch(ctx, "shop", WatchChange{Rules: &[]WatchRule{main}, Recipe: sp("all")}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("both kinds of options: %v", err)
	}
	var refused *SettingError
	if err := set(WatchRule{Recipe: "all"}); !errors.Is(err, ErrWatchPattern) || !errors.As(err, &refused) || refused.Rule != 1 {
		t.Fatalf("a second rule without a pattern: %v", err)
	}
	if err := set(WatchRule{Tags: []string{"v*"}}); !errors.Is(err, ErrWatchRecipe) {
		t.Fatalf("a second rule without a recipe: %v", err)
	}
}

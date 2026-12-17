package retention

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// cache makes the cache of the project with a file in it, last used days ago.
func (f *fixture) cache(id string, days int) string {
	f.t.Helper()
	p := f.path("cache", id, "f")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("0123456789"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.exec(`INSERT INTO cache_use (project_id, used_at) VALUES (?, ?)`, id, day(days).Unix())
	return filepath.Dir(p)
}

func TestCacheWithoutUseForThePeriodAndCacheOfARemovedProjectAreDeleted(t *testing.T) {
	f := newFixture(t)
	f.exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p2', 'blog', ?, '2026-01-01T00:00:00Z')`, t.TempDir())
	old, fresh, gone := f.cache("p1", 31), f.cache("p2", 29), f.cache("p9", 1)
	res := f.clean()
	if f.has(old) || !f.has(fresh) || f.has(gone) {
		t.Fatalf("old stays %v, fresh stays %v, removed project stays %v", f.has(old), f.has(fresh), f.has(gone))
	}
	if res.Deleted[KindCaches] != 2 || res.Bytes != 20 || f.rows("cache_use", "1") != 1 {
		t.Fatalf("result %+v", res)
	}
	if _, err := Set(context.Background(), f.s, map[string]string{SettingCache: "10"}); err != nil {
		t.Fatal(err)
	}
	f.age(fresh, 29)
	f.exec(`UPDATE cache_use SET used_at = ? WHERE project_id = 'p2'`, day(11).Unix())
	f.clean()
	if f.has(fresh) {
		t.Fatal("the changed period is not used")
	}
}

func TestCacheOfAProjectWithAWaitingOrRunningRunStays(t *testing.T) {
	f := newFixture(t)
	old := f.cache("p1", 100)
	gone := f.cache("p9", 100)
	f.run("r1", "test", "", "queued", 1)
	f.hold("r1")
	f.exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path) VALUES ('r9', 'p9', 't', 'make', ?, 'running', ?)`,
		day(1).Format("2006-01-02T15:04:05Z"), f.path("logs", "r9.log"))
	f.hold("r9")
	f.clean()
	if !f.has(old) || !f.has(gone) {
		t.Fatal("a cache of a project with a waiting or running run was deleted")
	}
}

func TestClearCacheEmptiesOnlyTheNamedProjectAndRefusesWhileBusy(t *testing.T) {
	f := newFixture(t)
	f.exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p2', 'blog', ?, '2026-01-01T00:00:00Z')`, t.TempDir())
	mine, other := f.cache("p1", 1), f.cache("p2", 1)
	// A link inside the cache is removed itself; its target outside stays.
	target := t.TempDir()
	if err := os.WriteFile(filepath.Join(target, "keep"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(mine, "link")); err != nil {
		t.Skip("links are not available:", err)
	}
	f.run("r1", "test", "", "running", 1)
	f.hold("r1")
	if _, err := ClearCache(context.Background(), f.s, "shop"); !errors.Is(err, core.ErrInvalid) || !f.has(filepath.Join(mine, "f")) {
		t.Fatalf("a busy project: %v", err)
	}
	f.exec(`UPDATE runs SET state = 'passed' WHERE id = 'r1'`)
	res, err := ClearCache(context.Background(), f.s, "shop")
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(mine)
	if len(entries) != 0 || !f.has(mine) || !f.has(filepath.Join(other, "f")) || !f.has(filepath.Join(target, "keep")) {
		t.Fatalf("left in the cache: %v", entries)
	}
	if res.Deleted[KindCaches] != 1 {
		t.Fatalf("result %+v", res)
	}
	if _, err := ClearCache(context.Background(), f.s, "nothing"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("an unknown project: %v", err)
	}
}

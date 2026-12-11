package code

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// repo is a store with the invented project "shop", a Git repository with one commit.
func repo(t *testing.T) (*core.Store, core.Project) {
	t.Helper()
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	dir := t.TempDir()
	testgit.Init(t, dir)
	testgit.Commit(t, dir, "first", map[string]string{"a.go": "// one\npackage a\n", "gone.txt": "x\ny\n", "same.txt": "s\n"})
	p, err := s.AddProject(context.Background(), dir, "shop")
	if err != nil {
		t.Fatal(err)
	}
	return s, p
}

func TestRecordStoresOncePerCommit(t *testing.T) {
	s, p := repo(t)
	ctx := context.Background()
	r, err := Record(ctx, s, p)
	if err != nil || !r.New || r.Commit.Total.Files != 3 || r.Commit.Subject != "first" {
		t.Fatalf("first record: %+v, %v", r, err)
	}
	if r, err = Record(ctx, s, p); err != nil || r.New {
		t.Fatalf("second record stored again: %+v, %v", r, err)
	}
	h, err := History(ctx, s, p, 0)
	if err != nil || len(h) != 1 || h[0].Total.Lines != 5 {
		t.Fatalf("history %+v, %v", h, err)
	}
}

func TestRecordRefusesDirtyTreeAndNonRepository(t *testing.T) {
	s, p := repo(t)
	ctx := context.Background()
	for _, change := range []func(){
		func() { writeFile(t, p.Path, "a.go", "changed\n") },
		func() { writeFile(t, p.Path, "new.txt", "untracked\n") },
	} {
		change()
		if _, err := Record(ctx, s, p); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("dirty tree: %v", err)
		}
		testgit.Run(t, p.Path, "reset", "-q", "--hard")
		testgit.Run(t, p.Path, "clean", "-q", "-fd")
	}
	if h, _ := History(ctx, s, p, 0); len(h) != 0 {
		t.Fatalf("a refused record stored %d commits", len(h))
	}
	plain := core.Project{ID: "x", Path: t.TempDir()}
	if _, err := Record(ctx, s, plain); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("no repository: %v", err)
	}
}

func writeFile(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryOrderAndDiff(t *testing.T) {
	s, p := repo(t)
	ctx := context.Background()
	first, err := Record(ctx, s, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(p.Path, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	testgit.Commit(t, p.Path, "second", map[string]string{"a.go": "// one\n// two\npackage a\n\nfunc f() {}\n", "added.py": "# c\n"})
	second, err := Record(ctx, s, p)
	if err != nil {
		t.Fatal(err)
	}
	h, err := History(ctx, s, p, 1)
	if err != nil || len(h) != 1 || h[0].ID != second.Commit.ID {
		t.Fatalf("limit 1 history %+v, %v", h, err)
	}
	c, err := Diff(ctx, s, p, first.Commit.ID[:8], second.Commit.ID)
	if err != nil || len(c.Changes) != 3 {
		t.Fatalf("diff %+v, %v", c, err)
	}
	want := map[string]string{"a.go": StatusChanged, "added.py": StatusNew, "gone.txt": StatusRemoved}
	for _, ch := range c.Changes {
		if want[ch.Path] != ch.Status {
			t.Errorf("%s is %s, want %s", ch.Path, ch.Status, want[ch.Path])
		}
	}
	if d := c.Changes[0].Delta(); d.Lines != 3 || d.Comment != 1 || d.Code != 1 {
		t.Errorf("a.go delta %+v", d)
	}
	checkRefs(t, ctx, s, p, first.Commit.ID)
}

func checkRefs(t *testing.T, ctx context.Context, s *core.Store, p core.Project, recorded string) {
	t.Helper()
	for _, bad := range []string{"zz", "abc", "0000", recorded[:3]} {
		if _, err := Diff(ctx, s, p, bad, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if _, err := Diff(ctx, s, p, "0000", recorded); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("unrecorded commit: %v", err)
	}
}

func TestRemovingTheProjectDropsItsHistory(t *testing.T) {
	s, p := repo(t)
	ctx := context.Background()
	if _, err := Record(ctx, s, p); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RemoveProject(ctx, "shop"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.SQL().QueryRow(`SELECT (SELECT count(*) FROM code_commits) + (SELECT count(*) FROM code_files)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d rows left, %v", n, err)
	}
}

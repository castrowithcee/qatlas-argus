package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/projectpath"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	useTempDir(t)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func mkProject(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAddListFindRemove(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	dir := mkProject(t, "Shop")
	p, err := s.AddProject(ctx, dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Shop" || p.Path != projectpath.Canonical(dir) {
		t.Fatalf("got %+v", p)
	}
	list, err := s.Projects(ctx)
	if err != nil || len(list) != 1 || list[0].ID != p.ID {
		t.Fatalf("list %+v, err %v", list, err)
	}
	if got, err := s.FindProject(ctx, "shop"); err != nil || got.ID != p.ID {
		t.Fatalf("find %+v, err %v", got, err)
	}
	if _, err := s.RemoveProject(ctx, "shop"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindProject(ctx, "Shop"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if _, err := s.RemoveProject(ctx, "Shop"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestAddRejectsBadPaths(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	dir := mkProject(t, "p")
	put(t, dir, "file.txt", "x")
	for _, entry := range []string{"", filepath.Join(dir, "missing"), filepath.Join(dir, "file.txt")} {
		if _, err := s.AddProject(ctx, entry, ""); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: err = %v, want invalid", entry, err)
		}
	}
	for _, name := range []string{" ", "a/b", "a\nb"} {
		if _, err := s.AddProject(ctx, dir, name); !errors.Is(err, ErrInvalid) {
			t.Errorf("name %q: err = %v, want invalid", name, err)
		}
	}
}

func TestAddRejectsDuplicates(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	dir := mkProject(t, "one")
	if _, err := s.AddProject(ctx, dir, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProject(ctx, dir+string(filepath.Separator)+".", "other"); !errors.Is(err, ErrExists) {
		t.Fatalf("same path: err = %v, want exists", err)
	}
	if _, err := s.AddProject(ctx, mkProject(t, "two"), "ONE"); !errors.Is(err, ErrExists) {
		t.Fatalf("same name: err = %v, want exists", err)
	}
	if n := countProjects(t, s); n != 1 {
		t.Fatalf("projects = %d, want 1", n)
	}
}

func TestAddFollowsSymbolicLinks(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	dir := mkProject(t, "real")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skipf("no symbolic links: %v", err)
	}
	if _, err := s.AddProject(ctx, dir, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProject(ctx, link, "again"); !errors.Is(err, ErrExists) {
		t.Fatalf("err = %v, want exists", err)
	}
}

func TestSamePathCase(t *testing.T) {
	want := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
	if got := samePath("/a/Proj", "/a/proj"); got != want {
		t.Fatalf("samePath = %v, want %v", got, want)
	}
	if samePath("/a/p", "/a/q") {
		t.Fatal("different paths are the same")
	}
}

func TestRemoveLeavesFiles(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	dir := mkProject(t, "keep")
	put(t, dir, "src/main.go", "package main")
	if _, err := s.AddProject(ctx, dir, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RemoveProject(ctx, "keep"); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "src", "main.go")); err != nil || string(b) != "package main" {
		t.Fatalf("file lost: %q, %v", b, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("directory changed: %v", entries)
	}
}

func TestOverviewWithoutGitAndRunners(t *testing.T) {
	dir := mkProject(t, "plain")
	o := Project{Name: "plain", Path: dir}.Overview()
	if !o.Exists || o.Git != nil || len(o.Runners) != 0 {
		t.Fatalf("got %+v", o)
	}
	gone := Project{Name: "gone", Path: filepath.Join(dir, "gone")}.Overview()
	if gone.Exists || gone.Git != nil {
		t.Fatalf("got %+v", gone)
	}
}

func TestOverviewRunners(t *testing.T) {
	dir := mkProject(t, "r")
	put(t, dir, "Makefile", "")
	put(t, dir, ".justfile", "")
	if got := strings.Join((Project{Path: dir}).Overview().Runners, ","); got != "just,make" {
		t.Fatalf("runners = %q", got)
	}
	// A directory of that name is no task runner.
	dir = mkProject(t, "d")
	if err := os.Mkdir(filepath.Join(dir, "justfile"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := (Project{Path: dir}).Overview().Runners; len(got) != 0 {
		t.Fatalf("runners = %v", got)
	}
}

const sha = "0123456789abcdef0123456789abcdef01234567"

func TestOverviewGitStates(t *testing.T) {
	cases := []struct {
		name         string
		files        map[string]string
		branch, last string
		repo         bool
	}{
		{"loose ref", map[string]string{".git/HEAD": "ref: refs/heads/main\n", ".git/refs/heads/main": sha + "\n"}, "main", sha[:7], true},
		{"packed ref", map[string]string{".git/HEAD": "ref: refs/heads/dev\n", ".git/packed-refs": "# pack\n" + sha + " refs/heads/dev\n"}, "dev", sha[:7], true},
		{"unborn", map[string]string{".git/HEAD": "ref: refs/heads/main\n"}, "main", "", true},
		{"detached", map[string]string{".git/HEAD": sha + "\n"}, "", sha[:7], true},
		{"junk commit", map[string]string{".git/HEAD": "ref: refs/heads/x\n", ".git/refs/heads/x": "\x1b[31mred\n"}, "x", "", true},
		{"no head", map[string]string{".git/config": ""}, "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := mkProject(t, "g")
			for n, content := range c.files {
				put(t, dir, n, content)
			}
			g := Project{Path: dir}.Overview().Git
			if (g != nil) != c.repo {
				t.Fatalf("git = %+v", g)
			}
			if g != nil && (g.Branch != c.branch || g.Commit != c.last) {
				t.Fatalf("git = %+v", g)
			}
		})
	}
}

func TestOverviewLinkedWorktree(t *testing.T) {
	main := mkProject(t, "main")
	put(t, main, ".git/HEAD", "ref: refs/heads/main\n")
	put(t, main, ".git/refs/heads/feat", sha+"\n")
	put(t, main, ".git/worktrees/wt/HEAD", "ref: refs/heads/feat\n")
	put(t, main, ".git/worktrees/wt/commondir", "../..\n")
	wt := mkProject(t, "wt")
	put(t, wt, ".git", "gitdir: "+filepath.Join(main, ".git", "worktrees", "wt")+"\n")
	g := Project{Path: wt}.Overview().Git
	if g == nil || g.Branch != "feat" || g.Commit != sha[:7] {
		t.Fatalf("git = %+v", g)
	}
}

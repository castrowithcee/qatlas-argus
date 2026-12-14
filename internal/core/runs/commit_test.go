package runs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// commitSetup adds a project whose remote holds a branch commit that has its own Makefile and a file the
// project directory lacks. It returns the commit, a commit only a fork holds and the project directory.
func commitSetup(t *testing.T, s *core.Store) (branch, foreign, projectDir string) {
	t.Helper()
	work := t.TempDir()
	testgit.Init(t, work)
	testgit.Commit(t, work, "one", map[string]string{"Makefile": "show:\n\t@cat marker.txt\n\nred:\n\t@exit 3\n\nslow:\n\t@sleep 30\n", "marker.txt": "from-commit"})
	branch = testgit.Head(t, work)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testgit.Run(t, work, "init", "-q", "--bare", remote)
	testgit.Run(t, work, "push", "-q", remote, "main")
	testgit.Commit(t, work, "fork only", map[string]string{"x.txt": "x"})
	foreign = testgit.Head(t, work)
	projectDir = t.TempDir()
	testgit.Init(t, projectDir)
	testgit.Commit(t, projectDir, "own", map[string]string{"Makefile": "show:\n\t@echo project\n", "marker.txt": "from-project"})
	testgit.Run(t, projectDir, "remote", "add", "origin", "file:///"+strings.TrimLeft(filepath.ToSlash(remote), "/"))
	if _, err := s.AddProject(context.Background(), projectDir, "shop"); err != nil {
		t.Fatal(err)
	}
	return branch, foreign, projectDir
}

func workEntries(t *testing.T, s *core.Store) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(s.Dir(), "work"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestRunOfCommitRunsInOwnDirectoryAndRemovesIt(t *testing.T) {
	s := openStore(t)
	branch, _, projectDir := commitSetup(t, s)
	before := snapshotDir(t, projectDir)
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "show", Commit: strings.ToUpper(branch)})
	if err != nil {
		t.Fatal(err)
	}
	if dir := s.WorkDir(h.Run().ID); h.Run().Commit != branch || dir == projectDir {
		t.Fatalf("run %s", show(h.Run()))
	}
	r, err := h.Wait()
	if err != nil || r.State != Passed || r.Commit != branch {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	if log, _ := os.ReadFile(r.Log); !strings.Contains(string(log), "from-commit") {
		t.Fatalf("log %q", log)
	}
	if got := workEntries(t, s); len(got) != 0 {
		t.Fatalf("work directories left: %v", got)
	}
	if after := snapshotDir(t, projectDir); after != before {
		t.Fatalf("project changed:\n%s\nvs\n%s", before, after)
	}
	if got, err := Get(context.Background(), s, r.ID); err != nil || got.Commit != branch {
		t.Fatalf("read back %s, err %v", show(got), err)
	}
	mirror := s.MirrorDir(core.Project{ID: r.ProjectID})
	if left, _ := os.ReadDir(filepath.Join(mirror, "worktrees")); len(left) != 0 {
		t.Fatalf("worktree records left: %d", len(left))
	}
}

func snapshotDir(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil {
			b.WriteString(path + " " + info.ModTime().String() + "\n")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestRunWithoutCommitStaysInProjectDirectory(t *testing.T) {
	s := openStore(t)
	commitSetup(t, s)
	r, out := runToEnd(t, s, "show")
	if r.State != Passed || r.Commit != "" || !strings.Contains(out, "project") {
		t.Fatalf("run %s, output %q", show(r), out)
	}
}

func TestRunOfForeignCommitIsRefused(t *testing.T) {
	s := openStore(t)
	_, foreign, _ := commitSetup(t, s)
	_, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "show", Commit: foreign})
	if err == nil || !strings.Contains(err.Error(), "own repository") {
		t.Fatalf("err %v", err)
	}
	var n int
	if err := s.SQL().QueryRow(`SELECT count(*) FROM runs`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("runs %d, err %v", n, err)
	}
	if got := workEntries(t, s); len(got) != 0 {
		t.Fatalf("work directories left: %v", got)
	}
}

func TestCancelledRunOfCommitRemovesItsDirectory(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "slow", Commit: branch})
	if err != nil {
		t.Fatal(err)
	}
	<-h.Begun()
	if _, err := os.Stat(s.WorkDir(h.Run().ID)); err != nil {
		t.Fatal(err)
	}
	h.Cancel()
	if r, err := h.Wait(); err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	if got := workEntries(t, s); len(got) != 0 {
		t.Fatalf("work directories left: %v", got)
	}
}

func TestLostRunOfCommitIsCleanedUp(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	p, err := s.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	dir := s.WorkDir("gone")
	if err := s.Checkout(context.Background(), p, "", branch, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id)
		VALUES ('gone', ?, 'show', 'make', '2026-01-02T03:04:05Z', 'running', '/x.log', ?)`, p.ID, branch); err != nil {
		t.Fatal(err)
	}
	if r, err := Get(context.Background(), s, "gone"); err != nil || r.State != Lost || r.Commit != branch {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	testwait.Until(t, 10*time.Second, "the directory of the lost run to go", func() bool { _, err := os.Stat(dir); return err != nil })
	if left, _ := os.ReadDir(filepath.Join(s.MirrorDir(p), "worktrees")); len(left) != 0 {
		t.Fatalf("worktree records left: %d", len(left))
	}
}

func TestConcurrentRunsOfOneProject(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	var hs []*Handle
	for i := 0; i < 3; i++ {
		h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "show", Commit: branch})
		if err != nil {
			t.Fatal(err)
		}
		hs = append(hs, h)
	}
	for _, h := range hs {
		if r, err := h.Wait(); err != nil || r.State != Passed {
			t.Fatalf("run %s, err %v", show(r), err)
		}
	}
	if got := workEntries(t, s); len(got) != 0 {
		t.Fatalf("work directories left: %v", got)
	}
}

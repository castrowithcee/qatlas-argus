package runs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

type targetRepo struct {
	*pollRepo
	// main and side pass on their own and fail together; clash does not merge with main.
	main, side, clash string
}

// targetSetup is pollSetup with the branches side and clash beside main and a recipe "show" that fails once the
// work of main and of side are both there. "slow" runs until it is cancelled.
func targetSetup(t *testing.T) *targetRepo {
	t.Helper()
	r := &targetRepo{pollRepo: pollSetup(t)}
	commit := func(files map[string]string) string {
		testgit.Commit(t, r.work, "work", files)
		return testgit.Head(t, r.work)
	}
	commit(map[string]string{"both.txt": "0\n", "Makefile": "show:\n\t@test ! -f main.txt || test ! -f side.txt\n\nslow:\n\t@sleep 30\n"})
	testgit.Run(t, r.work, "checkout", "-q", "-b", "side")
	r.side = commit(map[string]string{"side.txt": "s"})
	testgit.Run(t, r.work, "checkout", "-q", "-b", "clash", "main")
	r.clash = commit(map[string]string{"both.txt": "c\n"})
	testgit.Run(t, r.work, "checkout", "-q", "main")
	r.main = commit(map[string]string{"main.txt": "m", "both.txt": "m\n"})
	r.push(t, "main", "side", "clash")
	return r
}

func (r *targetRepo) run(t *testing.T, req Request) Run {
	t.Helper()
	req.Project, req.Recipe = "shop", "show"
	h, err := Start(context.Background(), r.s, req)
	if err != nil {
		t.Fatal(err)
	}
	run, err := h.Wait()
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func TestCommitThatBreaksWithItsTargetFailsOnlyMerged(t *testing.T) {
	r := targetSetup(t)
	for _, commit := range []string{r.main, r.side} {
		if run := r.run(t, Request{Commit: commit}); run.State != Passed || run.TargetBranch+run.TargetCommit != "" {
			t.Fatalf("alone: %s", show(run))
		}
	}
	run := r.run(t, Request{Commit: r.side, TargetBranch: "main"})
	if run.State != Failed || run.Reason != "" || run.Commit != r.side || run.TargetBranch != "main" || run.TargetCommit != r.main {
		t.Fatalf("merged: %s", show(run))
	}
	if got, err := Get(context.Background(), r.s, run.ID); err != nil || got.TargetBranch != "main" || got.TargetCommit != r.main {
		t.Fatalf("read back %s, err %v", show(got), err)
	}
	if left := workEntries(t, r.s); len(left) != 0 {
		t.Errorf("work directories left: %v", left)
	}
}

func TestStatusCommandGetsTheTarget(t *testing.T) {
	r := targetSetup(t)
	out := useStatusCommand(t, r.s, "")
	r.run(t, Request{Commit: r.side})
	for _, c := range calls(t, out) {
		if _, ok := c["QARGUS_TARGET_BRANCH"]; ok || strings.Contains(c["QARGUS_DESCRIPTION"], "merge") {
			t.Fatalf("call without a target: %v", c)
		}
	}
	got := callsOf(t, out, r.run(t, Request{Commit: r.side, TargetBranch: "main"}).ID)
	if want := []string{"running", "failed"}; !slices.Equal(states(got), want) {
		t.Fatalf("states %v, want %v", states(got), want)
	}
	for _, c := range got {
		if c["QARGUS_COMMIT"] != r.side || c["QARGUS_TARGET_BRANCH"] != "main" || c["QARGUS_TARGET_COMMIT"] != r.main ||
			!strings.HasSuffix(c["QARGUS_DESCRIPTION"], "merged with main at "+r.main[:12]) {
			t.Errorf("call %v", c)
		}
	}
}

// callsOf are the calls of the status command for the run.
func callsOf(t *testing.T, out, id string) []map[string]string {
	t.Helper()
	return slices.DeleteFunc(calls(t, out), func(c map[string]string) bool { return c["QARGUS_RUN"] != id })
}

// TestMergeConflictFailsTheRunWithoutAPlace takes the only place first: a run that cannot start does not wait.
func TestMergeConflictFailsTheRunWithoutAPlace(t *testing.T) {
	r := targetSetup(t)
	setBudget(t, r.s, SettingRuns, "1")
	slow := startOf(t, r.s, "slow", r.side)
	<-slow.Begun()
	out := useStatusCommand(t, r.s, "")
	// After useStatusCommand, so the cancel ends the run while the status command still has its environment.
	t.Cleanup(func() { slow.Cancel(); _, _ = slow.Wait() })
	run := r.run(t, Request{Commit: r.clash, TargetBranch: "main"})
	if run.State != Failed || run.Reason != ReasonMergeConflict || run.ExitCode != nil || run.Runner != "make" || run.TargetCommit != r.main {
		t.Fatalf("run %s", show(run))
	}
	if log, _ := os.ReadFile(run.Log); !strings.Contains(string(log), "\nboth.txt\n") || !strings.Contains(string(log), r.main) {
		t.Errorf("log %q", log)
	}
	got := callsOf(t, out, run.ID)
	if len(got) != 1 || got[0]["QARGUS_STATE"] != "failed" || got[0]["QARGUS_DESCRIPTION"] != "qargus: show failed, merge conflict with main at "+r.main[:12] {
		t.Errorf("calls %v", got)
	}
	if left := workEntries(t, r.s); !slices.Equal(left, []string{slow.Run().ID}) {
		t.Errorf("work directories left: %v", left)
	}
}

func TestTargetOutsideTheRemoteIsRefused(t *testing.T) {
	r := targetSetup(t)
	testgit.Commit(t, r.work, "local", map[string]string{"x.txt": "x"})
	local := testgit.Head(t, r.work)
	testgit.Run(t, r.work, "tag", "v1", r.main)
	r.push(t, "v1")
	for name, req := range map[string]Request{
		"a foreign commit":           {Commit: local, TargetBranch: "main"},
		"a missing branch":           {Commit: r.side, TargetBranch: "missing"},
		"a tag":                      {Commit: r.side, TargetBranch: "v1"},
		"a foreign state":            {Commit: r.side, TargetBranch: "main", TargetCommit: local},
		"a target without a commit":  {TargetBranch: "main"},
		"a state without its branch": {Commit: r.side, TargetCommit: r.main},
	} {
		req.Project, req.Recipe = "shop", "show"
		if _, err := Start(context.Background(), r.s, req); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if h, err := History(context.Background(), r.s, Filter{}); err != nil || len(h) != 0 {
		t.Fatalf("runs %v, err %v", h, err)
	}
	if left := workEntries(t, r.s); len(left) != 0 {
		t.Errorf("work directories left: %v", left)
	}
}

// TestRunKeepsTheStateOfItsTarget moves the target branch while the run waits, and then tests a state it had.
func TestRunKeepsTheStateOfItsTarget(t *testing.T) {
	r := targetSetup(t)
	setBudget(t, r.s, SettingRuns, "1")
	ctx := context.Background()
	slow := startOf(t, r.s, "slow", r.side)
	<-slow.Begun()
	waiting, err := Start(ctx, r.s, Request{Project: "shop", Recipe: "show", Commit: r.side, TargetBranch: "main"})
	if err != nil || waiting.Run().State != Queued {
		t.Fatalf("waiting run: %v", err)
	}
	testgit.Run(t, r.work, "rm", "-q", "main.txt")
	testgit.Commit(t, r.work, "moved", nil)
	moved := testgit.Head(t, r.work)
	r.push(t, "main")
	slow.Cancel()
	if run, err := waiting.Wait(); err != nil || run.State != Failed || run.TargetCommit != r.main {
		t.Fatalf("the waiting run: %s, err %v", show(run), err)
	}
	if run := r.run(t, Request{Commit: r.side, TargetBranch: "main"}); run.State != Passed || run.TargetCommit != moved {
		t.Fatalf("the new state: %s", show(run))
	}
	if run := r.run(t, Request{Commit: r.side, TargetBranch: "main", TargetCommit: strings.ToUpper(r.main)}); run.State != Failed || run.TargetCommit != r.main {
		t.Fatalf("the former state: %s", show(run))
	}
}

func TestPollMergesBranchesButNotTheTargetNorTags(t *testing.T) {
	r := targetSetup(t)
	rules := []core.WatchRule{{Branches: []string{"*"}, Tags: []string{"v*"}, Recipe: "show", Target: "main"}}
	if _, err := r.s.SetWatch(context.Background(), "shop", core.WatchChange{Rules: &rules}); err != nil {
		t.Fatal(err)
	}
	r.poll(t)
	// one pushes and expects exactly one run, on the commit with the target.
	one := func(what, commit, target string, want State, refs ...string) Run {
		t.Helper()
		r.push(t, refs...)
		got := r.poll(t)
		if len(got) != 1 || got[0].Commit != commit || got[0].TargetBranch != target || got[0].State != want {
			t.Fatalf("%s: %+v", what, got)
		}
		return got[0]
	}
	one("a branch", r.side, "main", Failed, "side:refs/heads/task/1")
	testgit.Run(t, r.work, "tag", "v1", r.side)
	one("a tag", r.side, "", Passed, "v1")
	testgit.Commit(t, r.work, "next", map[string]string{"next.txt": "n"})
	one("a merge into the target branch", testgit.Head(t, r.work), "", Passed, "main")
	testgit.Commit(t, r.work, "both", map[string]string{"next.txt": "b"})
	one("the same code on the target and a branch", testgit.Head(t, r.work), "", Passed, "main", "main:refs/heads/task/2")
	if run := one("a conflict", r.clash, "main", Failed, "clash:refs/heads/task/3"); run.Reason != ReasonMergeConflict {
		t.Fatalf("a conflict: %s", show(run))
	}
	if p, err := r.s.FindProject(context.Background(), "shop"); err != nil || p.Watch.Error != "" {
		t.Fatalf("watch error %q, err %v", p.Watch.Error, err)
	}
}

// TestSupersedeComparesTheStateOfTheTarget has waiting runs of one commit; only one with the same state of the
// target branch tests the same code as the new run.
func TestSupersedeComparesTheStateOfTheTarget(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	for id, target := range map[string]string{"same": "t2", "older": "t1", "alone": ""} {
		if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id, origin, ref, target_commit)
			VALUES (?, 'p', 'show', 'make', ?, 'queued', ?, 'c', 'poll', 'refs/heads/x', ?)`, id, stamp(time.Now()), filepath.Join(t.TempDir(), id), target); err != nil {
			t.Fatal(err)
		}
	}
	r := Run{ID: "new", ProjectID: "p", Recipe: "show", Commit: "c", Origin: OriginPoll, Ref: "refs/heads/x", TargetBranch: "main", TargetCommit: "t2"}
	if err := s.Write(ctx, func(tx core.Tx) error { return supersede(ctx, tx, r) }); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"same": 0, "older": 1, "alone": 1} {
		var asked int
		if err := s.SQL().QueryRow(`SELECT cancel_requested FROM runs WHERE id = ?`, id).Scan(&asked); err != nil || asked != want {
			t.Errorf("%s: cancel asked %d, want %d, err %v", id, asked, want, err)
		}
	}
}

func TestViewsNameTheTargetOnlyWhereThereIsOne(t *testing.T) {
	id := strings.Repeat("ab", 20)
	plain, merged := Run{ID: "a", Commit: id}, Run{ID: "b", Commit: id, TargetBranch: "main", TargetCommit: id}
	if got := List([]Run{plain}, time.Now(), false); slices.Contains(got.Columns, "target_branch") {
		t.Errorf("columns without a target: %v", got.Columns)
	}
	got := List([]Run{plain, merged}, time.Now(), true)
	if !slices.Contains(got.Columns, "target_branch") || !slices.Contains(got.Columns, "target_commit") ||
		got.Rows[0]["target_branch"] != nil || got.Rows[1]["target_branch"] != "main" || got.Rows[1]["target_commit"] != id[:12] {
		t.Errorf("columns %v, rows %v", got.Columns, got.Rows)
	}
	for _, f := range Summary(merged, nil, FileList{}, time.Now(), false).Fields {
		if f.Name == "target_branch" && f.Value != "main" || f.Name == "target_commit" && f.Value != id {
			t.Errorf("field %+v", f)
		}
	}
	for _, f := range TargetFields(plain, false) {
		if f.Value != nil {
			t.Errorf("field %+v without a target", f)
		}
	}
}

package runs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// repeatMakefile keeps what a recipe did before in the cache of the project: "flaky" fails in its first run only,
// "stay" does and then runs until it is cancelled, and "gate" fails once the file "open" is there.
const repeatMakefile = `flaky:
	@if test -f "$$QARGUS_CACHE/flaky"; then echo fine; else touch "$$QARGUS_CACHE/flaky"; exit 3; fi

stay:
	@if test -f "$$QARGUS_CACHE/stay"; then sleep 30; else touch "$$QARGUS_CACHE/stay"; exit 3; fi

gate:
	@while ! test -f "$$QARGUS_CACHE/open"; do sleep 0.1; done; exit 3

red:
	@exit 3

slow:
	@sleep 30
`

type repeatRepo struct {
	*pollRepo
	commit string
	out    string
}

// repeatSetup is pollSetup on a commit with repeatMakefile, with the repeat set for the project and a status command.
func repeatSetup(t *testing.T) *repeatRepo {
	t.Helper()
	r := &repeatRepo{pollRepo: pollSetup(t)}
	testgit.Commit(t, r.work, "recipes", map[string]string{"Makefile": repeatMakefile})
	r.commit = testgit.Head(t, r.work)
	r.push(t, "main")
	if p, err := r.s.SetRepeatFailed(context.Background(), "shop", true); err != nil || !p.RepeatFailed {
		t.Fatalf("project %+v, err %v", p, err)
	}
	r.out = useStatusCommand(t, r.s, "")
	return r
}

func (r *repeatRepo) begin(t *testing.T, req Request) *Handle {
	t.Helper()
	req.Project = "shop"
	h, err := Start(context.Background(), r.s, req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Cancel(); _, _ = h.Wait() })
	return h
}

func (r *repeatRepo) run(t *testing.T, req Request) Run {
	t.Helper()
	run, err := r.begin(t, req).Wait()
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func (r *repeatRepo) history(t *testing.T) []Run {
	t.Helper()
	list, err := History(context.Background(), r.s, Filter{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// waitRepeat waits until the repeat of the run has the state and returns it.
func (r *repeatRepo) waitRepeat(t *testing.T, id string, state State) Run {
	t.Helper()
	var rep Run
	testwait.Until(t, 20*time.Second, "the repeat to be "+string(state), func() bool {
		for _, h := range r.history(t) {
			if h.RepeatOf == id && h.State == state {
				rep = h
				return true
			}
		}
		return false
	})
	return rep
}

// wantOneFailure checks that the only calls of the status command are for the failed run, with one for its end, and
// returns the description of that one.
func (r *repeatRepo) wantOneFailure(t *testing.T, run Run) string {
	t.Helper()
	if run.State != Failed || run.ExitCode == nil || *run.ExitCode != 2 || run.Reason != "" {
		t.Errorf("the failed run: %s", show(run))
	}
	got := callsOf(t, r.out, run.ID)
	if !slices.Equal(states(got), []string{"running", "failed"}) || got[1]["QARGUS_EXIT_CODE"] != "2" {
		t.Fatalf("calls for the failed run %v", got)
	}
	if run.Repeat != "" && len(callsOf(t, r.out, run.Repeat)) != 0 {
		t.Errorf("the repeat has a status of its own: %v", callsOf(t, r.out, run.Repeat))
	}
	return got[1]["QARGUS_DESCRIPTION"]
}

func TestFailedRunIsRepeatedOnceAndStaysFailed(t *testing.T) {
	r := repeatSetup(t)
	run := r.run(t, Request{Recipe: "flaky", Args: []string{"X=1"}, Commit: r.commit})
	if d := r.wantOneFailure(t, run); !strings.HasSuffix(d, ", probably flaky") {
		t.Errorf("description %q", d)
	}
	all := r.history(t)
	if len(all) != 2 || run.Repeat != all[0].ID || run.RepeatState != Passed {
		t.Fatalf("run %s, all %+v", show(run), all)
	}
	rep := all[0]
	if rep.State != Passed || rep.RepeatOf != run.ID || rep.Commit != r.commit || rep.Recipe != "flaky" || !slices.Equal(rep.Args, run.Args) || rep.Repeat != "" {
		t.Errorf("the repeat %s", show(rep))
	}
	if log, _ := os.ReadFile(run.Log); !strings.Contains(string(log), "once more as run "+rep.ID) || !strings.Contains(string(log), "probably flaky") {
		t.Errorf("log %q", log)
	}
	if left := workEntries(t, r.s); len(left) != 0 {
		t.Errorf("work directories left: %v", left)
	}
}

func TestRepeatThatPassedLeavesTheFailureOpenAndFlaky(t *testing.T) {
	r := repeatSetup(t)
	run := r.run(t, Request{Recipe: "flaky", Commit: r.commit})
	if got, err := LatestFailed(context.Background(), r.s); err != nil || ids(got) != run.ID {
		t.Errorf("open failures %q, err %v", ids(got), err)
	}
	if got, err := LatestByRecipe(context.Background(), r.s, run.ProjectID); err != nil || ids(got) != run.ID {
		t.Errorf("latest runs %q, err %v", ids(got), err)
	}
	// Without test results the recipe counts as flaky.
	if got := flakyNames(t, r.s, FlakyFilter{Project: "shop"}); got != "flaky/-/- 1x "+run.ID+" "+run.Repeat {
		t.Errorf("flaky %q", got)
	}
}

func TestRepeatThatFailsTooIsNotRepeated(t *testing.T) {
	r := repeatSetup(t)
	run := r.run(t, Request{Recipe: "red", Commit: r.commit})
	if d := r.wantOneFailure(t, run); strings.Contains(d, "flaky") {
		t.Errorf("description %q", d)
	}
	if n := len(r.history(t)); n != 2 || run.RepeatState != Failed {
		t.Errorf("%d runs, first %s", n, show(run))
	}
	if got := flakyNames(t, r.s, FlakyFilter{}); got != "" {
		t.Errorf("flaky %q", got)
	}
}

func TestRequestOverridesTheRepeatOfTheProject(t *testing.T) {
	r := repeatSetup(t)
	on, off := true, false
	if run := r.run(t, Request{Recipe: "red", Commit: r.commit, Repeat: &off}); run.Repeat != "" || len(r.history(t)) != 1 {
		t.Errorf("repeated against the request: %s", show(run))
	}
	if _, err := r.s.SetRepeatFailed(context.Background(), "shop", false); err != nil {
		t.Fatal(err)
	}
	if run := r.run(t, Request{Recipe: "red", Commit: r.commit}); run.Repeat != "" {
		t.Errorf("repeated without the setting: %s", show(run))
	}
	if run := r.run(t, Request{Recipe: "red", Commit: r.commit, Repeat: &on}); run.Repeat == "" {
		t.Errorf("not repeated on request: %s", show(run))
	}
	if _, err := Start(context.Background(), r.s, Request{Project: "shop", Recipe: "red", Repeat: &on}); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("a repeat in the project directory: %v", err)
	}
}

func TestOnlyAFailureOfTheRecipeIsRepeated(t *testing.T) {
	r := repeatSetup(t)
	cancelled := r.begin(t, Request{Recipe: "slow", Commit: r.commit})
	<-cancelled.Begun()
	cancelled.Cancel()
	if run, err := cancelled.Wait(); err != nil || run.State != Cancelled {
		t.Errorf("cancelled: %s, err %v", show(run), err)
	}
	p, err := r.s.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Path, "Makefile"), []byte(repeatMakefile), 0o600); err != nil {
		t.Fatal(err)
	}
	if run := r.run(t, Request{Recipe: "red"}); run.State != Failed {
		t.Errorf("in the project directory: %s", show(run))
	}
	setBudget(t, r.s, SettingTimeout, "1s")
	if run := r.run(t, Request{Recipe: "slow", Commit: r.commit}); run.Reason != ReasonTimeout {
		t.Errorf("after the time limit: %s", show(run))
	}
	setBudget(t, r.s, SettingTimeout, ValueDefault)
	testgit.Run(t, r.work, "checkout", "-q", "-b", "clash", "HEAD~1")
	testgit.Commit(t, r.work, "clash", map[string]string{"Makefile": "red:\n\t@exit 1\n"})
	clash := testgit.Head(t, r.work)
	r.push(t, "clash")
	if run := r.run(t, Request{Recipe: "red", Commit: clash, TargetBranch: "main"}); run.Reason != ReasonMergeConflict {
		t.Errorf("with a conflict: %s", show(run))
	}
	if all := r.history(t); len(all) != 4 || slices.ContainsFunc(all, func(h Run) bool { return h.RepeatOf != "" }) {
		t.Errorf("runs %+v", all)
	}
}

// TestCancelDuringTheRepeatKeepsTheFailure cancels the repeat while it waits and while it runs, by the ID of each run
// and through the handle, as a service that stops does.
func TestCancelDuringTheRepeatKeepsTheFailure(t *testing.T) {
	first := func(r *repeatRepo, h *Handle, _ Run) error {
		run, err := Cancel(context.Background(), r.s, h.Run().ID)
		if err == nil && run.State != Failed {
			t.Errorf("the cancel returned %s", show(run))
		}
		return err
	}
	for name, c := range map[string]struct {
		state  State
		cancel func(*repeatRepo, *Handle, Run) error
		reason string
	}{
		"waiting, by the failed run": {Queued, first, ""},
		"running, by the failed run": {Running, first, ""},
		"running, by the repeat": {Running, func(r *repeatRepo, _ *Handle, rep Run) error {
			_, err := Cancel(context.Background(), r.s, rep.ID)
			return err
		}, ""},
		"waiting, by the service": {Queued, func(_ *repeatRepo, h *Handle, _ Run) error {
			h.CancelWith(ReasonServiceStopped)
			return nil
		}, ReasonServiceStopped},
	} {
		t.Run(name, func(t *testing.T) {
			r := repeatSetup(t)
			setBudget(t, r.s, SettingRuns, "1")
			recipe := map[State]string{Queued: "gate", Running: "stay"}[c.state]
			h := r.begin(t, Request{Recipe: recipe, Commit: r.commit})
			if c.state == Queued {
				<-h.Begun()
				// It queues before the repeat and so takes the place.
				r.begin(t, Request{Recipe: "slow", Commit: r.commit})
				r.open(t, h.Run().ProjectID)
			}
			rep := r.waitRepeat(t, h.Run().ID, c.state)
			if err := c.cancel(r, h, rep); err != nil {
				t.Fatal(err)
			}
			run, err := h.Wait()
			if err != nil || run.Repeat != rep.ID || run.RepeatState != Cancelled {
				t.Fatalf("run %s, err %v", show(run), err)
			}
			if d := r.wantOneFailure(t, run); strings.Contains(d, "flaky") {
				t.Errorf("description %q", d)
			}
			if rep, err := Get(context.Background(), r.s, rep.ID); err != nil || rep.Reason != c.reason {
				t.Errorf("repeat %s, err %v", show(rep), err)
			}
			if _, err := Cancel(context.Background(), r.s, run.ID); !errors.Is(err, ErrNotRunning) {
				t.Errorf("cancel after the end: %v", err)
			}
		})
	}
}

func TestCancelBeforeTheRepeatBeginsKeepsItFromStarting(t *testing.T) {
	r := repeatSetup(t)
	h := &Handle{s: r.s, run: Run{ID: "x"}, exited: true}
	h.CancelWith(ReasonServiceStopped)
	if rep, err := h.runRepeat(); err == nil || rep.ID != "" || len(r.history(t)) != 0 {
		t.Fatalf("repeat %s, err %v", show(rep), err)
	}
}

// pushNext pushes one more commit to main and starts the run for it.
func (r *repeatRepo) pushNext(t *testing.T) Run {
	t.Helper()
	return r.next(t, "refs/heads/main").Run()
}

// watch makes the automatic runs start the recipe on main.
func (r *repeatRepo) watch(t *testing.T, recipe string) {
	t.Helper()
	if _, err := r.s.SetWatch(context.Background(), "shop", core.WatchChange{Recipe: &recipe}); err != nil {
		t.Fatal(err)
	}
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("first state started %d runs", len(got))
	}
}

func (r *repeatRepo) open(t *testing.T, projectID string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.s.CacheDir(projectID), "open"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestNewerCommitCancelsAWaitingRepeat(t *testing.T) {
	r := repeatSetup(t)
	setBudget(t, r.s, SettingRuns, "1")
	r.watch(t, "gate")
	h := r.next(t, "refs/heads/main")
	<-h.Begun()
	r.begin(t, Request{Recipe: "slow", Commit: r.commit})
	r.open(t, h.Run().ProjectID)
	rep := r.waitRepeat(t, h.Run().ID, Queued)
	if rep.Ref != "refs/heads/main" || rep.Origin != OriginPoll {
		t.Fatalf("repeat %s", show(rep))
	}
	newer := r.pushNext(t)
	run, err := h.Wait()
	if err != nil || run.RepeatState != Cancelled {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	r.wantOneFailure(t, run)
	if rep, err = Get(context.Background(), r.s, rep.ID); err != nil || rep.Reason != ReasonSuperseded {
		t.Errorf("repeat %s, err %v", show(rep), err)
	}
	if got, err := Get(context.Background(), r.s, newer.ID); err != nil || got.State != Queued {
		t.Errorf("newer run %s, err %v", show(got), err)
	}
}

// TestRunWithANewerCommitIsNotRepeated has the newer run queued before the older one fails: a repeat would test a
// commit that nobody waits for, and must not cancel the newer run either.
func TestRunWithANewerCommitIsNotRepeated(t *testing.T) {
	r := repeatSetup(t)
	setBudget(t, r.s, SettingRuns, "1")
	r.watch(t, "gate")
	h := r.next(t, "refs/heads/main")
	<-h.Begun()
	newer := r.pushNext(t)
	r.open(t, h.Run().ProjectID)
	run, err := h.Wait()
	if err != nil || run.Repeat != "" {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	r.wantOneFailure(t, run)
	if log, _ := os.ReadFile(run.Log); !strings.Contains(string(log), "not repeated: a newer commit") {
		t.Errorf("log %q", log)
	}
	if got, err := Get(context.Background(), r.s, newer.ID); err != nil || got.State == Cancelled {
		t.Errorf("newer run %s, err %v", show(got), err)
	}
}

func TestRepeatThatCannotStartReportsTheFailure(t *testing.T) {
	r := repeatSetup(t)
	h := r.begin(t, Request{Recipe: "gate", Commit: r.commit})
	<-h.Begun()
	if err := renameDir(r.remote, r.remote+".away"); err != nil {
		t.Fatal(err)
	}
	r.open(t, h.Run().ProjectID)
	run, err := h.Wait()
	if err != nil || run.Repeat != "" || len(r.history(t)) != 1 {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if d := r.wantOneFailure(t, run); strings.Contains(d, "flaky") {
		t.Errorf("description %q", d)
	}
}

func TestRepeatKeepsTheStateOfTheTarget(t *testing.T) {
	r := repeatSetup(t)
	testgit.Run(t, r.work, "checkout", "-q", "-b", "side")
	testgit.Commit(t, r.work, "side", map[string]string{"side.txt": "s"})
	side := testgit.Head(t, r.work)
	testgit.Run(t, r.work, "checkout", "-q", "main")
	r.push(t, "side")
	h := r.begin(t, Request{Recipe: "gate", Commit: side, TargetBranch: "main"})
	<-h.Begun()
	testgit.Commit(t, r.work, "moved", map[string]string{"moved.txt": "m"})
	r.push(t, "main")
	r.open(t, h.Run().ProjectID)
	run, err := h.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if rep, err := Get(context.Background(), r.s, run.Repeat); err != nil || rep.TargetBranch != "main" || rep.TargetCommit != r.commit || run.TargetCommit != r.commit {
		t.Fatalf("repeat %s of %s, err %v", show(rep), show(run), err)
	}
}

// TestFailureIsReportedOnceAfterItsOwnerHasGone has runs a killed process left while the repeat ran or had passed.
func TestFailureIsReportedOnceAfterItsOwnerHasGone(t *testing.T) {
	for state, flaky := range map[State]bool{Running: false, Passed: true} {
		t.Run(string(state), func(t *testing.T) {
			r := repeatSetup(t)
			p, err := r.s.FindProject(context.Background(), "shop")
			if err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(t.TempDir(), "gone.log")
			if err := os.WriteFile(log, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := r.s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path, commit_id, repeat_of, repeat_pending) VALUES
				('first', ?1, 'red', 'make', '2026-01-02T03:04:05Z', '2026-01-02T03:04:06Z', 2, 'failed', ?2, ?3, '', 1),
				('again', ?1, 'red', 'make', '2026-01-02T03:04:07Z', NULL, NULL, ?4, ?2, ?3, 'first', 0)`, p.ID, log, r.commit, string(state)); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := MarkLost(context.Background(), r.s); err != nil {
					t.Fatal(err)
				}
			}
			got := calls(t, r.out)
			if len(got) != 1 || got[0]["QARGUS_RUN"] != "first" || got[0]["QARGUS_STATE"] != "failed" ||
				strings.Contains(got[0]["QARGUS_DESCRIPTION"], "probably flaky") != flaky {
				t.Fatalf("calls %v", got)
			}
		})
	}
}

func TestViewsNameTheRepeatOnlyWhereThereIsOne(t *testing.T) {
	plain, rep := Run{ID: "a"}, Run{ID: "b", RepeatOf: "a"}
	if got := List([]Run{plain}, time.Now(), false); slices.Contains(got.Columns, "repeat_of") {
		t.Errorf("columns without a repeat: %v", got.Columns)
	}
	if got := List([]Run{plain, rep}, time.Now(), false); !slices.Contains(got.Columns, "repeat_of") || got.Rows[1]["repeat_of"] != "a" {
		t.Errorf("columns %v, rows %v", got.Columns, got.Rows)
	}
}

// TestCancelWhileTheProcessStartsEndsIt cancels a run between its place in the budget and its process.
func TestCancelWhileTheProcessStartsEndsIt(t *testing.T) {
	r := repeatSetup(t)
	h := &Handle{launched: true, stopped: make(chan struct{})}
	h.Cancel()
	cmd := exec.Command("make", "slow")
	cmd.Dir = r.work
	tree, err := startTree(cmd, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	h.setTree(tree)
	_ = cmd.Wait()
	<-h.stopped
	tree.close()
	if cmd.ProcessState.Success() {
		t.Fatal("the process ran to its end")
	}
}

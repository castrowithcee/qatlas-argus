package runs

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// slowSetup is pollSetup for the branches main and other, with a recipe "show" that runs until it is cancelled
// and a budget of the given number of runs. The first poll has noted the refs.
func slowSetup(t *testing.T, places string) *pollRepo {
	t.Helper()
	r := pollSetup(t)
	testgit.Commit(t, r.work, "slow", map[string]string{"Makefile": "show:\n\t@sleep 30\n"})
	r.push(t, "main")
	b := "main,other"
	if _, err := r.s.SetWatch(context.Background(), "shop", core.WatchChange{Branches: &b}); err != nil {
		t.Fatal(err)
	}
	setBudget(t, r.s, SettingRuns, places)
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("first state started %d runs", len(got))
	}
	return r
}

// start polls once and returns the handles of the runs it started; no run outlives the test.
func (r *pollRepo) start(t *testing.T) []*Handle {
	t.Helper()
	hs, err := Poll(context.Background(), r.s, "shop")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, h := range hs {
			h.Cancel()
			_, _ = h.Wait()
		}
	})
	return hs
}

// next commits and pushes to the ref and polls; it returns the one run that started.
func (r *pollRepo) next(t *testing.T, ref string) *Handle {
	t.Helper()
	testgit.Commit(t, r.work, "next", map[string]string{"n.txt": time.Now().String()})
	r.push(t, "HEAD:"+ref)
	hs := r.start(t)
	if len(hs) != 1 {
		t.Fatalf("%d runs started for %s", len(hs), ref)
	}
	return hs[0]
}

func stateOf(t *testing.T, r *pollRepo, h *Handle) Run {
	t.Helper()
	run, err := Get(context.Background(), r.s, h.Run().ID)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func waitCancelled(t *testing.T, h *Handle) Run {
	t.Helper()
	run, err := h.Wait()
	if err != nil || run.State != Cancelled || run.Reason != ReasonSuperseded {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	return run
}

func TestNewCommitCancelsTheWaitingOlderRun(t *testing.T) {
	r := slowSetup(t, "1")
	out := useStatusCommand(t, r.s, "")
	first := r.next(t, "refs/heads/main")
	<-first.Begun()
	waiting := r.next(t, "refs/heads/main")
	if run := stateOf(t, r, waiting); run.State != Queued || run.Ref != "refs/heads/main" || run.Origin != OriginPoll {
		t.Fatalf("waiting run %s", show(run))
	}
	newest := r.next(t, "refs/heads/main")
	run := waitCancelled(t, waiting)
	if run.Ended.IsZero() {
		t.Fatalf("run %s", show(run))
	}
	for _, h := range []*Handle{first, newest} {
		if got := stateOf(t, r, h); got.State == Cancelled || got.Reason != "" {
			t.Fatalf("run %s", show(got))
		}
	}
	// The reason is on the lists a person reads.
	q, err := Queue(context.Background(), r.s)
	if err != nil || len(q) != 2 || q[0].ID != first.Run().ID || q[1].ID != newest.Run().ID {
		t.Fatalf("queue %v, err %v", q, err)
	}
	if got := reportedStates(t, out, run.ID); len(got) == 0 || got[len(got)-1] != "cancelled" {
		t.Fatalf("states reported for the cancelled run %v", got)
	}
}

// reportedStates are the states the status command was called with for the run, in order.
func reportedStates(t *testing.T, out, id string) []string {
	t.Helper()
	var states []string
	for _, c := range calls(t, out) {
		if c["QARGUS_RUN"] == id {
			states = append(states, c["QARGUS_STATE"])
		}
	}
	return states
}

// TestOtherRunsAreLeftAlone queues runs a new commit of main must not cancel: another branch, a tag, a manual
// run and a tag run, which has no ref like every run of an older release.
func TestOtherRunsAreLeftAlone(t *testing.T) {
	r := slowSetup(t, "1")
	first := r.next(t, "refs/heads/main")
	<-first.Begun()
	other := r.next(t, "refs/heads/other")
	testgit.Run(t, r.work, "tag", "v1")
	r.push(t, "v1")
	tagged := r.start(t)
	manual, err := Start(context.Background(), r.s, Request{Project: "shop", Recipe: "show", Commit: testgit.Head(t, r.work)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { manual.Cancel(); _, _ = manual.Wait() })
	waiting := r.next(t, "refs/heads/main")
	newest := r.next(t, "refs/heads/main")
	waitCancelled(t, waiting)
	// A cancel is seen within a few polls; every other run is still where it was after it.
	for _, h := range append(tagged, other, manual, first, newest) {
		if got := stateOf(t, r, h); got.State == Cancelled || got.State == Failed {
			t.Fatalf("run %s", show(got))
		}
		var asked int
		if err := r.s.SQL().QueryRow(`SELECT cancel_requested FROM runs WHERE id = ?`, h.Run().ID).Scan(&asked); err != nil || asked != 0 {
			t.Fatalf("run %s: cancel asked %d, err %v", h.Run().ID, asked, err)
		}
	}
}

func TestRunningOlderRunIsCancelledOnlyWithTheSetting(t *testing.T) {
	r := slowSetup(t, "3")
	older := r.next(t, "refs/heads/main")
	<-older.Begun()
	middle := r.next(t, "refs/heads/main")
	<-middle.Begun()
	var asked int
	if err := r.s.SQL().QueryRow(`SELECT cancel_requested FROM runs WHERE id = ?`, older.Run().ID).Scan(&asked); err != nil || asked != 0 {
		t.Fatalf("cancel asked %d, err %v", asked, err)
	}
	on := true
	if _, err := r.s.SetWatch(context.Background(), "shop", core.WatchChange{CancelRunning: &on}); err != nil {
		t.Fatal(err)
	}
	newest := r.next(t, "refs/heads/main")
	for _, h := range []*Handle{older, middle} {
		waitCancelled(t, h)
	}
	testwait.Until(t, 10*time.Second, "the newest run to start", func() bool { return stateOf(t, r, newest).State == Running })
}

func TestWatchCancelRunningIsStored(t *testing.T) {
	r := pollSetup(t)
	p, _ := r.s.FindProject(context.Background(), "shop")
	if p.Watch.CancelRunning {
		t.Fatal("the setting is on by default")
	}
	on := true
	p, err := r.s.SetWatch(context.Background(), "shop", core.WatchChange{CancelRunning: &on})
	if err != nil || !p.Watch.CancelRunning || !p.Watch.On() {
		t.Fatalf("set: %+v, %v", p.Watch, err)
	}
	if got, _ := r.s.FindProject(context.Background(), "shop"); !got.Watch.CancelRunning {
		t.Fatalf("stored %+v", got.Watch)
	}
}

// TestListShowsTheReason gives a list the column reason only where a run of it has one.
func TestListShowsTheReason(t *testing.T) {
	plain := Run{ID: "a", State: Passed}
	if got := List([]Run{plain}, time.Now(), false); slices.Contains(got.Columns, "reason") {
		t.Fatalf("columns without a reason: %v", got.Columns)
	}
	got := List([]Run{plain, {ID: "b", State: Cancelled, Reason: ReasonSuperseded}}, time.Now(), false)
	if !slices.Contains(got.Columns, "reason") || got.Rows[1]["reason"] != ReasonSuperseded {
		t.Fatalf("columns %v, rows %v", got.Columns, got.Rows)
	}
}

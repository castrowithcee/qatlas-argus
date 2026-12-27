package runs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

const (
	hostID   = "aaaaaaaaaaaa"
	instance = "0123456789abcdef0123456789abcdef"
)

// onHost records a run of the recipe as a host with the ID instance sends it, running.
func onHost(t *testing.T, s *core.Store, recipe, id string) *HostRecord {
	t.Helper()
	h, err := RecordHostRun(context.Background(), s, HostTarget{Name: "ci", Address: "127.0.0.1:1234", Instance: instance},
		Request{Project: "shop", Recipe: recipe}, Run{ID: id, Recipe: recipe, Runner: "make", State: Running, Started: time.Now()}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.release)
	return h
}

// sentEnd is the end of the run as a host sends it.
func sentEnd(recipe, id string, state State) Run {
	now := time.Now()
	return Run{ID: id, Recipe: recipe, Runner: "make", State: state, Started: now, Ended: now.Add(3 * time.Second)}
}

// want checks what is expected of a run.
func want(t *testing.T, what string, r Run, err error, conditions ...bool) {
	t.Helper()
	if err != nil || slices.Contains(conditions, false) {
		t.Fatalf("%s: %s, %v, %v", what, show(r), conditions, err)
	}
}

func logOf(t *testing.T, r Run) string {
	t.Helper()
	b, err := os.ReadFile(r.Log)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHostRunIsKeptFromTheQueueToItsEnd(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	h, err := RecordHostRun(ctx, s, HostTarget{Name: "ci", Address: "127.0.0.1:1234", Instance: instance},
		Request{Project: "only-there", Recipe: "check", Args: []string{"a b"}, Commit: strings.Repeat("A", 40)},
		Run{ID: hostID, Recipe: "check", State: Queued, Position: 2, Started: time.Now(), Log: "/etc/passwd"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.release)
	r, err := Get(ctx, s, h.Run().ID)
	want(t, "queued", r, err, r.State == Queued, r.Position == 2, r.Host == "ci", r.HostRun == hostID, r.ID != hostID,
		r.Log == filepath.Join(s.Dir(), "logs", r.ID+".log"), r.Project == "only-there", !r.Due())
	if err := h.Update(ctx, Run{ID: hostID, State: Running, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	h.WriteLog("one\n")
	r, err = Get(ctx, s, r.ID)
	want(t, "running", r, err, r.State == Running, r.Position == 0, logOf(t, r) == "one\n")
	h.WriteLog("two\n")
	sent := sentEnd("check", hostID, Failed)
	code := 3
	sent.ExitCode, sent.Commit = &code, strings.Repeat("a", 40)
	res := &results.Result{Passed: 4, Failed: 1, Format: results.FormatJUnit, Failures: []results.Failure{{Suite: "s", Name: "n"}}}
	time.Sleep(time.Millisecond)
	r, err = h.End(ctx, sent, res)
	want(t, "ended", r, err, r.State == Failed, r.ExitCode != nil, !r.LogDue, logOf(t, r) == "one\ntwo\n", !r.Ended.After(time.Now()))
	if got, err := Result(ctx, s, r.ID); err != nil || got == nil || got.Failed != 1 || len(got.Failures) != 1 {
		t.Fatalf("result %+v, %v", got, err)
	}
}

func TestHistoryFindsRunsOfAProjectOnlyTheHostKnows(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	h := onHost(t, s, "check", hostID)
	r := h.Run()
	for _, f := range []Filter{{}, {Project: "Shop"}, {Recipe: "check"}} {
		if list, err := History(ctx, s, f); err != nil || ids(list) != r.ID {
			t.Errorf("history %+v: %s, %v", f, ids(list), err)
		}
	}
	if _, err := History(ctx, s, Filter{Project: "nowhere"}); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("an unknown project: %v", err)
	}
}

// TestHostRunsLeaveThisMachineAlone has a run on a host that runs, one whose result is due and one that failed and
// passed there, beside a budget of one run.
func TestHostRunsLeaveThisMachineAlone(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	project(t, s, "make", "Makefile", "green:\n\t@echo good\n")
	p, _ := s.Projects(ctx)
	if _, err := s.SQL().Exec(`UPDATE projects SET name = 'shop'`); err != nil {
		t.Fatal(err)
	}
	setBudget(t, s, SettingRuns, "1")
	followed := onHost(t, s, "green", "aaaaaaaaaaa1")
	due, err := onHost(t, s, "green", "aaaaaaaaaaa2").Leave(ctx)
	want(t, "due", due, err, due.State == Pending, due.ProjectID == p[0].ID, due.Duration(time.Now().Add(time.Hour)) == 0)
	for i, state := range []State{Failed, Passed} {
		id := fmt.Sprintf("bbbbbbbbbbb%d", i)
		h := onHost(t, s, "green", id)
		if _, err := h.End(ctx, sentEnd("green", id, state), nil); err != nil {
			t.Fatal(err)
		}
	}
	h, err := Start(ctx, s, Request{Project: "shop", Recipe: "green"})
	if err != nil || h.Run().State != Running {
		t.Fatalf("a local run beside runs on hosts: %+v, %v", h, err)
	}
	own, err := h.Wait()
	want(t, "the local run", own, err, own.State == Passed)
	r, err := Get(ctx, s, followed.Run().ID)
	want(t, "the followed run", r, err, r.State == Running)
	r, err = Get(ctx, s, due.ID)
	want(t, "the due run", r, err, r.State == Pending, r.Reason == "")
	queue, err := Queue(ctx, s)
	want(t, "the queue", own, err, len(queue) == 0)
	last, err := LatestByRecipe(ctx, s, p[0].ID)
	want(t, "the latest run", own, err, ids(last) == own.ID)
	flaky, err := FlakyTests(ctx, s, FlakyFilter{})
	want(t, "flaky tests", own, err, len(flaky) == 0)
	list, err := FollowedOnHosts(ctx, s)
	want(t, "followed", own, err, ids(list) == followed.Run().ID)
	if _, err := Cancel(ctx, s, due.ID); !errors.Is(err, ErrNoRun) {
		t.Errorf("a cancel as a run of this machine: %v", err)
	}
	if _, err := GetOwn(ctx, s, due.ID); !errors.Is(err, ErrNoRun) {
		t.Errorf("own: %v", err)
	}
}

func TestFailuresOfHostsCountApart(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	if _, err := s.AddHost(ctx, "ci", "127.0.0.1:1234"); err != nil {
		t.Fatal(err)
	}
	end := func(id string, state State) Run {
		r, err := onHost(t, s, "check", id).End(ctx, sentEnd("check", id, state), nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	failed := end("aaaaaaaaaaa1", Failed)
	open := func() string {
		list, err := LatestFailedOnHosts(ctx, s)
		if err != nil {
			t.Fatal(err)
		}
		return ids(list)
	}
	if open() != failed.ID {
		t.Fatalf("open %s", open())
	}
	if own, err := LatestFailed(ctx, s); err != nil || len(own) != 0 {
		t.Fatalf("of this machine: %s, %v", ids(own), err)
	}
	end("aaaaaaaaaaa2", Passed)
	if open() != "" {
		t.Fatalf("after a pass: %s", open())
	}
	end("aaaaaaaaaaa3", Failed)
	if _, _, err := s.RemoveHost(ctx, "ci"); err != nil {
		t.Fatal(err)
	}
	if open() != "" {
		t.Fatalf("of a removed host: %s", open())
	}
}

func TestValuesOfAHostAreChecked(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	for _, sent := range []Run{{ID: "../../x", State: Running}, {ID: "", State: Running}, {ID: hostID, State: "pending"}, {ID: hostID}} {
		if _, err := RecordHostRun(ctx, s, HostTarget{Name: "ci"}, Request{Project: "shop", Recipe: "check"}, sent, time.Now()); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%+v: %v", sent, err)
		}
	}
	if list, _ := History(ctx, s, Filter{}); len(list) != 0 {
		t.Fatalf("history %s", ids(list))
	}
	h := onHost(t, s, "check", hostID)
	code := 4711
	sent := Run{ID: hostID, Recipe: "check", Runner: "sh", State: Failed, ExitCode: &code, Reason: "\x1b[31m", Notice: "Not a code",
		TargetCommit: "main", Repeat: "../x", RepeatState: Passed, Started: time.Now().AddDate(70, 0, 0), Ended: time.Now().AddDate(90, 0, 0)}
	r, err := h.End(ctx, sent, results.Checked(results.Result{Passed: -1, Failed: 1 << 40, Format: "x", Failures: []results.Failure{{Name: "a\x1bb"}}}))
	want(t, "ended", r, err, r.Runner == "make", r.ExitCode == nil, r.Reason == "", r.Notice == "", r.TargetCommit == "",
		r.Repeat == "", !r.Started.After(time.Now()), !r.Ended.After(time.Now()))
	res, err := Result(ctx, s, r.ID)
	if err != nil || res == nil {
		t.Fatalf("result %+v, %v", res, err)
	}
	want(t, "the result", r, nil, res.Passed == 0, res.Failed == results.MaxTests, res.Format == "", res.Failures[0].Name == "a b")
}

func TestAnotherRunIsNoEndOfTheEntry(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	r, _ := onHost(t, s, "check", hostID).Leave(ctx)
	for _, sent := range []Run{sentEnd("check", "cccccccccccc", Passed), sentEnd("deploy", hostID, Passed), sentEnd("check", hostID, Running)} {
		if err := SettleHostRun(ctx, s, r.ID, sent, nil); err == nil {
			t.Errorf("%s was taken", show(sent))
		}
	}
	if r, _ := Get(ctx, s, r.ID); r.State != Pending {
		t.Fatalf("%s", show(r))
	}
}

// TestConcurrentFetchesKeepOneResultAndOneLog has many processes bring different ends of one run at the same time.
func TestConcurrentFetchesKeepOneResultAndOneLog(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	h := onHost(t, s, "check", hostID)
	h.WriteLog("one\ntw")
	r, err := h.Leave(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			state := Passed
			if i%2 == 1 {
				state = Failed
			}
			if err := SettleHostRun(ctx, s, r.ID, sentEnd("check", hostID, state), &results.Result{Passed: i + 1}); err != nil {
				t.Error(err)
			}
			err := ReplaceHostLog(ctx, s, r, func(w io.Writer) error {
				_, err := io.WriteString(w, "one\ntwo\nthree\n")
				return err
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	first, err := Get(ctx, s, r.ID)
	if err != nil || logOf(t, first) != "one\ntwo\nthree\n" || first.LogDue {
		t.Fatalf("log %q of %s, %v", logOf(t, first), show(first), err)
	}
	res, _ := Result(ctx, s, r.ID)
	if odd := res.Passed%2 == 0; (first.State == Failed) != odd {
		t.Fatalf("state %s with the result %+v of another", first.State, res)
	}
	if err := LoseHostRun(ctx, s, r); err != nil {
		t.Fatal(err)
	}
	if err := SettleHostRun(ctx, s, r.ID, sentEnd("check", hostID, Cancelled), nil); err != nil {
		t.Fatal(err)
	}
	if again, _ := Get(ctx, s, r.ID); again.State != first.State || logOf(t, again) != "one\ntwo\nthree\n" {
		t.Fatalf("an ended entry changed: %s", show(again))
	}
	if left, _ := filepath.Glob(filepath.Join(s.Dir(), "logs", "*")); len(left) != 1 {
		t.Fatalf("logs %v", left)
	}
}

func TestBrokenFetchLeavesThePartOfTheLog(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	h := onHost(t, s, "check", hostID)
	h.WriteLog("one\n")
	h.LogMissed()
	r, err := h.End(ctx, sentEnd("check", hostID, Passed), nil)
	if err != nil || !r.Due() {
		t.Fatalf("%s, %v", show(r), err)
	}
	broken := errors.New("broken")
	if err := ReplaceHostLog(ctx, s, r, func(w io.Writer) error { _, _ = io.WriteString(w, "on"); return broken }); !errors.Is(err, broken) {
		t.Fatal(err)
	}
	if r, _ := Get(ctx, s, r.ID); !r.Due() || logOf(t, r) != "one\n" {
		t.Fatalf("%s: %q", show(r), logOf(t, r))
	}
	if list, err := DueOnHost(ctx, s, instance); err != nil || ids(list) != r.ID {
		t.Fatalf("due %s, %v", ids(list), err)
	}
	if list, _ := DueOnHost(ctx, s, ""); len(list) != 0 {
		t.Fatalf("due without an instance: %s", ids(list))
	}
	if err := GiveUpHostLog(ctx, s, r); err != nil {
		t.Fatal(err)
	}
	if r, _ := Get(ctx, s, r.ID); r.Due() || !strings.HasPrefix(logOf(t, r), "one\nqargus: the host no longer has the log") {
		t.Fatalf("%s: %q", show(r), logOf(t, r))
	}
}

func TestLogOfAHostHasALimit(t *testing.T) {
	old := maxHostLog
	maxHostLog = 10
	t.Cleanup(func() { maxHostLog = old })
	h := onHost(t, openStore(t), "check", hostID)
	for range 5 {
		h.WriteLog("abc\n")
	}
	r, err := h.End(context.Background(), sentEnd("check", hostID, Passed), nil)
	if got := logOf(t, r); err != nil || r.LogDue || !strings.HasPrefix(got, "abc\nabc\nab\nqargus: this machine keeps only the first 10 B") || strings.Count(got, "\n") != 4 {
		t.Fatalf("%q, %v", got, err)
	}
}

// TestHostOnTheSameDataKeepsOneEntry has a service of this very data directory as the host.
func TestHostOnTheSameDataKeepsOneEntry(t *testing.T) {
	ctx, s := context.Background(), openStore(t)
	project(t, s, "make", "Makefile", "green:\n\t@echo good\n")
	asked := time.Now()
	own, _ := runToEnd(t, s, "green")
	h, err := RecordHostRun(ctx, s, HostTarget{Name: "ci", Instance: instance}, Request{Project: "shop", Recipe: "green"}, own, asked)
	if err != nil {
		t.Fatal(err)
	}
	h.WriteLog("good\n")
	r, err := h.End(ctx, own, nil)
	if err != nil || r.ID != own.ID || r.Host != "" || logOf(t, r) != "good\n" {
		t.Fatalf("%s, %v", show(r), err)
	}
	if list, _ := History(ctx, s, Filter{}); ids(list) != own.ID {
		t.Fatalf("history %s", ids(list))
	}
	// The ID of an older run here says nothing: a host may have one of the same ID.
	h, err = RecordHostRun(ctx, s, HostTarget{Name: "ci", Instance: instance}, Request{Project: "shop", Recipe: "green"}, own, time.Now())
	if err != nil || h.Run().ID == own.ID {
		t.Fatalf("%s, %v", show(h.Run()), err)
	}
	h.release()
}

package runs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/mask"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// fakeVault has the value of TEST_KEY for one project and starts locked.
type fakeVault struct {
	mu      sync.Mutex
	err     error
	answers int // how often the open vault gave the value
	refused int
}

func (v *fakeVault) set(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.err = err
}

func (v *fakeVault) counts() (answers, refused int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.answers, v.refused
}

func useFakeVault(t *testing.T, s *core.Store, project, secret string) *fakeVault {
	t.Helper()
	p, err := s.FindProject(context.Background(), project)
	must(t, err)
	v := &fakeVault{err: vault.ErrLocked}
	oldRead, oldEvery := readValues, vaultEvery
	t.Cleanup(func() { readValues, vaultEvery = oldRead, oldEvery })
	vaultEvery = 10 * time.Millisecond
	readValues = func(_ context.Context, _ *core.Store, id string) ([]vault.Value, error) {
		if id != p.ID {
			return nil, nil
		}
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.err != nil {
			v.refused++
			return nil, v.err
		}
		v.answers++
		return []vault.Value{{Variable: "TEST_KEY", Secret: []byte(secret)}}, nil
	}
	return v
}

// vaultSetup is a watched project "shop" with a locked vault, whose recipe prints its value, and a budget of one run.
func vaultSetup(t *testing.T, secret string) (*pollRepo, *fakeVault) {
	t.Helper()
	r := pollSetup(t)
	testgit.Commit(t, r.work, "key", map[string]string{"Makefile": "show:\n\t@echo \"key $$TEST_KEY\"\n"})
	r.push(t, "main")
	setBudget(t, r.s, SettingRuns, "1")
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("first state started %d runs", len(got))
	}
	return r, useFakeVault(t, r.s, "shop", secret)
}

// startOther starts a recipe of the project "other", which needs no values.
func startOther(t *testing.T, s *core.Store, recipe string) *Handle {
	t.Helper()
	ctx := context.Background()
	if _, err := s.FindProject(ctx, "other"); err != nil {
		dir := t.TempDir()
		must(t, os.WriteFile(filepath.Join(dir, "Makefile"), []byte("slow:\n\t@sleep 60\n\nok:\n\t@echo ok\n"), 0o644))
		_, err := s.AddProject(ctx, dir, "other")
		must(t, err)
	}
	h, err := Start(ctx, s, Request{Project: "other", Recipe: recipe})
	must(t, err)
	t.Cleanup(func() { h.Cancel(); _, _ = h.Wait() })
	return h
}

func wantVaultWait(t *testing.T, r *pollRepo, h *Handle) {
	t.Helper()
	pos, err := Position(context.Background(), r.s, h.Run().ID)
	if run := stateOf(t, r, h); err != nil || pos != 0 || run.State != Queued || run.Reason != ReasonVaultLocked || run.Variables != nil {
		t.Fatalf("run %s at %d, err %v", show(run), pos, err)
	}
}

// wantLastInQueue checks a queue of a running run, next with the first place, and waiting, which waits for the vault.
func wantLastInQueue(t *testing.T, s *core.Store, next, waiting *Handle) {
	t.Helper()
	q, err := Queue(context.Background(), s)
	if err != nil || len(q) != 3 || q[1].ID != next.Run().ID || q[1].Position != 1 || q[2].ID != waiting.Run().ID || q[2].Position != 0 {
		t.Fatalf("queue %+v, err %v", q, err)
	}
	list := QueueList(q, false)
	if !slices.Contains(list.Columns, "reason") || list.Rows[2]["reason"] != ReasonVaultLocked {
		t.Fatalf("list %+v", list)
	}
	if slices.Contains(QueueList(q[:2], false).Columns, "reason") {
		t.Fatal("a queue without a wait for the vault has the column reason")
	}
}

func TestAnAutomaticRunWaitsForTheVault(t *testing.T) {
	secret := newSecret()
	r, v := vaultSetup(t, secret)
	out := useStatusCommand(t, r.s, "")
	waiting := r.next(t, "refs/heads/main")
	wantVaultWait(t, r, waiting)

	// Runs queued later get the only place, one after the other.
	first, second := startOther(t, r.s, "slow"), startOther(t, r.s, "ok")
	if a, b := first.Run(), second.Run(); a.State != Running || b.State != Queued || b.Position != 1 {
		t.Fatalf("runs %s and %s", show(a), show(b))
	}
	wantLastInQueue(t, r.s, second, waiting)
	_, before := v.counts()
	testwait.Until(t, 10*time.Second, "the run to ask again", func() bool { _, n := v.counts(); return n > before })

	// With its values the run gets the place of the time it was queued, and keeps the values once the vault locks.
	v.set(nil)
	testwait.Until(t, 10*time.Second, "the run to get its values", func() bool { return stateOf(t, r, waiting).Reason == "" })
	v.set(vault.ErrLocked)
	if q, err := Queue(context.Background(), r.s); err != nil || len(q) != 3 || q[1].ID != waiting.Run().ID || q[1].Position != 1 || q[2].Position != 2 {
		t.Fatalf("queue %+v, err %v", q, err)
	}
	first.Cancel()
	wantPassedWithValue(t, waiting)
	if n, _ := v.counts(); n != 1 {
		t.Fatalf("the open vault was asked %d times", n)
	}
	if got := reportedStates(t, out, waiting.Run().ID); got[len(got)-1] != "passed" {
		t.Fatalf("reported %v", got)
	}
	wantNowhere(t, r.s, secret)
}

func wantPassedWithValue(t *testing.T, waiting *Handle) {
	t.Helper()
	run, err := waiting.Wait()
	if err != nil || run.State != Passed || run.Reason != "" || !slices.Equal(run.Variables, []string{"TEST_KEY"}) {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if b, _ := os.ReadFile(run.Log); !strings.Contains(string(b), "key "+mask.Marker+"\n") {
		t.Fatalf("log %q", b)
	}
}

func TestARunThatWaitsForTheVaultIsCancelledLikeAnyOther(t *testing.T) {
	r, _ := vaultSetup(t, newSecret())
	older := r.next(t, "refs/heads/main")
	newer := r.next(t, "refs/heads/main")
	waitCancelled(t, older)
	wantVaultWait(t, r, newer)
	if run, err := Cancel(context.Background(), r.s, newer.Run().ID); err != nil || run.State != Cancelled || run.Reason != "" {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("the cancelled commits started %d runs", len(got))
	}
}

func TestAnotherErrorOfTheVaultEndsTheWait(t *testing.T) {
	r, v := vaultSetup(t, newSecret())
	h := r.next(t, "refs/heads/main")
	v.set(errors.New("an entry must be changed"))
	run, err := h.Wait()
	if err == nil || run.State != Failed || run.Reason != ReasonVaultFailed {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if b, _ := os.ReadFile(run.Log); !strings.Contains(string(b), "an entry must be changed") {
		t.Fatalf("log %q", b)
	}
}

// TestAStopGivesTheCommitBack stops the owner of a run that waits for the vault: the next query starts the commit again.
func TestAStopGivesTheCommitBack(t *testing.T) {
	r, v := vaultSetup(t, newSecret())
	testgit.Commit(t, r.work, "tagged", map[string]string{"a.txt": "a"})
	testgit.Run(t, r.work, "tag", "v1")
	r.push(t, "v1")
	hs := r.start(t)
	if len(hs) != 1 {
		t.Fatalf("%d runs", len(hs))
	}
	hs[0].CancelVaultWait(ReasonServiceStopped)
	if run, err := hs[0].Wait(); err != nil || run.State != Cancelled || run.Reason != ReasonServiceStopped {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	again := r.start(t)
	if len(again) != 1 || again[0].Run().Commit != hs[0].Run().Commit {
		t.Fatalf("%d runs after the stop", len(again))
	}

	// A run with its values is not touched.
	first := startOther(t, r.s, "slow")
	v.set(nil)
	testwait.Until(t, 10*time.Second, "the run to get its values", func() bool { return stateOf(t, r, again[0]).Reason == "" })
	again[0].CancelVaultWait(ReasonServiceStopped)
	first.Cancel()
	if run, err := again[0].Wait(); err != nil || run.State != Passed {
		t.Fatalf("run %s, err %v", show(run), err)
	}
}

// TestALostWaitGivesTheCommitBack leaves runs without an owner, as a crash or the end of the machine does.
func TestALostWaitGivesTheCommitBack(t *testing.T) {
	for _, c := range []struct {
		name, reason string
		state        State
		pid          any
		cancel, runs int
	}{
		{"waited for the vault", ReasonVaultLocked, Queued, nil, 0, 1},
		{"was to be cancelled", ReasonVaultLocked, Queued, nil, 1, 0},
		{"waited for a place", "", Queued, nil, 0, 1},
		{"was to be cancelled in the queue", "", Queued, nil, 1, 0},
		{"had its place but no process", "", Running, nil, 0, 1},
		{"ran", "", Running, 1 << 30, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _ := vaultSetup(t, newSecret())
			ctx := context.Background()
			p, err := r.s.FindProject(ctx, "shop")
			must(t, err)
			_, err = r.s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id, origin, watched_ref, reason, cancel_requested, pid)
				VALUES ('gone', ?, 'show', 'make', '2026-01-02T03:04:05Z', ?, ?, ?, 'poll', 'refs/heads/main', NULLIF(?, ''), ?, ?)`,
				p.ID, string(c.state), filepath.Join(r.s.Dir(), "gone.log"), testgit.Head(t, r.work), c.reason, c.cancel, c.pid)
			must(t, err)
			if run, err := Get(ctx, r.s, "gone"); err != nil || run.State != Lost || run.Reason != c.reason {
				t.Fatalf("run %s, err %v", show(run), err)
			}
			if got := r.start(t); len(got) != c.runs {
				t.Fatalf("%d runs, want %d", len(got), c.runs)
			}
		})
	}
}

// TestAStopBetweenThePlaceAndTheProcessGivesTheCommitBack stops the owner right after the budget granted the place.
func TestAStopBetweenThePlaceAndTheProcessGivesTheCommitBack(t *testing.T) {
	r, v := vaultSetup(t, newSecret())
	v.set(nil)
	startOther(t, r.s, "slow")
	h := r.next(t, "refs/heads/main")
	_, err := r.s.SQL().Exec(`UPDATE runs SET state = 'running' WHERE id = ?`, h.Run().ID)
	must(t, err)
	h.CancelWith(ReasonServiceStopped)
	if run, err := h.Wait(); err != nil || run.State != Cancelled || run.Reason != ReasonServiceStopped {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if got := r.start(t); len(got) != 1 || got[0].Run().Commit != h.Run().Commit {
		t.Fatalf("%d runs after the stop", len(got))
	}
}

// TestAStopGivesBackTheCommitOfARunInTheQueue stops the owner of an automatic run that has its values and waits for a
// place. A cancel that somebody asked for gives nothing back, also when the owner stops before it sees it.
func TestAStopGivesBackTheCommitOfARunInTheQueue(t *testing.T) {
	r, v := vaultSetup(t, newSecret())
	v.set(nil)
	startOther(t, r.s, "slow")
	h := r.next(t, "refs/heads/main")
	if run := stateOf(t, r, h); run.State != Queued || run.Reason != "" {
		t.Fatalf("run %s", show(run))
	}
	h.CancelWith(ReasonServiceStopped)
	if run, err := h.Wait(); err != nil || run.State != Cancelled || run.Reason != ReasonServiceStopped {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	again := r.start(t)
	if len(again) != 1 || again[0].Run().Commit != h.Run().Commit {
		t.Fatalf("%d runs after the stop", len(again))
	}
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("%d more runs while the commit waits", len(got))
	}

	_, err := r.s.SQL().Exec(`UPDATE runs SET cancel_requested = 1 WHERE id = ?`, again[0].Run().ID)
	must(t, err)
	again[0].CancelWith(ReasonServiceStopped)
	if run, err := again[0].Wait(); err != nil || run.State != Cancelled {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("the cancelled commit started %d runs", len(got))
	}
}

// TestACancelledRunInTheQueueGivesNothingBack covers a newer commit and a cancel somebody asked for.
func TestACancelledRunInTheQueueGivesNothingBack(t *testing.T) {
	r, v := vaultSetup(t, newSecret())
	v.set(nil)
	startOther(t, r.s, "slow")
	older := r.next(t, "refs/heads/main")
	newer := r.next(t, "refs/heads/main")
	waitCancelled(t, older)
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("the replaced commit started %d runs", len(got))
	}
	if run, err := Cancel(context.Background(), r.s, newer.Run().ID); err != nil || run.State != Cancelled || run.Reason != "" {
		t.Fatalf("run %s, err %v", show(run), err)
	}
	if got := r.start(t); len(got) != 0 {
		t.Fatalf("the cancelled commit started %d runs", len(got))
	}
}

func TestRepeatDoesNotWaitForTheVault(t *testing.T) {
	r := repeatSetup(t)
	v := useFakeVault(t, r.s, "shop", "value-of-the-first-run")
	v.set(nil)
	req := Request{Recipe: "gate", Commit: r.commit, Origin: OriginPoll, Ref: "refs/heads/main"}
	h := r.begin(t, req)
	testwait.Until(t, 20*time.Second, "the run to start", func() bool { return h.Run().State == Running })
	v.set(vault.ErrLocked)
	must(t, os.WriteFile(filepath.Join(r.s.CacheDir(h.run.ProjectID), "open"), nil, 0o600))
	run, err := h.Wait()
	must(t, err)
	r.wantOneFailure(t, run)
	if all := r.history(t); len(all) != 1 || run.Repeat != "" {
		t.Errorf("the failure waited for a repeat that needs the vault: %+v", all)
	}
}

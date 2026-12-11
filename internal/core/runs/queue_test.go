package runs

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

func setBudget(t *testing.T, s *core.Store, kv ...string) {
	t.Helper()
	changes := map[string]string{}
	for i := 0; i < len(kv); i += 2 {
		changes[kv[i]] = kv[i+1]
	}
	if _, err := SetBudget(context.Background(), s, changes); err != nil {
		t.Fatal(err)
	}
}

// startQueued starts one more run of the test binary as a child; a test must have set childEnv before.
func startQueued(t *testing.T, s *core.Store) *Handle {
	t.Helper()
	h, err := start(context.Background(), s, Run{ProjectID: "p", Recipe: "next", Runner: "just"}, t.TempDir(),
		[]string{os.Args[0], "-test.run=^$"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Cancel(); _, _ = h.Wait() })
	return h
}

func waitClosed(t *testing.T, what string, c <-chan struct{}) {
	t.Helper()
	testwait.Until(t, 20*time.Second, what, func() bool {
		select {
		case <-c:
			return true
		default:
			return false
		}
	})
}

func TestBudgetDefaultsAndChanges(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	info, err := ReadBudget(ctx, s)
	if err != nil || info.MaxRuns < 1 || info.CPUPercent != 0 || info.MemoryMB != 0 || info.Timeout != 15*time.Minute || len(info.Custom) != 0 {
		t.Fatalf("default %+v, err %v", info, err)
	}
	info, err = SetBudget(ctx, s, map[string]string{SettingRuns: "3", SettingTimeout: "90s", SettingCPU: "200"})
	if err != nil || info.MaxRuns != 3 || info.Timeout != 90*time.Second || info.CPUPercent != 200 ||
		len(info.Custom) != 3 || info.Custom[0] != SettingRuns || info.Custom[2] != SettingTimeout {
		t.Fatalf("set %+v, err %v", info, err)
	}
	checkReset(t, s)
}

func checkReset(t *testing.T, s *core.Store) {
	t.Helper()
	info, err := SetBudget(context.Background(), s, map[string]string{SettingRuns: ValueDefault})
	if err != nil || info.MaxRuns != DefaultBudget().MaxRuns || len(info.Custom) != 2 {
		t.Fatalf("reset %+v, err %v", info, err)
	}
}

func TestBudgetRefusesInvalidChanges(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	for _, bad := range []map[string]string{{SettingRuns: "0"}, {SettingTimeout: "soon"}, {SettingTimeout: "0s"}, {"speed": "1"},
		{SettingMemory: "-1"}} {
		if _, err := SetBudget(ctx, s, bad); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("%v: err %v", bad, err)
		}
	}
	// One invalid value keeps the other changes out.
	if _, err := SetBudget(ctx, s, map[string]string{SettingMemory: "512", SettingRuns: "x"}); err == nil {
		t.Fatal("invalid value accepted")
	}
	if info, _ := ReadBudget(ctx, s); info.MemoryMB != 0 {
		t.Fatalf("partial change: %+v", info)
	}
}

// TestSecondRunWaitsForTheFirst: with one place the second run is queued with its position, and starts when the
// first has ended.
func TestSecondRunWaitsForTheFirst(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "1")
	first, pids := startChildTree(t, s, "polite")
	second := startQueued(t, s)
	if r := second.Run(); r.State != Queued || r.Position != 1 {
		t.Fatalf("second %+v", r)
	}
	q, err := Queue(context.Background(), s)
	if err != nil || len(q) != 2 || q[0].ID != first.Run().ID || q[0].State != Running || q[1].State != Queued || q[1].Position != 1 {
		t.Fatalf("queue %+v, err %v", q, err)
	}
	if n, err := Position(context.Background(), s, second.Run().ID); err != nil || n != 1 {
		t.Fatalf("position %d, err %v", n, err)
	}
	first.Cancel()
	_, _ = first.Wait()
	checkTreeEnded(t, pids)
	waitClosed(t, "the second run to start", second.Begun())
	if r := second.Run(); r.State != Running || r.Position != 0 {
		t.Fatalf("second after the place was free %+v", r)
	}
}

// TestPlacesGoInTheOrderOfQueueing: a place that frees up goes to the run queued first.
func TestPlacesGoInTheOrderOfQueueing(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "1")
	first, _ := startChildTree(t, s, "polite")
	second, third := startQueued(t, s), startQueued(t, s)
	if third.Run().Position != 2 {
		t.Fatalf("third %+v", third.Run())
	}
	first.Cancel()
	waitClosed(t, "the second run to start", second.Begun())
	if r := third.Run(); r.State != Queued {
		t.Fatalf("third jumped the queue: %+v", r)
	}
}

func TestCancelOfQueuedRunFromAnotherProcess(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "1")
	startChildTree(t, s, "polite")
	second := startQueued(t, s)
	r, err := Cancel(context.Background(), s, second.Run().ID)
	if err != nil || r.State != Cancelled {
		t.Fatalf("run %+v, err %v", r, err)
	}
	if got, err := second.Wait(); err != nil || got.State != Cancelled {
		t.Fatalf("wait %+v, err %v", got, err)
	}
}

func TestCancelOfQueuedRunByItsOwner(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "1")
	startChildTree(t, s, "polite")
	second := startQueued(t, s)
	second.Cancel()
	if got, err := second.Wait(); err != nil || got.State != Cancelled {
		t.Fatalf("wait %+v, err %v", got, err)
	}
}

// TestRunWithoutOwnerHoldsNoPlace: a running and a queued run whose process is gone do not block the queue.
func TestRunWithoutOwnerHoldsNoPlace(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "1")
	for _, state := range []string{"running", "queued"} {
		if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
			VALUES (?, 'p', 'test', 'just', '2026-01-02T03:04:05Z', ?, '/x.log')`, "gone-"+state, state); err != nil {
			t.Fatal(err)
		}
	}
	startChildTree(t, s, "polite") // fails the test if it had to wait
	for _, id := range []string{"gone-running", "gone-queued"} {
		if r, err := Get(context.Background(), s, id); err != nil || r.State != Lost {
			t.Fatalf("%s: %+v, err %v", id, r, err)
		}
	}
}

func TestTimeEndsTheRun(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingTimeout, "1s")
	h, pids := startChildTree(t, s, "polite")
	waitClosed(t, "the end of the run", h.Done())
	r, err := h.Wait()
	if err != nil || r.State != Failed || r.Reason != ReasonTimeout {
		t.Fatalf("run %+v, err %v", r, err)
	}
	checkTreeEnded(t, pids)
	if got, err := Get(context.Background(), s, r.ID); err != nil || got.Reason != ReasonTimeout {
		t.Fatalf("stored %+v, err %v", got, err)
	}
}

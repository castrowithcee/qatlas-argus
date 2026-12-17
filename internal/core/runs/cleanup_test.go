package runs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// cleanupMakefile has a cleanup recipe that notes the run in a file of the directory it runs in, one that
// fails and one that hangs.
const cleanupMakefile = "ok:\n\t@echo ok\n\nbad:\n\t@exit 3\n\nslow:\n\t@sleep 30\n\n" +
	"down:\n\t@echo \"$(QARGUS_RUN) $(QARGUS_RUN_SLUG) $(QARGUS_PROJECT) $(QARGUS_RECIPE)\" >> cleanup.out\n\n" +
	"napping:\n\t@sleep 1\n\nfailing:\n\t@echo cleanup-went-wrong; exit 5\n\nhanging:\n\t@sleep 30\n"

// cleanupProject adds the project with the cleanup recipe set and returns it.
func cleanupProject(t *testing.T, s *core.Store, recipe string) core.Project {
	t.Helper()
	project(t, s, "make", "Makefile", cleanupMakefile)
	if _, err := s.SetCleanupRecipe(context.Background(), "shop", recipe); err != nil {
		t.Fatal(err)
	}
	p, err := s.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// cleanups are the lines the cleanup recipe wrote.
func cleanups(t *testing.T, p core.Project) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(p.Path, "cleanup.out"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestCleanupRunsAfterEveryEnd(t *testing.T) {
	for _, c := range []struct {
		name, recipe string
		timeout      bool
		cancel       bool
		state        State
	}{
		{"passed", "ok", false, false, Passed},
		{"failed", "bad", false, false, Failed},
		{"cancelled", "slow", false, true, Cancelled},
		{"timeout", "slow", true, false, Failed},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := openStore(t)
			p := cleanupProject(t, s, "down")
			if c.timeout {
				setBudget(t, s, SettingTimeout, "1s")
			}
			h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: c.recipe})
			if err != nil {
				t.Fatal(err)
			}
			if c.cancel {
				<-h.Begun()
				h.Cancel()
			}
			r, err := h.Wait()
			if err != nil || r.State != c.state || r.Notice != "" {
				t.Fatalf("run %s, err %v", show(r), err)
			}
			want := r.ID + " r" + r.ID + " shop " + c.recipe
			if got := cleanups(t, p); len(got) != 1 || got[0] != want {
				t.Fatalf("cleanups %q, want %q", got, want)
			}
			if _, err := os.Stat(tmpDir(s, r.ID)); !os.IsNotExist(err) {
				t.Fatalf("the temporary directory is left: %v", err)
			}
		})
	}
}

func TestFailingCleanupOnlyLeavesANotice(t *testing.T) {
	s := openStore(t)
	cleanupProject(t, s, "failing")
	r, out := runToEnd(t, s, "ok")
	if r.State != Passed || r.ExitCode == nil || *r.ExitCode != 0 || r.Notice != NoticeCleanupFailed {
		t.Fatalf("run %s", show(r))
	}
	if !strings.Contains(out, "cleanup-went-wrong") || !strings.Contains(out, "cleanup recipe failing failed") {
		t.Fatalf("log %q", out)
	}
	got, err := Get(context.Background(), s, r.ID)
	if err != nil || got.Notice != NoticeCleanupFailed || NoticeText(got.Notice) == got.Notice {
		t.Fatalf("stored %s, err %v", show(got), err)
	}
}

func TestCleanupIsEndedAfterItsTimeLimit(t *testing.T) {
	old := cleanupTimeout
	cleanupTimeout = testwait.Scaled(500 * time.Millisecond)
	t.Cleanup(func() { cleanupTimeout = old })
	s := openStore(t)
	cleanupProject(t, s, "hanging")
	r, out := runToEnd(t, s, "ok")
	if r.State != Passed || r.Notice != NoticeCleanupFailed || !strings.Contains(out, "time limit") {
		t.Fatalf("run %s, log %q", show(r), out)
	}
}

// lostRun inserts a running run of the project whose owner is gone, with its log and temporary directory.
func lostRun(t *testing.T, s *core.Store, p core.Project, id, commit string) string {
	t.Helper()
	log := filepath.Join(s.Dir(), "logs", id+".log")
	for _, d := range []string{filepath.Dir(log), tmpDir(s, id)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(log, []byte("first output\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id)
		VALUES (?, ?, 'ok', 'make', '2026-01-02T03:04:05Z', 'running', ?, ?)`, id, p.ID, log, commit); err != nil {
		t.Fatal(err)
	}
	return log
}

func TestLostRunCleanupIsNotedByReadersAndCaughtUpByTheNextRun(t *testing.T) {
	s := openStore(t)
	p := cleanupProject(t, s, "down")
	log := lostRun(t, s, p, "gone", "")
	ctx := context.Background()
	for _, read := range []func() error{
		func() error { _, err := Get(ctx, s, "gone"); return err },
		func() error { _, err := Queue(ctx, s); return err },
	} {
		if err := read(); err != nil {
			t.Fatal(err)
		}
	}
	if got := cleanups(t, p); len(got) != 0 {
		t.Fatalf("a reading command ran the cleanup: %q", got)
	}
	if r, _ := Get(ctx, s, "gone"); r.State != Lost || cleanupPending(ctx, s, "gone") != "down" {
		t.Fatalf("run %s, pending %q", show(r), cleanupPending(ctx, s, "gone"))
	}
	if _, err := os.Stat(tmpDir(s, "gone")); err != nil {
		t.Fatalf("the temporary directory of the lost run went: %v", err)
	}
	next, _ := runToEnd(t, s, "ok")
	if got := cleanups(t, p); len(got) != 2 || got[0] != "gone rgone shop ok" || got[1] != next.ID+" r"+next.ID+" shop ok" {
		t.Fatalf("cleanups %q", got)
	}
	// Once only: the second run cleans up after itself and nothing more.
	runToEnd(t, s, "ok")
	if got := cleanups(t, p); len(got) != 3 {
		t.Fatalf("cleanups after the second run %q", got)
	}
	if b, _ := os.ReadFile(log); !strings.HasPrefix(string(b), "first output\n") || !strings.Contains(string(b), "cleanup recipe down runs now") {
		t.Fatalf("log of the lost run %q", b)
	}
	if _, err := os.Stat(tmpDir(s, "gone")); !os.IsNotExist(err) {
		t.Fatalf("the temporary directory of the lost run is left: %v", err)
	}
}

func TestLostRunCleanupIsCaughtUpOnceAtServiceStart(t *testing.T) {
	s := openStore(t)
	p := cleanupProject(t, s, "down")
	// The checkout of a run on a commit is gone: the cleanup runs in the project directory, and says so.
	log := lostRun(t, s, p, "gone", strings.Repeat("a", 40))
	if _, err := Get(context.Background(), s, "gone"); err != nil {
		t.Fatal(err)
	}
	CleanupLost(context.Background(), s, "")
	CleanupLost(context.Background(), s, "")
	if got := cleanups(t, p); len(got) != 1 {
		t.Fatalf("cleanups %q", got)
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "checkout of the run is gone") {
		t.Fatalf("log %q", b)
	}
}

func TestLostRunWithoutCleanupRecipeLosesItsTmpDirAtOnce(t *testing.T) {
	s := openStore(t)
	p := cleanupProject(t, s, "")
	lostRun(t, s, p, "gone", "")
	if _, err := Get(context.Background(), s, "gone"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tmpDir(s, "gone")); !os.IsNotExist(err) || cleanupPending(context.Background(), s, "gone") != "" {
		t.Fatalf("temporary directory: %v", err)
	}
}

func TestCancelWaitsForTheCleanupOfARun(t *testing.T) {
	oldGrace, oldSlack := grace, cancelSlack
	grace, cancelSlack = 200*time.Millisecond, 100*time.Millisecond
	t.Cleanup(func() { grace, cancelSlack = oldGrace, oldSlack })
	oldTimeout := cleanupTimeout
	cleanupTimeout = testwait.Scaled(10 * time.Second)
	t.Cleanup(func() { cleanupTimeout = oldTimeout })
	s := openStore(t)
	cleanupProject(t, s, "napping")
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "slow"})
	if err != nil {
		t.Fatal(err)
	}
	<-h.Begun()
	// The cleanup naps longer than grace and slack together, which would end a Cancel that did not wait for it.
	r, err := Cancel(context.Background(), s, h.Run().ID)
	if err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
}

func TestBudgetLimitsAreThoseInForce(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingCPU, "150", SettingMemory, "512")
	if got := budgetLimits(context.Background(), s); got != (Limits{CPUPercent: 150, MemoryMB: 512}) {
		t.Fatalf("limits %+v", got)
	}
}

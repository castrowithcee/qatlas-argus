package runs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// The test binary doubles as the processes of a run: childEnv selects the part, pidsEnv names the folder each
// process writes its process id into.
const (
	childEnv = "QARGUS_RUNS_TEST_CHILD"
	pidsEnv  = "QARGUS_RUNS_TEST_PIDS"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == vault.ServeCommand && os.Args[2] == vault.ServeVerb {
		os.Exit(vaultChild())
	}
	if len(os.Args) > 2 && os.Args[1] == core.GitCredentialCommand {
		if core.AnswerGitCredential(context.Background(), os.Args[2], os.Stdin, os.Stdout) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if out := os.Getenv(statusOutEnv); out != "" {
		os.Exit(statusChild(out))
	}
	if part := os.Getenv(childEnv); part != "" {
		os.Exit(child(part))
	}
	os.Exit(m.Run())
}

// child is a runner that starts a grandchild and waits; "stubborn" also ignores the polite signal, in both.
func child(part string) int {
	if strings.HasPrefix(part, "stubborn") {
		signal.Ignore(syscall.SIGTERM)
	}
	dir := os.Getenv(pidsEnv)
	name := "child"
	if strings.HasSuffix(part, "-grandchild") {
		name = "grandchild"
	} else {
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), childEnv+"="+part+"-grandchild")
		if err := cmd.Start(); err != nil {
			println("grandchild:", err.Error())
			return 1
		}
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		return 1
	}
	time.Sleep(time.Hour)
	return 0
}

// show prints a run with its exit code as a value, not as the pointer %+v would print.
func show(r Run) string {
	code := "none"
	if r.ExitCode != nil {
		code = strconv.Itoa(*r.ExitCode)
	}
	return fmt.Sprintf("%+v exit=%s", r, code)
}

func openStore(t *testing.T) *core.Store {
	t.Helper()
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// startTree starts the test binary as a run whose runner starts a grandchild, and returns both process ids.
func startChildTree(t *testing.T, s *core.Store, part string) (*Handle, []int) {
	t.Helper()
	pids := t.TempDir()
	t.Setenv(childEnv, part)
	t.Setenv(pidsEnv, pids)
	h, err := start(context.Background(), s, Run{ProjectID: "p", Recipe: "tree", Runner: "just"}, t.TempDir(),
		[]string{os.Args[0], "-test.run=^$"})
	if err != nil {
		t.Fatal(err)
	}
	// Whatever the test does, no process of the run outlives it.
	t.Cleanup(func() { h.Cancel(); _, _ = h.Wait() })
	var out []int
	for _, name := range []string{"child", "grandchild"} {
		testwait.Until(t, 10*time.Second, name+" to start", func() bool {
			b, err := os.ReadFile(filepath.Join(pids, name))
			pid, _ := strconv.Atoi(string(b))
			if err == nil && pid > 0 {
				out = append(out, pid)
				return true
			}
			return false
		})
	}
	return h, out
}

func checkTreeEnded(t *testing.T, pids []int) {
	t.Helper()
	for _, pid := range pids {
		testwait.Until(t, 10*time.Second, "process "+strconv.Itoa(pid)+" to end", func() bool { return gone(pid) })
	}
}

func TestCancelEndsGrandchildren(t *testing.T) {
	s := openStore(t)
	h, pids := startChildTree(t, s, "polite")
	h.Cancel()
	r, err := h.Wait()
	if err != nil || r.State != Cancelled || r.Ended.IsZero() {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	checkTreeEnded(t, pids)
}

func TestCancelKillsWhatIgnoresTheSignal(t *testing.T) {
	old := grace
	grace = 200 * time.Millisecond
	t.Cleanup(func() { grace = old })
	s := openStore(t)
	h, pids := startChildTree(t, s, "stubborn")
	h.Cancel()
	if r, err := h.Wait(); err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	checkTreeEnded(t, pids)
}

func TestCancelWithRecordsReason(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "1")
	h, pids := startChildTree(t, s, "polite")
	queued := startQueued(t, s)
	if r := queued.Run(); r.State != Queued {
		t.Fatalf("second run %s, want queued", show(r))
	}
	for _, x := range []*Handle{queued, h} {
		x.CancelWith(ReasonServiceStopped)
		if r, err := x.Wait(); err != nil || r.State != Cancelled || r.Reason != ReasonServiceStopped {
			t.Fatalf("run %s, err %v", show(r), err)
		}
	}
	checkTreeEnded(t, pids)
}

// TestCancelFromAnotherProcess asks for the cancel through the database, as `qargus test cancel` does.
func TestCancelFromAnotherProcess(t *testing.T) {
	s := openStore(t)
	h, pids := startChildTree(t, s, "polite")
	r, err := Cancel(context.Background(), s, h.Run().ID)
	if err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	checkTreeEnded(t, pids)
	if _, err := Cancel(context.Background(), s, h.Run().ID); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("second cancel: %v", err)
	}
	if _, err := Cancel(context.Background(), s, "nope"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("unknown run: %v", err)
	}
}

func TestRunWithoutOwnerIsLost(t *testing.T) {
	s := openStore(t)
	insert := func(id string) {
		_, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
			VALUES (?, 'p', 'test', 'just', '2026-01-02T03:04:05Z', 'running', '/x.log')`, id)
		if err != nil {
			t.Fatal(err)
		}
	}
	insert("gone")
	insert("held")
	if err := os.MkdirAll(filepath.Join(s.Dir(), "runs"), 0o700); err != nil {
		t.Fatal(err)
	}
	held, err := os.OpenFile(lockPath(s, "held"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = held.Close() })
	if ok, err := tryLock(held); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if r, err := Get(context.Background(), s, "gone"); err != nil || r.State != Lost || r.Ended.IsZero() {
		t.Fatalf("gone: %s, err %v", show(r), err)
	}
	if r, err := Get(context.Background(), s, "held"); err != nil || r.State != Running {
		t.Fatalf("held: %s, err %v", show(r), err)
	}
	_ = unlock(held)
	if r, _ := Get(context.Background(), s, "held"); r.State != Lost {
		t.Fatalf("released: %s", show(r))
	}
}

func TestTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	if err := os.WriteFile(path, []byte("one\ntwo\r\n10%\r50%\r100%\nlast\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Tail(path, 3)
	if err != nil || strings.Join(got, "|") != "two|100%|last" {
		t.Fatalf("got %q, err %v", got, err)
	}
}

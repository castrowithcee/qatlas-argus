package runs

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
	"github.com/castrowithcee/qatlas-kit/redact"
)

// The test binary doubles as the status command: statusOutEnv names the file each call appends its environment
// to, statusModeEnv makes it fail ("fail") or hang ("hang").
const (
	statusOutEnv  = "QARGUS_RUNS_TEST_STATUS_OUT"
	statusModeEnv = "QARGUS_RUNS_TEST_STATUS_MODE"
	testSecretEnv = "QARGUS_RUNS_TEST_API_TOKEN"
)

// statusChild writes the variables of the run, the working directory and a block end to out, prints the secret
// the test planted, and then ends as the mode says.
func statusChild(out string) int {
	if os.Getenv(statusModeEnv) == "slowqueued" && os.Getenv("QARGUS_STATE") == "queued" {
		time.Sleep(300 * time.Millisecond) // later than the call for running would be, if it did not wait
	}
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return 9
	}
	wd, _ := os.Getwd()
	_, _ = f.WriteString("CWD=" + wd + "\n")
	for _, v := range statusVars {
		if val, ok := os.LookupEnv(v); ok {
			_, _ = f.WriteString(v + "=" + val + "\n")
		}
	}
	_, _ = f.WriteString("--\n")
	_ = f.Close()
	println("token is " + os.Getenv(testSecretEnv))
	switch os.Getenv(statusModeEnv) {
	case "fail":
		return 4
	case "hang":
		time.Sleep(time.Hour)
	}
	return 0
}

// useStatusCommand gives the project the test binary as its status command and returns the file it reports to.
func useStatusCommand(t *testing.T, s *core.Store, mode string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "calls")
	t.Setenv(statusOutEnv, out)
	t.Setenv(statusModeEnv, mode)
	t.Setenv(testSecretEnv, "s3cr3t-value-123")
	// Set directly: the path of the test binary may hold a space, which SetStatusCommand refuses.
	if _, err := s.SQL().Exec(`UPDATE projects SET status_command = ?`, os.Args[0]); err != nil {
		t.Fatal(err)
	}
	return out
}

// reportQueued makes the project call its status command with queued as well.
func reportQueued(t *testing.T, s *core.Store) {
	t.Helper()
	if _, err := s.SQL().Exec(`UPDATE projects SET status_queued = 1`); err != nil {
		t.Fatal(err)
	}
}

// states are the states of the calls, in the order they were made.
func states(all []map[string]string) []string {
	var out []string
	for _, c := range all {
		out = append(out, c["QARGUS_STATE"])
	}
	return out
}

// calls reads the calls the status command recorded, one map of variables each.
func calls(t *testing.T, out string) []map[string]string {
	t.Helper()
	b, err := os.ReadFile(out)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var all []map[string]string
	for _, block := range strings.Split(string(b), "--\n") {
		if strings.TrimSpace(block) == "" {
			continue
		}
		m := map[string]string{}
		for _, line := range strings.Split(strings.TrimSpace(block), "\n") {
			k, v, _ := strings.Cut(line, "=")
			m[k] = v
		}
		all = append(all, m)
	}
	return all
}

func startOf(t *testing.T, s *core.Store, recipe, commit string) *Handle {
	t.Helper()
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: recipe, Commit: commit})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestStatusCommandGetsStartAndEnd(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	out := useStatusCommand(t, s, "")
	h := startOf(t, s, "show", branch)
	r, err := h.Wait()
	if err != nil || r.State != Passed || r.Notice != "" {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	got := calls(t, out)
	if len(got) != 2 || got[0]["QARGUS_STATE"] != "running" || got[1]["QARGUS_STATE"] != "passed" {
		t.Fatalf("calls %v", got)
	}
	if _, ok := got[0]["QARGUS_EXIT_CODE"]; ok || got[1]["QARGUS_EXIT_CODE"] != "0" {
		t.Fatalf("exit codes %v", got)
	}
	for _, c := range got {
		checkCall(t, s, c, r, branch)
	}
	log, _ := os.ReadFile(r.Log)
	if !strings.Contains(string(log), "status command") || strings.Contains(string(log), "s3cr3t-value-123") ||
		!strings.Contains(string(log), redact.Marker) {
		t.Fatalf("log %q", log)
	}
}

// checkCall checks the variables every call of a run of the recipe show gets.
func checkCall(t *testing.T, s *core.Store, c map[string]string, r Run, commit string) {
	t.Helper()
	want := map[string]string{"QARGUS_PROJECT": "shop", "QARGUS_RECIPE": "show", "QARGUS_RUN": r.ID, "QARGUS_COMMIT": commit}
	for k, v := range want {
		if c[k] != v {
			t.Errorf("%s = %q, want %q", k, c[k], v)
		}
	}
	if !strings.Contains(c["QARGUS_REMOTE_URL"], "remote.git") || !strings.Contains(c["QARGUS_DESCRIPTION"], "show") {
		t.Errorf("call %v", c)
	}
	if a, b := evalDir(t, c["CWD"]), evalDir(t, s.Dir()); a != b {
		t.Errorf("working directory %q, want %q", a, b)
	}
}

func evalDir(t *testing.T, p string) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestStatusCommandGetsTheEndStateAndExitCode(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	out := useStatusCommand(t, s, "")
	r, err := startOf(t, s, "red", branch).Wait()
	if err != nil || r.State != Failed {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	got := calls(t, out)
	if len(got) != 2 || got[1]["QARGUS_STATE"] != "failed" || got[1]["QARGUS_EXIT_CODE"] != "2" {
		t.Fatalf("calls %v", got)
	}
}

func TestRunWithoutCommitDoesNotCallTheStatusCommand(t *testing.T) {
	s := openStore(t)
	commitSetup(t, s)
	out := useStatusCommand(t, s, "")
	if r, _ := runToEnd(t, s, "show"); r.State != Passed || r.Notice != "" {
		t.Fatalf("run %s", show(r))
	}
	if got := calls(t, out); len(got) != 0 {
		t.Fatalf("calls %v", got)
	}
}

func TestCancelInTheQueueReportsCancelled(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	setBudget(t, s, SettingRuns, "1")
	first := startOf(t, s, "slow", branch)
	<-first.Begun()
	out := useStatusCommand(t, s, "")
	// After useStatusCommand, so the cancel ends the run while the status command still has its environment.
	t.Cleanup(func() { first.Cancel(); _, _ = first.Wait() })
	second := startOf(t, s, "show", branch)
	second.Cancel()
	r, err := second.Wait()
	if err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	// The start call of the first run may come after the command was set; only the calls of the second count.
	var got []map[string]string
	for _, c := range calls(t, out) {
		if c["QARGUS_RUN"] == r.ID {
			got = append(got, c)
		}
	}
	if len(got) != 1 || got[0]["QARGUS_STATE"] != "cancelled" {
		t.Fatalf("calls %v", got)
	}
	if _, ok := got[0]["QARGUS_EXIT_CODE"]; ok {
		t.Fatalf("exit code in %v", got[0])
	}
}

func TestLostRunReportsLost(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	p, err := s.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "gone.log")
	if err := os.WriteFile(log, []byte("start\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path, commit_id)
		VALUES ('gone', ?, 'show', 'make', '2026-01-02T03:04:05Z', 'running', ?, ?)`, p.ID, log, branch); err != nil {
		t.Fatal(err)
	}
	out := useStatusCommand(t, s, "")
	if r, err := Get(context.Background(), s, "gone"); err != nil || r.State != Lost {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	got := calls(t, out)
	if len(got) != 1 || got[0]["QARGUS_STATE"] != "lost" || got[0]["QARGUS_RUN"] != "gone" {
		t.Fatalf("calls %v", got)
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "status command") {
		t.Fatalf("log %q", b)
	}
	// A second look finds the run lost already and calls nothing more.
	if _, err := Get(context.Background(), s, "gone"); err != nil || len(calls(t, out)) != 1 {
		t.Fatalf("calls %v, err %v", calls(t, out), err)
	}
}

func TestFailingAndHangingStatusCommandLeaveTheRunAlone(t *testing.T) {
	for _, mode := range []string{"fail", "hang"} {
		t.Run(mode, func(t *testing.T) {
			old := statusTimeout
			statusTimeout = testwait.Scaled(500 * time.Millisecond)
			t.Cleanup(func() { statusTimeout = old })
			s := openStore(t)
			branch, _, _ := commitSetup(t, s)
			out := useStatusCommand(t, s, mode)
			r, err := startOf(t, s, "red", branch).Wait()
			if err != nil || r.State != Failed || r.ExitCode == nil || *r.ExitCode != 2 || r.Notice != NoticeStatusCommandFailed {
				t.Fatalf("run %s, err %v", show(r), err)
			}
			if got := calls(t, out); len(got) != 2 {
				t.Fatalf("calls %v, want one for the start and one for the end", got)
			}
			if got, err := Get(context.Background(), s, r.ID); err != nil || got.Notice != NoticeStatusCommandFailed || got.State != Failed {
				t.Fatalf("stored %s, err %v", show(got), err)
			}
			if log, _ := os.ReadFile(r.Log); !strings.Contains(string(log), "failed") {
				t.Fatalf("log %q", log)
			}
		})
	}
}

func TestStatusCommandGetsQueuedBeforeRunningAtOnce(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	out := useStatusCommand(t, s, "slowqueued")
	reportQueued(t, s)
	r, err := startOf(t, s, "show", branch).Wait()
	if err != nil || r.State != Passed {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	got := calls(t, out)
	if want := []string{"queued", "running", "passed"}; !slices.Equal(states(got), want) {
		t.Fatalf("states %v, want %v", states(got), want)
	}
	if _, ok := got[0]["QARGUS_EXIT_CODE"]; ok {
		t.Fatalf("exit code in %v", got[0])
	}
	checkCall(t, s, got[0], r, branch)
}

func TestStatusCommandGetsQueuedThenCancelledInTheQueue(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	setBudget(t, s, SettingRuns, "1")
	first := startOf(t, s, "slow", branch)
	<-first.Begun()
	out := useStatusCommand(t, s, "slowqueued")
	reportQueued(t, s)
	t.Cleanup(func() { first.Cancel(); _, _ = first.Wait() })
	second := startOf(t, s, "show", branch)
	second.Cancel()
	r, err := second.Wait()
	if err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	var got []map[string]string
	for _, c := range calls(t, out) {
		if c["QARGUS_RUN"] == r.ID {
			got = append(got, c)
		}
	}
	if want := []string{"queued", "cancelled"}; !slices.Equal(states(got), want) {
		t.Fatalf("states %v, want %v", states(got), want)
	}
}

func TestStatusCommandGetsNoQueuedWithoutTheSetting(t *testing.T) {
	s := openStore(t)
	branch, _, _ := commitSetup(t, s)
	out := useStatusCommand(t, s, "")
	if r, err := startOf(t, s, "show", branch).Wait(); err != nil || r.State != Passed {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	if got := states(calls(t, out)); !slices.Equal(got, []string{"running", "passed"}) {
		t.Fatalf("states %v", got)
	}
}

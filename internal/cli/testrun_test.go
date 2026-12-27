package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

const testMakefile = "green:\n\t@echo all good\n\nred:\n\t@echo broken >&2; exit 3\n\nslow:\n\t@sleep 60\n"

// makeProject adds the project "shop" with testMakefile; it skips the test without make and sleep.
func makeProject(t *testing.T) string {
	t.Helper()
	for _, tool := range []string{"make", "sleep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	dir := setup(t)
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte(testMakefile), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatalf("add: %s", errOut)
	}
	return dir
}

func decodeRun(t *testing.T, out string) map[string]any {
	t.Helper()
	var r map[string]any
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("summary %q: %v", out, err)
	}
	return r
}

func TestTestRunGreenAndRed(t *testing.T) {
	makeProject(t)
	code, out, errOut := run(t, "--output", "json", "test", "run", "shop", "green")
	if r := decodeRun(t, out); code != 0 || r["state"] != "passed" || r["exit_code"] != 0.0 || r["runner"] != "make" ||
		!strings.Contains(errOut, "all good") || !strings.Contains(errOut, "qargus: run "+r["id"].(string)+" started") {
		t.Fatalf("green: code %d, out %q, err %q", code, out, errOut)
	}
	code, out, errOut = run(t, "--output", "json", "test", "run", "shop", "red")
	if r := decodeRun(t, out); code != 2 || r["state"] != "failed" || r["exit_code"] != 2.0 || !strings.Contains(errOut, "broken") {
		t.Fatalf("red: code %d, out %q, err %q", code, out, errOut)
	}
}

func TestTestRunRefusals(t *testing.T) {
	makeProject(t)
	for _, args := range [][]string{{"shop"}, {"shop", "green", "extra"}, {"shop", "green", "--keep-going"}} {
		if code, _, _ := run(t, append([]string{"test", "run"}, args...)...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	if code, _, errOut := run(t, "test", "run", "shop", "deploy"); code != 1 || !strings.Contains(errOut, "qargus test recipes") {
		t.Errorf("unknown recipe: code %d, err %q", code, errOut)
	}
	if code, _, errOut := run(t, "test", "cancel", "nope"); code != 1 || !strings.Contains(errOut, "not-found") {
		t.Errorf("unknown run: code %d, err %q", code, errOut)
	}
}

// startSlow runs the slow recipe in the background and returns the id of the run and the exit code of qargus.
func startSlow(t *testing.T) (string, <-chan int) {
	t.Helper()
	done := make(chan int, 1)
	go func() {
		var out, errOut bytes.Buffer
		done <- Run([]string{"test", "run", "shop", "slow"}, &out, &errOut)
	}()
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	var id string
	testwait.Until(t, 10*time.Second, "the run to start", func() bool {
		return s.SQL().QueryRow(`SELECT id FROM runs WHERE state = 'running' AND pid IS NOT NULL`).Scan(&id) == nil
	})
	return id, done
}

func waitExit(t *testing.T, done <-chan int) int {
	t.Helper()
	select {
	case code := <-done:
		return code
	case <-time.After(testwait.Scaled(20 * time.Second)):
		t.Fatal("qargus test run did not end")
	}
	return 0
}

func TestTestCancelFromAnotherCommand(t *testing.T) {
	makeProject(t)
	id, done := startSlow(t)
	code, out, errOut := run(t, "--output", "json", "test", "cancel", id)
	if r := decodeRun(t, out); code != 0 || r["state"] != "cancelled" {
		t.Fatalf("cancel: code %d, out %q, err %q", code, out, errOut)
	}
	if code := waitExit(t, done); code != exitCancelled {
		t.Fatalf("run exited %d, want %d", code, exitCancelled)
	}
}

func TestTestRunCancelsOnInterrupt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot send itself Ctrl+C on Windows; the core tests cover the end of the job")
	}
	makeProject(t)
	_, done := startSlow(t)
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	// The run has registered for the signal before its row exists, so the signal cannot end the test binary.
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if code := waitExit(t, done); code != exitCancelled {
		t.Fatalf("run exited %d, want %d", code, exitCancelled)
	}
}

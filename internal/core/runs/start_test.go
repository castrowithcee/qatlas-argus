package runs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// project adds a project whose task runner file is content, and skips the test without the runner.
func project(t *testing.T, s *core.Store, runner, file, content string) {
	t.Helper()
	if _, err := exec.LookPath(runner); err != nil {
		t.Skip(runner + " is not installed")
	}
	dir := filepath.Join(t.TempDir(), "shop")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProject(context.Background(), dir, "shop"); err != nil {
		t.Fatal(err)
	}
}

func runToEnd(t *testing.T, s *core.Store, recipe string, args ...string) (Run, string) {
	t.Helper()
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: recipe, Args: args})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := h.Follow(&out); err != nil {
		t.Fatal(err)
	}
	r, err := h.Wait()
	if err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile(r.Log)
	if err != nil || string(log) != out.String() {
		t.Fatalf("log %q, followed %q, err %v", log, out.String(), err)
	}
	return r, out.String()
}

func TestMakeGreenAndRed(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "green:\n\t@echo all good $(V)\n\nred:\n\t@echo broken >&2; exit 3\n")
	r, out := runToEnd(t, s, "green", "V=-n")
	if r.State != Passed || r.ExitCode == nil || *r.ExitCode != 0 || r.Runner != "make" || !strings.Contains(out, "all good -n") {
		t.Fatalf("green: %+v, output %q", r, out)
	}
	if r.Ended.Before(r.Started) || r.Project != "shop" || r.PID == 0 {
		t.Fatalf("green: %+v", r)
	}
	r, out = runToEnd(t, s, "red")
	if r.State != Failed || r.ExitCode == nil || *r.ExitCode == 0 || !strings.Contains(out, "broken") {
		t.Fatalf("red: %+v, output %q", r, out)
	}
	checkPrivateLog(t, s, r)
}

func checkPrivateLog(t *testing.T, s *core.Store, r Run) {
	t.Helper()
	info, err := os.Stat(r.Log)
	if err != nil || filepath.Dir(r.Log) != filepath.Join(s.Dir(), "logs") {
		t.Fatalf("log %q: %v", r.Log, err)
	}
	// Windows gives the file the permissions of the user profile.
	if mode := info.Mode().Perm(); mode&0o077 != 0 && runtime.GOOS != "windows" {
		t.Fatalf("log mode %o", mode)
	}
}

func TestJustPassesArgumentsAsTheyAre(t *testing.T) {
	s := openStore(t)
	project(t, s, "just", "justfile", "red *args:\n    @echo \"got {{args}}\"; exit 4\n")
	r, out := runToEnd(t, s, "red", "--verbose", "--justfile")
	if r.State != Failed || r.ExitCode == nil || *r.ExitCode != 4 || !strings.Contains(out, "got --verbose --justfile") {
		t.Fatalf("run %+v, exit %v, output %q", r, r.ExitCode, out)
	}
}

func TestStartRefusesUnknownRecipe(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "green:\n\t@echo ok\n")
	if _, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "deploy"}); !errors.Is(err, ErrNoRecipe) {
		t.Fatalf("err %v", err)
	}
	var n int
	if err := s.SQL().QueryRow(`SELECT count(*) FROM runs`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("runs %d, err %v", n, err)
	}
}

package cli

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// commitProject adds the project "shop" whose remote origin is a local bare repository holding one commit of
// main with the recipe show. It returns the commit and a commit only a fork holds.
func commitProject(t *testing.T) (branch, foreign string) {
	t.Helper()
	branch, foreign, _, _ = commitProjectAt(t)
	return branch, foreign
}

// commitProjectAt is commitProject with the clone the commits come from and the path of the remote.
func commitProjectAt(t *testing.T) (branch, foreign, work, remote string) {
	t.Helper()
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	data := t.TempDir()
	t.Setenv("QARGUS_DATA_DIR", filepath.Join(data, "data"))
	work = t.TempDir()
	testgit.Init(t, work)
	testgit.Commit(t, work, "one", map[string]string{"Makefile": "show:\n\t@echo from-commit\n"})
	branch = testgit.Head(t, work)
	remote = filepath.Join(t.TempDir(), "remote.git")
	testgit.Run(t, work, "init", "-q", "--bare", remote)
	testgit.Run(t, work, "push", "-q", remote, "main")
	testgit.Commit(t, work, "fork only", map[string]string{"x.txt": "x"})
	foreign = testgit.Head(t, work)
	dir := filepath.Join(t.TempDir(), "shop")
	testgit.Run(t, t.TempDir(), "init", "-q", "-b", "main", dir)
	testgit.Commit(t, dir, "own", map[string]string{"Makefile": "show:\n\t@echo from-project\n"})
	testgit.Run(t, dir, "remote", "add", "upstream", "file:///"+strings.TrimLeft(filepath.ToSlash(remote), "/"))
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatalf("add: %s", errOut)
	}
	return branch, foreign, work, remote
}

func jsonList(t *testing.T, args ...string) []map[string]any {
	t.Helper()
	code, out, errOut := run(t, append([]string{"--output", "json"}, args...)...)
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); code != 0 || err != nil {
		t.Fatalf("%v: code %d, out %q, err %q (%v)", args, code, out, errOut, err)
	}
	return list
}

func TestProjectSetRemote(t *testing.T) {
	commitProject(t)
	code, out, errOut := run(t, "--output", "json", "project", "set", "shop", "--remote", "upstream")
	if r := decodeRun(t, out); code != 0 || r["name"] != "shop" || r["remote"] != "upstream" {
		t.Fatalf("set: code %d, out %q, err %q", code, out, errOut)
	}
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); decodeRun(t, out)["remote"] != "upstream" {
		t.Fatalf("show: %q", out)
	}
	if _, out, _ := run(t, "--output", "json", "project", "set", "shop", "--remote", ""); decodeRun(t, out)["remote"] != "origin" {
		t.Fatalf("cleared: %q", out)
	}
	if code, _, errOut := run(t, "project", "set", "shop", "--remote", "-x"); code != 2 || !strings.Contains(errOut, "invalid") {
		t.Fatalf("bad name: code %d, err %q", code, errOut)
	}
	if code, _, errOut := run(t, "project", "set", "shop"); code != 2 || !strings.Contains(errOut, "--remote") {
		t.Fatalf("nothing: code %d, err %q", code, errOut)
	}
}

func TestTestRunCommitShowsInEveryOutput(t *testing.T) {
	branch, foreign := commitProject(t)
	if code, _, errOut := run(t, "test", "run", "shop", "show", "--commit", branch); code != 2 || !strings.Contains(errOut, "invalid") {
		t.Fatalf("remote origin missing: code %d, err %q", code, errOut)
	}
	run(t, "project", "set", "shop", "--remote", "upstream")
	code, out, errOut := run(t, "--output", "json", "test", "run", "shop", "show", "--commit", strings.ToUpper(branch))
	r := decodeRun(t, out)
	if code != 0 || r["commit"] != branch || !strings.Contains(errOut, "from-commit") {
		t.Fatalf("commit run: code %d, out %q, err %q", code, out, errOut)
	}
	showCommit(t, branch, foreign, r["id"].(string))
}

// showCommit checks a foreign commit, a run without commit and the commit in history and result.
func showCommit(t *testing.T, branch, foreign, id string) {
	t.Helper()
	if code, _, errOut := run(t, "test", "run", "shop", "show", "--commit", foreign); code != 2 || !strings.Contains(errOut, "invalid") {
		t.Fatalf("foreign commit: code %d, err %q", code, errOut)
	}
	if code, out, _ := run(t, "test", "run", "shop", "show"); code != 0 || strings.Contains(out, "\"commit\"") {
		t.Fatalf("run without commit: %q", out)
	}
	if list := jsonList(t, "test", "history"); len(list) != 2 || list[0]["commit"] != nil || list[1]["commit"] != branch {
		t.Fatalf("history json: %v", list)
	}
	short := branch[:12]
	for _, args := range [][]string{{"test", "history"}, {"test", "result", id}} {
		if _, out, _ := run(t, args...); !strings.Contains(out, short) || strings.Contains(out, branch) {
			t.Fatalf("%v table: %q", args, out)
		}
	}
	if _, out, _ := run(t, "--output", "json", "test", "result", id); decodeRun(t, out)["commit"] != branch {
		t.Fatalf("result json: %q", out)
	}
}

func TestListsWithoutCommitHaveNoCommitColumn(t *testing.T) {
	makeProject(t)
	run(t, "test", "run", "shop", "green")
	if _, out, _ := run(t, "test", "history"); strings.Contains(out, "COMMIT") {
		t.Fatalf("history: %q", out)
	}
	if _, out, _ := run(t, "--output", "json", "test", "history"); strings.Contains(out, "\"commit\"") {
		t.Fatalf("history json: %q", out)
	}
}

package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

const testHelper = "!helper-of-the-test"

// terminal makes the run look like one of a person at a terminal, or not.
func terminal(t *testing.T, on bool) {
	t.Helper()
	old := atTerminal
	t.Cleanup(func() { atTerminal = old })
	atTerminal = func() bool { return on }
}

// ok runs qargus, expects success and no helper, and returns the output.
func ok(t *testing.T, args ...string) string {
	t.Helper()
	code, out, errOut := run(t, args...)
	if code != 0 {
		t.Fatalf("%v: code %d, out %q, err %q", args, code, out, errOut)
	}
	if strings.Contains(out+errOut, testHelper) {
		t.Fatalf("%v shows the helper: %q %q", args, out, errOut)
	}
	return out
}

func addAccess(t *testing.T, name string, more ...string) {
	t.Helper()
	terminal(t, true)
	args := append([]string{"--output", "json", "git-access", "add", "--name", name, "--server", "git.example.com", "--helper", testHelper}, more...)
	ok(t, args...)
}

func TestGitAccessOnlyAPersonChanges(t *testing.T) {
	setup(t)
	addAccess(t, "work")
	changes := [][]string{
		{"git-access", "add", "--name", "other", "--server", "git.example.com", "--helper", testHelper},
		{"git-access", "set", "work", "--comment", "changed"},
		{"git-access", "remove", "work", "--yes"},
	}
	for _, at := range []struct {
		terminal bool
		global   []string
	}{{true, []string{"--agent"}}, {false, nil}} {
		terminal(t, at.terminal)
		for _, args := range changes {
			code, out, errOut := run(t, append(append([]string{}, at.global...), args...)...)
			if code == 0 || !strings.Contains(errOut, "admin-required") || strings.Contains(out+errOut, testHelper) {
				t.Errorf("%v (%v): code %d, out %q, err %q", args, at, code, out, errOut)
			}
		}
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(ok(t, "--output", "json", "git-access", "list")), &list); err != nil || len(list) != 1 || list[0]["comment"] != "" {
		t.Fatalf("list after the refusals: %v, %v", list, err)
	}
}

func TestGitAccessHelperOnlyForAPersonAtATerminal(t *testing.T) {
	setup(t)
	addAccess(t, "work")
	terminal(t, true)
	if code, out, errOut := run(t, "git-access", "show", "work"); code != 0 || !strings.Contains(out, testHelper) {
		t.Fatalf("table at a terminal: code %d, out %q, err %q", code, out, errOut)
	}
	for _, args := range [][]string{{"--agent"}, {"--agent", "--output", "table"}, {"--output", "json"}, {"--output", "compact"}} {
		ok(t, append(args, "git-access", "show", "work")...)
	}
	ok(t, "git-access", "list")
	terminal(t, false)
	ok(t, "git-access", "show", "work")
}

func TestGitAccessAssignShowAndRemove(t *testing.T) {
	dir := setup(t)
	testgit.Run(t, dir, "init", "-q")
	testgit.Run(t, dir, "remote", "add", "origin", "https://git.example.com/acme/shop.git")
	ok(t, "project", "add", dir)
	addAccess(t, "one", "--path", "acme")
	addAccess(t, "two", "--path", "acme")
	terminal(t, false)

	state := func(out string) (string, string) {
		m := decodeRun(t, out)
		s, _ := m["git_access_state"].(string)
		n, _ := m["git_access_name"].(string)
		return s, n
	}
	out := ok(t, "--agent", "--output", "json", "project", "show", "shop")
	if s, _ := state(out); s != "ambiguous" {
		t.Fatalf("show: %s", out)
	}
	out = ok(t, "--agent", "--output", "json", "project", "set", "shop", "--git-access", "two")
	if s, n := state(out); s != "assigned" || n != "two" {
		t.Fatalf("assign: %s", out)
	}
	out = ok(t, "--output", "json", "project", "set", "shop", "--git-access", "")
	if s, _ := state(out); s != "ambiguous" || !strings.Contains(out, "git_access_problem") {
		t.Fatalf("take off: %s", out)
	}
	if code, _, errOut := run(t, "project", "set", "shop", "--git-access", "nope"); code == 0 || !strings.Contains(errOut, "git-access list") {
		t.Fatalf("unknown access: code %d, err %q", code, errOut)
	}

	ok(t, "project", "set", "shop", "--git-access", "one")
	terminal(t, true)
	if code, _, errOut := run(t, "git-access", "remove", "one"); code != 2 || !strings.Contains(errOut, "--yes") {
		t.Fatalf("remove without --yes: code %d, err %q", code, errOut)
	}
	if out = ok(t, "--output", "json", "git-access", "remove", "one", "--yes"); decodeRun(t, out)["projects"] != "shop" {
		t.Fatalf("remove: %s", out)
	}
}

func TestGitAccessSetAndCheckArguments(t *testing.T) {
	setup(t)
	addAccess(t, "work", "--path", "acme", "--comment", "old")
	out := ok(t, "--output", "json", "git-access", "set", "work", "--path", "", "--comment", "", "--name", "renamed")
	if m := decodeRun(t, out); m["paths"] != "" || m["comment"] != "" || m["name"] != "renamed" {
		t.Fatalf("set: %s", out)
	}
	for _, args := range [][]string{{"git-access", "set", "renamed"}, {"git-access", "check"}, {"git-access", "check", "renamed", "--project", "shop"}} {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	if out = ok(t, "--output", "json", "git-access", "check", "renamed"); strings.TrimSpace(out) != "[]" {
		t.Fatalf("check without projects: %s", out)
	}
}

func TestOverviewShowsExpiringGitAccess(t *testing.T) {
	setup(t)
	day := time.Now().AddDate(0, 0, 3).Format(time.DateOnly)
	addAccess(t, "soon", "--expires", day)
	addAccess(t, "later", "--path", "acme", "--expires", time.Now().AddDate(1, 0, 0).Format(time.DateOnly))
	out := ok(t, "--output", "json", "overview")
	if !strings.Contains(out, `"section":"git_access"`) || !strings.Contains(out, `"name":"soon"`) ||
		!strings.Contains(out, `"expires":"`+day+`"`) || strings.Contains(out, `"name":"later"`) {
		t.Fatalf("overview: %s", out)
	}
}

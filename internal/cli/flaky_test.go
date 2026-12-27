package cli

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// commitRun stores an ended run of a commit of the project shop, one failed test where failures names one.
func commitRun(t *testing.T, s *core.Store, id, recipe, state, at, failures, repeatOf string) {
	t.Helper()
	exit := 0
	if state == "failed" {
		exit = 1
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, exit_code, log_path,
		args, commit_id, target_commit, repeat_of) SELECT ?, id, ?, 'make', ?, ?, ?, ?, '/x', '[]', ?, '', ? FROM projects WHERE name = 'shop'`,
		id, recipe, at, at, state, exit, strings.Repeat("a", 40), repeatOf); err != nil {
		t.Fatal(err)
	}
	if failures != "" {
		if _, err := s.SQL().Exec(`INSERT INTO run_results (run_id, passed, failed, skipped, format, failures) VALUES (?, 1, 1, 0, 'junit', ?)`,
			id, failures); err != nil {
			t.Fatal(err)
		}
	}
}

func flakyStore(t *testing.T) *core.Store {
	t.Helper()
	dir := setup(t)
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatal(errOut)
	}
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestFlakyListsAndLimitsAndShowsRepeats(t *testing.T) {
	s := flakyStore(t)
	code, out, errOut := run(t, "--output", "json", "test", "flaky")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty: %d %q %q", code, out, errOut)
	}
	commitRun(t, s, "red1", "check", "failed", "2026-01-01T00:00:01Z", `[{"suite":"shop.Cart","name":"pays"}]`, "")
	commitRun(t, s, "green1", "check", "passed", "2026-01-01T00:00:02Z", "", "red1")
	commitRun(t, s, "red2", "lint", "failed", "2026-01-01T00:00:03Z", "", "")
	commitRun(t, s, "green2", "lint", "passed", "2026-01-01T00:00:04Z", "", "")

	code, out, errOut = run(t, "--output", "json", "test", "flaky", "shop")
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); code != 0 || err != nil || len(list) != 2 {
		t.Fatalf("list: %d %q %q %v", code, out, errOut, err)
	}
	if list[1]["name"] != "pays" || list[1]["failed_run"] != "red1" || list[1]["passed_run"] != "green1" || list[1]["count"] != 1.0 {
		t.Errorf("entry: %v", list[1])
	}
}

func TestFlakyLimitAndTheViewsOfARepeat(t *testing.T) {
	s := flakyStore(t)
	commitRun(t, s, "red1", "check", "failed", "2026-01-01T00:00:01Z", `[{"suite":"shop.Cart","name":"pays"}]`, "")
	commitRun(t, s, "green1", "check", "passed", "2026-01-01T00:00:02Z", "", "red1")
	commitRun(t, s, "red2", "lint", "failed", "2026-01-01T00:00:03Z", "", "")
	commitRun(t, s, "green2", "lint", "passed", "2026-01-01T00:00:04Z", "", "")
	if code, out, errOut := run(t, "test", "flaky", "--limit", "1"); code != 0 || !strings.Contains(out, runs.WholeRecipe) ||
		strings.Contains(out, "pays") || !strings.Contains(errOut, "1 of 2") {
		t.Errorf("limit: %d %q %q", code, out, errOut)
	}
	if code, _, _ := run(t, "test", "flaky", "--limit", "0"); code == 0 {
		t.Error("--limit 0 was accepted")
	}
	if code, out, _ := run(t, "test", "history"); code != 0 || !strings.Contains(out, "REPEAT_OF") {
		t.Errorf("history without the repeat: %q", out)
	}
	if code, out, _ := run(t, "--output", "json", "test", "result", "green1"); code != 0 || !strings.Contains(out, `"repeat_of":"red1"`) {
		t.Errorf("result: %q", out)
	}
}

func TestRepeatSettingAndOption(t *testing.T) {
	flakyStore(t)
	code, out, errOut := run(t, "--output", "json", "project", "set", "shop", "--repeat-failed")
	if code != 0 || !strings.Contains(out, `"repeat_failed":true`) {
		t.Fatalf("set: %d %q %q", code, out, errOut)
	}
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"repeat_failed":true`) {
		t.Errorf("show: %q", out)
	}
	run(t, "project", "set", "shop", "--repeat-failed=false")
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"repeat_failed":false`) {
		t.Errorf("show after off: %q", out)
	}
	for _, flag := range []string{"--repeat", "--repeat=false"} {
		if code, _, errOut := run(t, "test", "run", "shop", "check", flag); code == 0 || !strings.Contains(errOut, "--commit") {
			t.Errorf("%s without --commit: %d %q", flag, code, errOut)
		}
	}
}

func TestRemoteListShowsTheRepeat(t *testing.T) {
	got := remoteColumns(runs.ListColumns, map[string]bool{"reason": true, "repeat_of": true})
	if want := []string{"reason", "repeat_of"}; strings.Join(got[len(got)-2:], " ") != strings.Join(want, " ") {
		t.Errorf("columns %v, want them to end with %v", got, want)
	}
}

func TestOverviewNamesRecentFlakyTests(t *testing.T) {
	old := daemonHost
	t.Cleanup(func() { daemonHost = old })
	daemonHost = daemon.Host{Run: func(context.Context, string, ...string) ([]byte, error) { return nil, os.ErrPermission }}
	s := flakyStore(t)
	now := time.Now().UTC()
	old8 := now.Add(-8 * 24 * time.Hour).Format(time.RFC3339)
	recent := now.Add(-time.Hour).Format(time.RFC3339)
	commitRun(t, s, "red1", "old", "failed", old8, "", "")
	commitRun(t, s, "green1", "old", "passed", old8, "", "")
	commitRun(t, s, "red2", "check", "failed", recent, `[{"suite":"shop.Cart","name":"pays"}]`, "")
	commitRun(t, s, "green2", "check", "passed", recent, "", "")
	got := overviewRowsOf(t)["flaky"]
	if len(got) != 1 || got[0]["id"] != "red2" || got[0]["name"] != "shop.Cart pays" || got[0]["count"] != 1.0 {
		t.Fatalf("flaky rows: %v", got)
	}
	if code, out, _ := run(t, "overview"); code != 0 || !strings.Contains(out, "flaky") {
		t.Errorf("text: %q", out)
	}
}

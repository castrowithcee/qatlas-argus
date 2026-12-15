package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// suiteProject is a project whose recipe suite fails unless it gets PART or the file ok exists.
func suiteProject(t *testing.T) (dir string) {
	t.Helper()
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	dir = setup(t)
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("suite:\n\t@test -n \"$(PART)\" || test -f ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatal(errOut)
	}
	return dir
}

// TestAPassOfAPartLeavesTheFailureOfTheWhole runs the whole, then a part, then the whole again.
func TestAPassOfAPartLeavesTheFailureOfTheWhole(t *testing.T) {
	dir := suiteProject(t)
	if code, _, _ := run(t, "test", "run", "shop", "suite"); code == 0 {
		t.Fatal("the suite passed")
	}
	if code, _, errOut := run(t, "test", "run", "shop", "suite", "--", "PART=a b"); code != 0 {
		t.Fatal(errOut)
	}
	checkPartAfterWhole(t)
	if err := os.WriteFile(filepath.Join(dir, "ok"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "test", "run", "shop", "suite"); code != 0 {
		t.Fatal(errOut)
	}
	if got := overviewRowsOf(t)["failed"]; len(got) != 0 {
		t.Fatalf("the pass of the whole left %v", got)
	}
	if last, open := suiteShown(t); last.State != "passed" || last.Args == nil || len(open) != 0 {
		t.Fatalf("last %+v, open %+v", last, open)
	}
}

// checkPartAfterWhole expects the failure of the whole beside the pass of the part in every view.
func checkPartAfterWhole(t *testing.T) {
	t.Helper()
	failed := overviewRowsOf(t)["failed"]
	if len(failed) != 1 || failed[0]["recipe"] != "suite" || !reflect.DeepEqual(failed[0]["args"], []any{}) {
		t.Fatalf("failed: %v", failed)
	}
	_, out, _ := run(t, "--output", "json", "test", "history", "shop")
	if rows := decodeRows(t, out); len(rows) != 2 || !reflect.DeepEqual(rows[0]["args"], []any{"PART=a b"}) || !reflect.DeepEqual(rows[1]["args"], []any{}) {
		t.Fatalf("history: %v", rows)
	}
	if last, open := suiteShown(t); last.State != "passed" || !reflect.DeepEqual(last.Args, []string{"PART=a b"}) ||
		len(open) != 1 || open[0].ID != failed[0]["id"] || open[0].Args == nil {
		t.Fatalf("last %+v, open %+v", last, open)
	}
	_, out, _ = run(t, "--output", "compact", "project", "show", "shop")
	if !strings.Contains(out, " -- 'PART\\=a b'\nopen_failure=make suite failed ") {
		t.Fatalf("lines: %q", out)
	}
}

type shownRun struct {
	ID, State string
	Args      []string
}

// suiteShown is what project show says of the recipe suite.
func suiteShown(t *testing.T) (last shownRun, open []shownRun) {
	t.Helper()
	_, out, _ := run(t, "--output", "json", "project", "show", "shop")
	var shown struct {
		Recipes []struct {
			LastRun shownRun   `json:"last_run"`
			Open    []shownRun `json:"open_failures"`
		}
	}
	if err := json.Unmarshal([]byte(out), &shown); err != nil || len(shown.Recipes) != 1 {
		t.Fatalf("out %q, %v", out, err)
	}
	return shown.Recipes[0].LastRun, shown.Recipes[0].Open
}

// TestUnknownArgumentsAreNotShownAsNone reads a run recorded before arguments were kept.
func TestUnknownArgumentsAreNotShownAsNone(t *testing.T) {
	showProject(t)
	_, out, _ := run(t, "--output", "json", "test", "history", "--limit", "1")
	if rows := decodeRows(t, out); len(rows) != 1 || rows[0]["args"] != nil {
		t.Fatalf("json: %v", rows)
	}
	for _, args := range [][]string{{"test", "history"}, {"project", "show", "shop"}} {
		if _, out, _ := run(t, args...); !strings.Contains(out, "(unknown)") {
			t.Errorf("%v: %q", args, out)
		}
	}
}

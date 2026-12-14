package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// jsonRun runs qargus with JSON output and decodes the result into v.
func jsonRun(t *testing.T, v any, args ...string) {
	t.Helper()
	_, out, errOut := run(t, append([]string{"--output", "json"}, args...)...)
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatalf("%v: %q %q: %v", args, out, errOut, err)
	}
}

// has fails the test unless every key of want holds the wanted value in row.
func has(t *testing.T, row map[string]any, want map[string]any) {
	t.Helper()
	for k, v := range want {
		if row[k] != v {
			t.Errorf("%s = %v, want %v (row %v)", k, row[k], v, row)
		}
	}
}

func TestCodeRecordHistoryDiff(t *testing.T) {
	dir := setup(t)
	testgit.Init(t, dir)
	testgit.Commit(t, dir, "first", map[string]string{"a.go": "// one\npackage a\n"})
	run(t, "project", "add", dir)
	var rec map[string]any
	jsonRun(t, &rec, "code", "record", "shop")
	has(t, rec, map[string]any{"recorded": true, "lines": 2.0, "subject": "first"})
	first := rec["commit"].(string)
	jsonRun(t, &rec, "code", "record", "shop")
	has(t, rec, map[string]any{"recorded": false, "commit": first})
	testgit.Commit(t, dir, "second", map[string]string{"a.go": "// one\n// two\npackage a\n", "b.txt": "x\n"})
	run(t, "code", "record", "shop")
	var hist []map[string]any
	jsonRun(t, &hist, "code", "history", "shop", "--limit", "5")
	if len(hist) != 2 {
		t.Fatalf("history: %v", hist)
	}
	has(t, hist[0], map[string]any{"subject": "second"})
	has(t, hist[1], map[string]any{"commit": first})
	var diff []map[string]any
	jsonRun(t, &diff, "code", "diff", "shop", first[:7], hist[0]["commit"].(string))
	if len(diff) != 2 {
		t.Fatalf("diff: %v", diff)
	}
	has(t, diff[0], map[string]any{"path": "a.go", "comment": 1.0})
	has(t, diff[1], map[string]any{"status": "new", "comment_percent_from": nil})
	if code, out, _ := run(t, "code", "history", "shop"); code != 0 || out == "" {
		t.Fatalf("table: %d %q", code, out)
	}
}

func TestCodeRecordFailures(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	if code, _, _ := run(t, "code", "record", "shop"); code != 2 {
		t.Errorf("no repository: code %d, want 2", code)
	}
	testgit.Init(t, dir)
	testgit.Commit(t, dir, "first", map[string]string{"a.go": "package a\n"})
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(t, "code", "record", "shop"); code != 2 {
		t.Errorf("dirty tree: code %d, want 2", code)
	}
	if code, _, _ := run(t, "code", "diff", "shop", "abcd", "abcd"); code != 1 {
		t.Errorf("unrecorded: code %d, want 1", code)
	}
	if code, _, _ := run(t, "code", "history", "shop", "--limit", "-1"); code != 2 {
		t.Errorf("negative limit: code %d, want 2", code)
	}
}

func TestCodeReachesProjectNamedHistory(t *testing.T) {
	dir := setup(t)
	testgit.Init(t, dir)
	testgit.Commit(t, dir, "first", map[string]string{"a.go": "package a\n"})
	run(t, "project", "add", dir, "--name", "history")
	var files []map[string]any
	jsonRun(t, &files, "code", "show", "history", "--lang", "go")
	if len(files) != 1 {
		t.Fatalf("show: %v", files)
	}
	has(t, files[0], map[string]any{"path": "a.go"})
	var rec map[string]any
	jsonRun(t, &rec, "code", "record", "history")
	has(t, rec, map[string]any{"recorded": true, "subject": "first"})
	var hist []map[string]any
	jsonRun(t, &hist, "code", "history", "history")
	if len(hist) != 1 {
		t.Fatalf("history: %v", hist)
	}
}

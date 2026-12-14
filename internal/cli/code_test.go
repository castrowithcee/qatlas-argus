package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

func TestCodeShowsMeasures(t *testing.T) {
	dir := setup(t)
	text := "// one\n// two\npackage a\n\n// \x1b[2J evil\n"
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x\ny\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "project", "add", dir)
	code, out, errOut := run(t, "--output", "json", "code", "show", "shop", "--sort", "lines")
	var files []map[string]any
	if err := json.Unmarshal([]byte(out), &files); code != 0 || err != nil || len(files) != 3 {
		t.Fatalf("files: code %d, out %q, err %v %q", code, out, err, errOut)
	}
	if files[0]["path"] != "a.go" || files[0]["lines"] != float64(5) || files[0]["comment"] != float64(3) || files[0]["comment_percent"] != 75.0 {
		t.Fatalf("first file %v", files[0])
	}
	if files[0]["language"] != "go" || files[0]["test"] != false {
		t.Fatalf("first file %v", files[0])
	}
	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err != nil {
		t.Fatal(err)
	}
	checkCodeViews(t)
}

func checkCodeViews(t *testing.T) {
	t.Helper()
	_, out, _ := run(t, "--output", "json", "code", "show", "shop", "--show", "comments", "--limit", "1")
	var blocks []map[string]any
	if err := json.Unmarshal([]byte(out), &blocks); err != nil || len(blocks) != 1 || blocks[0]["lines"] != float64(2) || blocks[0]["start"] != float64(1) {
		t.Fatalf("comments: out %q, err %v", out, err)
	}
	_, out, _ = run(t, "--output", "json", "code", "show", "shop", "--show", "totals", "--lang", "go")
	var total map[string]any
	if err := json.Unmarshal([]byte(out), &total); err != nil || total["files"] != float64(1) || total["lines"] != float64(5) {
		t.Fatalf("totals: out %q, err %v", out, err)
	}
	if code, out, _ := run(t, "code", "show", "shop"); code != 0 || !strings.Contains(out, "PATH") {
		t.Fatalf("table: code %d, out %q", code, out)
	}
}

func TestCodeFailures(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	for _, args := range [][]string{{"code", "show", "shop", "--sort", "size"}, {"code", "show", "shop", "--lang", "cobol"}, {"code", "show", "shop", "--limit", "-1"},
		{"code", "show", "shop", "--show", "all"}} {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	if code, _, _ := run(t, "code", "show", "nope"); code != 1 {
		t.Errorf("unknown project: code %d, want 1", code)
	}
}

func TestCodeIsAGroup(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	if code, out, _ := run(t, "code"); code != 0 || !strings.Contains(out, "record") {
		t.Errorf("code alone: code %d, out %q", code, out)
	}
	for _, args := range [][]string{{"code", "shop"}, {"code", "show", "shop", "--record"}} {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

func TestCodeMarksTestFilesAndAcceptsEveryLanguage(t *testing.T) {
	dir := setup(t)
	for name, text := range map[string]string{"a_test.go": "package a\n", "Dockerfile": "# c\nFROM x\n", "q.sql": "-- c\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(t, "project", "add", dir)
	_, out, _ := run(t, "--output", "json", "code", "show", "shop", "--sort", "path")
	var files []map[string]any
	if err := json.Unmarshal([]byte(out), &files); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range files {
		got[f["path"].(string)] = fmt.Sprint(f["language"], " ", f["test"])
	}
	if got["a_test.go"] != "go true" || got["Dockerfile"] != "dockerfile false" || got["q.sql"] != "sql false" {
		t.Fatalf("got %v", got)
	}
	for _, lang := range code.Languages {
		if c, _, _ := run(t, "code", "show", "shop", "--lang", lang); c != 0 {
			t.Errorf("--lang %s: code %d", lang, c)
		}
	}
	if _, out, _ := run(t, "code", "show", "shop"); !strings.Contains(out, "TEST") {
		t.Errorf("table has no test column: %q", out)
	}
}

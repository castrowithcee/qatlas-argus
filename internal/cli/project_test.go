package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) string {
	t.Helper()
	t.Setenv("QARGUS_DATA_DIR", filepath.Join(t.TempDir(), "data"))
	dir := filepath.Join(t.TempDir(), "shop")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestProjectAddListShow(t *testing.T) {
	dir := setup(t)
	if code, out, errOut := run(t, "project", "add", dir); code != 0 || !strings.Contains(out, "shop") {
		t.Fatalf("add: code %d, out %q, err %q", code, out, errOut)
	}
	code, out, _ := run(t, "--output", "json", "project", "list")
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); code != 0 || err != nil || len(list) != 1 || list[0]["name"] != "shop" {
		t.Fatalf("list: code %d, out %q, err %v", code, out, err)
	}
	code, out, _ = run(t, "--output", "json", "project", "show", "shop")
	var shown map[string]any
	if err := json.Unmarshal([]byte(out), &shown); code != 0 || err != nil || shown["git"] != false || shown["runners"] != "make" {
		t.Fatalf("show: code %d, out %q, err %v", code, out, err)
	}
	if code, out, _ := run(t, "project", "list"); code != 0 || !strings.Contains(out, "NAME") {
		t.Fatalf("table: code %d, out %q", code, out)
	}
}

func TestProjectRemove(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	if code, _, errOut := run(t, "--output", "json", "project", "remove", "shop"); code != 2 || !strings.Contains(errOut, "--yes") {
		t.Fatalf("remove without answer: code %d, err %q", code, errOut)
	}
	if code, out, _ := run(t, "--output", "json", "project", "remove", "shop", "--yes"); code != 0 || !strings.Contains(out, "shop") {
		t.Fatalf("remove: code %d, out %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(t, "project", "show", "shop"); code != 1 {
		t.Fatalf("show removed: code %d, want 1", code)
	}
}

func TestProjectAddFailures(t *testing.T) {
	dir := setup(t)
	if code, _, _ := run(t, "project", "add", filepath.Join(dir, "nope")); code != 2 {
		t.Fatalf("missing dir: code %d, want 2", code)
	}
	run(t, "project", "add", dir)
	if code, _, errOut := run(t, "project", "add", dir, "--name", "other"); code != 2 || !strings.Contains(errOut, "already") {
		t.Fatalf("duplicate: code %d, err %q", code, errOut)
	}
}

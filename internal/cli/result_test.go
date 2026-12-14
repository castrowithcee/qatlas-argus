package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const resultMakefile = `xml:
	@mkdir -p out
	@echo '<testsuite><testcase classname="shop.Cart" name="adds"/><testcase classname="shop.Cart" name="pays"><failure/></testcase><testcase name="later"><skipped/></testcase></testsuite>' > out/report.xml
	@exit 1
`

// setPattern writes the Makefile that makes the JUnit file and sets the pattern, after checking the refusals.
func setPattern(t *testing.T) {
	t.Helper()
	code, out, errOut := run(t, "--output", "json", "project", "show", "shop")
	var shown map[string]any
	if err := json.Unmarshal([]byte(out), &shown); code != 0 || err != nil || shown["junit"] != "" {
		t.Fatalf("show: %d %q %q", code, out, errOut)
	}
	if err := os.WriteFile(filepath.Join(shown["path"].(string), "Makefile"), []byte(resultMakefile), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "project", "set", "shop", "--junit", "../x/*.xml"); code == 0 || !strings.Contains(errOut, "project") {
		t.Fatalf("set outside: code %d, err %q", code, errOut)
	}
	if code, _, errOut := run(t, "project", "set", "shop"); code == 0 || !strings.Contains(errOut, "--junit") {
		t.Fatalf("set without option: code %d, err %q", code, errOut)
	}
	if code, out, errOut := run(t, "--output", "json", "project", "set", "shop", "--junit", "out/*.xml"); code != 0 || !strings.Contains(out, "out/*.xml") {
		t.Fatalf("set: %d %q %q", code, out, errOut)
	}
}

func TestResultOfARunInCLIAndJSON(t *testing.T) {
	makeProject(t)
	setPattern(t)
	id := runWithResult(t)
	code, out, errOut := run(t, "--output", "json", "test", "result", id)
	got := decodeRun(t, out)
	if code != 0 || got["passed"] != 1.0 || got["failed"] != 1.0 || got["state"] != "failed" {
		t.Fatalf("result: code %d, %q, %q", code, out, errOut)
	}
	code, out, _ = run(t, "--output", "json", "test", "result", "--failures", id)
	var list []map[string]string
	if err := json.Unmarshal([]byte(out), &list); code != 0 || err != nil || len(list) != 1 || list[0]["name"] != "pays" || list[0]["suite"] != "shop.Cart" {
		t.Fatalf("failures: code %d, %q, %v", code, out, err)
	}
	if code, out, _ := run(t, "test", "result", id); code != 0 || !strings.Contains(out, "PASSED") {
		t.Fatalf("table: code %d, %q", code, out)
	}
	if code, _, errOut := run(t, "test", "result", "nope"); code == 0 || !strings.Contains(errOut, "no run") {
		t.Fatalf("unknown run: code %d, err %q", code, errOut)
	}
}

// runWithResult runs the recipe that writes a JUnit file and returns the id of the run; its summary has the counts.
func runWithResult(t *testing.T) string {
	t.Helper()
	code, out, _ := run(t, "--output", "json", "test", "run", "shop", "xml")
	r := decodeRun(t, out)
	if code != 2 || r["passed"] != 1.0 || r["failed"] != 1.0 || r["skipped"] != 1.0 || r["format"] != "junit" {
		t.Fatalf("test run: code %d, %q", code, out)
	}
	return r["id"].(string)
}

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rowsOf(t *testing.T, out string) []map[string]any {
	t.Helper()
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("not JSON rows: %q, %v", out, err)
	}
	return rows
}

func shopWithBigFile(t *testing.T, lines int) string {
	t.Helper()
	dir := setup(t)
	writeBig(t, dir, lines)
	run(t, "project", "add", dir)
	return dir
}

func TestCodeCheckExitsWithThreeOnViolation(t *testing.T) {
	dir := shopWithBigFile(t, 501)
	code, out, errOut := run(t, "--output", "json", "code", "check", "shop")
	rows := rowsOf(t, out)
	if code != 3 || errOut != "" || len(rows) != 1 {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	want := map[string]any{"path": "big.go", "rule": "lines-code", "value": 501.0, "limit": 500.0, "origin": "default", "kind": "violation"}
	for k, v := range want {
		if rows[0][k] != v {
			t.Errorf("%s = %v, want %v", k, rows[0][k], v)
		}
	}
	if code, out, _ := run(t, "code", "check", "shop"); code != 3 || !strings.Contains(out, "big.go") || !strings.Contains(out, "ORIGIN") {
		t.Fatalf("table: code %d, out %q", code, out)
	}
	writeBig(t, dir, 1)
	if code, _, errOut := run(t, "code", "check", "shop"); code != 0 || errOut != "" {
		t.Fatalf("clean: code %d, err %q", code, errOut)
	}
	if code, _, _ := run(t, "code", "check", "nope"); code != 1 {
		t.Fatalf("unknown project: code %d", code)
	}
}

func writeBig(t *testing.T, dir string, lines int) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "big.go"), []byte(strings.Repeat("x\n", lines)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCodeLimitsSetExceptUnexcept(t *testing.T) {
	shopWithBigFile(t, 501)
	steps := [][]string{
		{"code", "limits", "set", "shop", "--lines-code", "600"},
		{"code", "limits", "except", "shop", "big.go", "--lines-code", "700", "--reason", "generated tables"},
	}
	for _, s := range steps {
		if code, out, errOut := run(t, append([]string{"--output", "json"}, s...)...); code != 0 {
			t.Fatalf("%v: code %d, out %q, err %q", s, code, out, errOut)
		}
	}
	if code, _, _ := run(t, "code", "check", "shop"); code != 0 {
		t.Fatalf("limit and exception do not lift the violation: %d", code)
	}
	_, out, _ := run(t, "--output", "json", "code", "limits", "show", "shop")
	var kinds []string
	for _, r := range rowsOf(t, out) {
		kinds = append(kinds, r["kind"].(string)+"/"+r["origin"].(string))
	}
	if got := strings.Join(kinds, " "); !strings.Contains(got, "exception/exception") || !strings.Contains(got, "rule/project") {
		t.Fatalf("show: %s", got)
	}
	if code, _, _ := run(t, "code", "limits", "unexcept", "shop", "big.go", "--lines-code"); code != 0 {
		t.Fatalf("unexcept: %d", code)
	}
	if code, _, _ := run(t, "code", "limits", "unexcept", "shop", "big.go"); code != 1 {
		t.Fatalf("unexcept again: %d", code)
	}
}

func TestCodeLimitsFreezeAndLower(t *testing.T) {
	dir := shopWithBigFile(t, 520)
	if code, _, _ := run(t, "code", "limits", "freeze", "shop"); code != 0 {
		t.Fatalf("freeze: %d", code)
	}
	if code, _, _ := run(t, "code", "check", "shop"); code != 0 {
		t.Fatalf("frozen file flagged: %d", code)
	}
	if code, _, _ := run(t, "code", "limits", "freeze", "shop"); code != 2 {
		t.Fatalf("second freeze: %d", code)
	}
	writeBig(t, dir, 510)
	run(t, "code", "limits", "lower", "shop")
	_, out, _ := run(t, "--output", "json", "code", "limits", "show", "shop")
	for _, r := range rowsOf(t, out) {
		if r["kind"] == "frozen" && r["limit"] != "510" {
			t.Fatalf("frozen row %v", r)
		}
	}
}

func TestCodeCheckNoticesMissingExceptionPath(t *testing.T) {
	shopWithBigFile(t, 1)
	run(t, "code", "limits", "except", "shop", "gone.go", "--lines-code", "off", "--reason", "moved")
	code, out, _ := run(t, "--output", "json", "code", "check", "shop")
	rows := rowsOf(t, out)
	if code != 0 || len(rows) != 1 || rows[0]["kind"] != "notice" || rows[0]["path"] != "gone.go" {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestCodeLimitsRefusals(t *testing.T) {
	shopWithBigFile(t, 1)
	for _, args := range [][]string{
		{"code", "limits", "set", "shop"},
		{"code", "limits", "set", "shop", "--lines-code", "many"},
		{"code", "limits", "set", "shop", "--lines-code", "5", "--comment-ratio", "200"},
		{"code", "limits", "except", "shop", "big.go", "--lines-code", "9"},
		{"code", "limits", "except", "shop", "big.go", "--lines-code", "9", "--reason", " "},
		{"code", "limits", "except", "shop", "/abs/big.go", "--lines-code", "9", "--reason", "x"},
		{"code", "limits", "except", "shop", "../big.go", "--lines-code", "9", "--reason", "x"},
		{"code", "limits", "except", "shop", "big.go", "--reason", "x"},
		{"code", "limits", "except", "shop", "big.go", "--lines-code", "default", "--reason", "x"},
	} {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	_, out, _ := run(t, "--output", "json", "code", "limits", "show", "shop")
	for _, r := range rowsOf(t, out) {
		if r["kind"] != "rule" || r["origin"] != "default" {
			t.Errorf("a refused change left %v", r)
		}
	}
}

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shopWithFuncs(t *testing.T) {
	t.Helper()
	dir := setup(t)
	long := "package a\n\nfunc Long() {\n" + strings.Repeat("\t_ = 1\n", 70) + "}\n\nfunc (s *Server) Run() {}\n"
	for name, text := range map[string]string{"a.go": long, "bad.go": "package b\nfunc {\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(t, "project", "add", dir)
}

func TestCodeShowFunctionsListsLongestFirstAndNotesParseErrors(t *testing.T) {
	shopWithFuncs(t)
	code, out, errOut := run(t, "--output", "json", "code", "show", "shop", "--show", "functions")
	rows := rowsOf(t, out)
	if code != 0 || errOut != "" || len(rows) != 3 {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	if rows[0]["function"] != "Long" || rows[0]["lines"] != 72.0 || rows[0]["complexity"] != 1.0 || rows[0]["start"] != 3.0 {
		t.Fatalf("first %v", rows[0])
	}
	if rows[1]["function"] != "Server.Run" || rows[2]["path"] != "bad.go" || rows[2]["note"] == nil {
		t.Fatalf("rows %v", rows)
	}
	_, out, _ = run(t, "--output", "json", "code", "show", "shop", "--show", "functions", "--limit", "1")
	if got := rowsOf(t, out); len(got) != 2 || got[0]["function"] != "Long" {
		t.Fatalf("limited %v", got)
	}
}

func TestCodeCheckFunctionRulesTakeFunctionKeys(t *testing.T) {
	shopWithFuncs(t)
	code, out, _ := run(t, "--output", "json", "code", "check", "shop")
	rows := rowsOf(t, out)
	if code != 3 || len(rows) != 1 || rows[0]["path"] != "a.go:Long" || rows[0]["rule"] != "func-lines" || rows[0]["value"] != 72.0 {
		t.Fatalf("code %d, rows %v", code, rows)
	}
	if code, _, errOut := run(t, "code", "limits", "except", "shop", "a.go", "--func-lines", "80", "--reason", "table"); code == 0 || errOut == "" {
		t.Fatalf("a file key for a function rule: code %d", code)
	}
	if code, _, errOut := run(t, "code", "limits", "except", "shop", "a.go:Long", "--func-lines", "80", "--reason", "table"); code != 0 {
		t.Fatalf("except: code %d, %q", code, errOut)
	}
	if code, out, _ := run(t, "code", "check", "shop"); code != 0 {
		t.Fatalf("after the exception: code %d, %q", code, out)
	}
	if code, _, _ := run(t, "code", "limits", "unexcept", "shop", "a.go:Long", "--func-lines"); code != 0 {
		t.Fatalf("unexcept: code %d", code)
	}
	if code, _, _ := run(t, "code", "limits", "freeze", "shop"); code != 0 {
		t.Fatalf("freeze: code %d", code)
	}
	if code, out, _ := run(t, "code", "check", "shop"); code != 0 {
		t.Fatalf("frozen: code %d, %q", code, out)
	}
}

func TestCodeShowAndCheckFindFunctionsOfOtherLanguagesAndHelpListsThem(t *testing.T) {
	dir := setup(t)
	busy := "function busy(a) {\n" + strings.Repeat("  if (a) { a = 0; }\n", 15) + "}\n\nconst quiet = () => { return \"}\"; };\n"
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(busy), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "project", "add", dir)
	_, out, _ := run(t, "--output", "json", "code", "show", "shop", "--show", "functions")
	rows := rowsOf(t, out)
	if len(rows) != 2 || rows[0]["function"] != "busy" || rows[0]["complexity"] != 16.0 || rows[1]["function"] != "quiet" {
		t.Fatalf("rows %v", rows)
	}
	code, out, _ := run(t, "--output", "json", "code", "check", "shop")
	rows = rowsOf(t, out)
	if code != 3 || len(rows) != 1 || rows[0]["path"] != "a.js:busy" || rows[0]["rule"] != "func-complexity" {
		t.Fatalf("code %d, rows %v", code, rows)
	}
	for _, cmd := range []string{"show", "check"} {
		_, help, _ := run(t, "code", cmd, "--help")
		for _, want := range []string{"approximations", "javascript", "typescript", "shell"} {
			if !strings.Contains(help, want) {
				t.Errorf("code %s --help lacks %q", cmd, want)
			}
		}
	}
}

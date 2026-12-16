package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// codeModel is a model on the area Code with the invented project "shop" marked.
func codeModel(t *testing.T, files map[string]string) *model {
	t.Helper()
	m := newTestModel(t)
	t.Cleanup(func() { _ = m.close() })
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.store.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p1', 'shop', ?, '2026-01-02T03:04:05Z')`, dir); err != nil {
		t.Fatal(err)
	}
	m.reloadProjects()
	openCode(m, tabFiles)
	return m
}

// openCode opens a tab of the area Code with the focus in its list.
func openCode(m *model, tab kit.TabID) {
	m.setPage(areaCode, tab)
	m.zone = kit.ZoneRows
	m.refresh()
}

var inventedFiles = map[string]string{
	"main.go":      "// Package main is invented.\n// It greets.\npackage main\n\n/*\nA longer note\nabout the greeting.\n*/\nfunc main() {\n\tprintln(\"// hello\") // say it\n}\n",
	"tool.py":      "# helper\nx = 1\n",
	"notes.txt":    "plain\n\ntext\n",
	"main_test.go": "package main\n\n// TestMain is invented.\nfunc TestMain() {}\n",
}

func TestGoldenCode(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := codeModel(t, inventedFiles)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.reloadCode()
		m.refresh()
		checkGolden(t, "code."+lang.code+".golden", m)
		press(m, "s")
		press(m, "s")
		checkGolden(t, "code-sorted."+lang.code+".golden", m)
	}
}

func TestCodeWithoutProjectIsEmpty(t *testing.T) {
	m := newTestModel(t)
	t.Cleanup(func() { _ = m.close() })
	for _, tab := range []kit.TabID{tabFiles, tabHistory, tabCheck} {
		openCode(m, tab)
		if !strings.Contains(m.view, "No project marked.") {
			t.Errorf("the hint is missing on %q:\n%s", tab, m.view)
		}
	}
}

func TestCodeSortKeepsTheMarkedFile(t *testing.T) {
	m := codeModel(t, inventedFiles)
	if f, _ := m.markedFile(); f.Path != "main.go" {
		t.Fatalf("marked %q, want the longest file", f.Path)
	}
	press(m, "s") // code lines: main.go still first
	press(m, "s") // comment lines
	press(m, "s") // blank lines
	if f, _ := m.markedFile(); f.Path != "main.go" {
		t.Fatalf("the mark left its file: %q", f.Path)
	}
}

func TestCodeControlCharactersStayOutOfTheScreen(t *testing.T) {
	m := codeModel(t, map[string]string{"a.go": "// evil \x1b[2J \x07 text\npackage a\n"})
	if strings.Contains(m.view, "\x1b[2J") || strings.Contains(m.view, "\x07") || !strings.Contains(ansi.Strip(m.view), `\x1b[2J`) {
		t.Fatalf("a control character of a comment reached the screen:\n%q", m.view)
	}
}

func TestCodeMarksTestFiles(t *testing.T) {
	m := codeModel(t, inventedFiles)
	if !strings.Contains(m.view, "main_test.go") || strings.Count(ansi.Strip(m.view), "  x  ") != 1 {
		t.Fatalf("the test file is not marked once:\n%s", m.view)
	}
	press(m, "down")
	if f, _ := m.markedFile(); f.Path != "main_test.go" || !strings.Contains(ansi.Strip(m.view), "main_test.go (go, test file)") {
		t.Fatalf("the detail does not name the test file (%q):\n%s", f.Path, m.view)
	}
}

func TestCodeShowsFunctionsOfTheProjectAndTheFile(t *testing.T) {
	long := "package a\n\nfunc Slow(a bool) {\n" + strings.Repeat("\tif a {\n\t}\n", 3) + "}\n"
	m := codeModel(t, map[string]string{"a.go": long, "bad.go": "package b\nfunc {\n"})
	view := ansi.Strip(m.view)
	if !strings.Contains(view, "Function: a.go:Slow (8 lines, complexity 4)") {
		t.Fatalf("the longest function is missing:\n%s", view)
	}
	if f, _ := m.markedFile(); f.Path != "a.go" || !strings.Contains(view, "Slow: lines 3-10 (8), complexity 4") {
		t.Fatalf("the detail does not list the function (%q):\n%s", f.Path, view)
	}
	press(m, "down")
	if view := ansi.Strip(m.view); !strings.Contains(view, "Functions not measured: ") {
		t.Fatalf("the parse error is not named:\n%s", view)
	}
}

func TestCheckViewListsFunctionViolations(t *testing.T) {
	m := codeModel(t, map[string]string{"a.go": "package a\n\nfunc Long() {\n" + strings.Repeat("\t_ = 1\n", 70) + "}\n"})
	openCode(m, tabCheck)
	if view := ansi.Strip(m.view); !strings.Contains(view, "a.go:Long") || !strings.Contains(view, "func-lines") {
		t.Fatalf("the function violation is missing:\n%s", view)
	}
}

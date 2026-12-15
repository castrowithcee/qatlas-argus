package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// historyModel is a model on the history view of the invented project "shop" with three recorded commits.
func historyModel(t *testing.T, subject string) *model {
	t.Helper()
	m := newTestModel(t)
	dir := t.TempDir()
	testgit.Init(t, dir)
	if _, err := m.store.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p1', 'shop', ?, '2026-01-02T03:04:05Z')`, dir); err != nil {
		t.Fatal(err)
	}
	m.reloadProjects()
	steps := []struct {
		message string
		files   map[string]string
	}{
		{"first", map[string]string{"main.go": "package main\n", "notes.txt": "plain\n"}},
		{subject, map[string]string{"main.go": "// Package main is invented.\npackage main\n\nfunc main() {}\n", "tool.py": "# helper\nx = 1\n"}},
		{"third", map[string]string{"notes.txt": "plain\ntext\n"}},
	}
	for _, s := range steps {
		testgit.Commit(t, dir, s.message, s.files)
		ov, ok := m.marked()
		if !ok {
			t.Fatal("no project marked")
		}
		if _, err := code.Record(context.Background(), m.store, ov.Project); err != nil {
			t.Fatal(err)
		}
	}
	openArea(m, areaCode)
	press(m, "h")
	return m
}

func TestGoldenHistory(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := historyModel(t, "second")
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.refresh()
		checkGolden(t, "history."+lang.code+".golden", m)
		m.historyAction(actLast)
		press(m, "b") // the oldest commit is the base, the newest the one compared
		m.historyAction(actFirst)
		m.refresh()
		checkGolden(t, "history-marked."+lang.code+".golden", m)
	}
}

func TestHistoryCommitSubjectStaysOutOfTheScreen(t *testing.T) {
	m := historyModel(t, "evil \x1b[2J \x07 subject")
	if strings.Contains(m.view, "\x1b[2J") || strings.Contains(m.view, "\x07") || !strings.Contains(ansi.Strip(m.view), `\x1b[2J`) {
		t.Fatalf("a control character of a commit subject reached the screen:\n%q", m.view)
	}
}

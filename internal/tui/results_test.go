package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func TestGoldenJUnitDialog(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		press(m, "j")
		checkGolden(t, "projects-junit."+lang.code+".golden", m)
	}
}

func TestJUnitPatternIsSetAndRefused(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	press(m, "j")
	typeText(m, "../outside/*.xml")
	enter(m)
	if m.projects.dialog == nil || !strings.Contains(ansi.Strip(m.view), "leaves the project") {
		t.Fatalf("a pattern that leaves the project was not refused:\n%s", ansi.Strip(m.view))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "j")
	typeText(m, "out/*.xml")
	enter(m)
	p, err := m.store.FindProject(context.Background(), "blog")
	if err != nil || m.projects.dialog != nil || p.JUnit != "out/*.xml" || !strings.Contains(ansi.Strip(m.view), "JUnit:    out/*.xml") {
		t.Fatalf("pattern %q, err %v:\n%s", p.JUnit, err, ansi.Strip(m.view))
	}
}

func TestTestsShowTheStoredResult(t *testing.T) {
	m := newTestModel(t)
	_, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path)
		VALUES ('r1', 'gone', 'check', 'just', '2026-01-02T03:04:05Z', '2026-01-02T03:04:07Z', 1, 'failed', '/nonexistent.log');
		INSERT INTO run_results (run_id, passed, failed, skipped, format, failures)
		VALUES ('r1', 3, 1, 0, 'junit', '[{"suite":"a.B","name":"evil\u001b[2Jname"}]')`)
	if err != nil {
		t.Fatal(err)
	}
	openArea(m, areaTests)
	enter(m)
	view := ansi.Strip(m.view)
	if !strings.Contains(view, "3 passed, 1 failed, 0 skipped") || !strings.Contains(view, "a.B › evil") || strings.Contains(m.view, "\x1b[2J") {
		t.Fatalf("result not shown:\n%s", view)
	}
}

func TestGoldenStatusDialog(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		press(m, "S")
		checkGolden(t, "projects-status."+lang.code+".golden", m)
	}
}

func TestStatusCommandIsSetAndRefused(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	press(m, "S")
	typeText(m, "-bad")
	enter(m)
	if m.projects.dialog == nil {
		t.Fatalf("a status command with a leading dash was not refused:\n%s", ansi.Strip(m.view))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "S")
	typeText(m, "report-status")
	enter(m)
	p, err := m.store.FindProject(context.Background(), "blog")
	if err != nil || m.projects.dialog != nil || p.StatusCommand != "report-status" || !strings.Contains(ansi.Strip(m.view), "Status:   report-status") {
		t.Fatalf("status command %q, err %v:\n%s", p.StatusCommand, err, ansi.Strip(m.view))
	}
}

func TestWatchIsSetAndRefused(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	for _, bad := range []string{"main", "main - check 10", "main - -  60"} {
		press(m, "W")
		setLine(m, bad)
		enter(m)
		if m.projects.dialog == nil {
			t.Fatalf("%q was not refused:\n%s", bad, ansi.Strip(m.view))
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
	press(m, "W")
	setLine(m, "main,dev v* check 45")
	enter(m)
	p, err := m.store.FindProject(context.Background(), "blog")
	w := p.Watch
	if err != nil || m.projects.dialog != nil || strings.Join(w.Branches, ",") != "main,dev" || w.Recipe != "check" || w.Interval != 45 ||
		!strings.Contains(ansi.Strip(m.view), "recipe check, every 45 s") {
		t.Fatalf("watch %+v, err %v:\n%s", w, err, ansi.Strip(m.view))
	}
}

func TestGoldenWatch(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		press(m, "W")
		checkGolden(t, "projects-watch-dialog."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		m.projects.overview[0].Watch = core.Watch{Branches: []string{"main"}, Recipe: "check", Interval: 60, Error: "remote \x1b[31munreachable"}
		m.refresh()
		checkGolden(t, "projects-watch."+lang.code+".golden", m)
	}
}

// setLine replaces the text of the open dialog.
func setLine(m *model, s string) {
	for range 40 {
		m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	}
	typeText(m, s)
}

func TestPollOriginShowsInTests(t *testing.T) {
	m := newTestModel(t)
	inventQueue(m)
	m.tests.runs[4].Origin = "poll"
	m.fillTests()
	if h := m.runHeader(m.tests.runs[4], 0); !strings.Contains(h, "Origin:   poll") || strings.Contains(m.runHeader(m.tests.runs[3], 0), "Origin") {
		t.Fatalf("origin wrong:\n%s", h)
	}
	m.tests.list.Select("a5")
	if it, _ := m.tests.list.Current(); !strings.Contains(it.Cells[1], "(poll)") {
		t.Fatalf("origin missing in the list: %v", it.Cells)
	}
}

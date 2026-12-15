package tui

import (
	"context"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

var epoch = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// inventQueue shows a made-up budget, queue and earlier run in the area Tests.
func inventQueue(m *model) {
	code := 0
	v := m.tests
	v.now = epoch
	v.budget = runs.BudgetInfo{Budget: runs.Budget{MaxRuns: 2, MemoryMB: 4096, Timeout: 15 * time.Minute}, Custom: []string{"memory"}}
	v.runs = []runs.Run{
		{ID: "a1", Project: "shop", Recipe: "check", State: runs.Running, Started: epoch.Add(-72 * time.Second)},
		{ID: "a2", Project: "blog", Recipe: "build", State: runs.Running, Started: epoch.Add(-5 * time.Second)},
		{ID: "a3", Project: "shop", Recipe: "e2e", State: runs.Queued, Position: 1, Started: epoch.Add(-3 * time.Second)},
		{ID: "a4", Project: "old", Recipe: "check", State: runs.Queued, Position: 2, Started: epoch.Add(-2 * time.Second)},
		{ID: "a5", Project: "shop", Recipe: "check", State: runs.Passed, ExitCode: &code, Started: epoch.Add(-time.Hour),
			Ended: epoch.Add(-time.Hour + 9*time.Second)},
	}
	v.running, v.waiting = 2, 2
	m.fillTests()
	m.refresh()
}

func TestGoldenQueue(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		openArea(m, areaTests)
		inventQueue(m)
		checkGolden(t, "queue."+lang.code+".golden", m)
		press(m, "w")
		checkGolden(t, "queue-budget."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

		invent(t, m)
		m.test = &testView{
			handle: &runs.Handle{},
			run: runs.Run{ID: "1a2b3c4d5e6f", Project: "shop", Recipe: "check", Runner: "just", State: runs.Queued, Position: 2,
				Log: "/home/example/.qatlas/argus/logs/1a2b3c4d5e6f.log"},
			elapsed: 8 * time.Second,
		}
		t.Cleanup(func() { m.test = nil })
		openArea(m, areaProjects)
		checkGolden(t, "test-queued."+lang.code+".golden", m)
		m.test.handle, m.test.run.State, m.test.run.Position = nil, runs.Failed, 0
		m.test.run.Reason, m.test.run.Notice = runs.ReasonTimeout, runs.NoticeLimitsUnavailable
		m.refresh()
		checkGolden(t, "test-timeout."+lang.code+".golden", m)
	}
}

func TestBudgetChangeFromTheDialog(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaTests)
	press(m, "w")
	typeText(m, "runs 3")
	enter(m)
	if m.projects.dialog != nil || m.tests.budget.MaxRuns != 3 {
		t.Fatalf("budget %+v, dialog open %v", m.tests.budget, m.projects.dialog != nil)
	}
	b, err := runs.ReadBudget(context.Background(), m.store)
	if err != nil || b.MaxRuns != 3 {
		t.Fatalf("stored %+v, err %v", b, err)
	}
}

func TestBudgetDialogRefusesWhatIsNotASetting(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaTests)
	for _, input := range []string{"runs", "speed 3", "runs 0"} {
		press(m, "w")
		typeText(m, input)
		enter(m)
		if m.projects.dialog == nil {
			t.Fatalf("%q: the dialog closed:\n%s", input, ansi.Strip(m.view))
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
	if b, _ := runs.ReadBudget(context.Background(), m.store); len(b.Custom) != 0 {
		t.Fatalf("budget changed: %+v", b)
	}
}

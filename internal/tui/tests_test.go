package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// inventRuns shows made-up runs in the area Tests, so the screens depend on neither a process nor the clock.
func inventRuns(m *model) {
	code := func(c int) *int { return &c }
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)
	m.tests.now = at.Add(time.Hour)
	m.tests.runs = []runs.Run{
		{ID: "1a2b3c4d5e6f", Project: "shop", Recipe: "check", Args: []string{"cart", "two words"}, Runner: "just", State: runs.Running, Started: m.tests.now.Add(-72 * time.Second),
			Log: "/home/example/.qatlas/argus/logs/1a2b3c4d5e6f.log"},
		{ID: "2b3c4d5e6f7a", Project: "shop", Recipe: "check", Args: []string{}, Runner: "just", State: runs.Failed, ExitCode: code(1), Started: at,
			Ended: at.Add(95 * time.Second), Log: "/home/example/.qatlas/argus/logs/2b3c4d5e6f7a.log"},
		{ID: "3c4d5e6f7a8b", Project: "blog", Recipe: "build", Args: []string{}, Runner: "make", State: runs.Passed, ExitCode: code(0), Started: at.Add(-time.Hour),
			Ended: at.Add(-time.Hour + 3*time.Second), Log: "/home/example/.qatlas/argus/logs/3c4d5e6f7a8b.log"},
		{ID: "4d5e6f7a8b9c", Project: "blog", Recipe: "build", Runner: "make", State: runs.Lost, Started: at.Add(-2 * time.Hour),
			Ended: at.Add(-2*time.Hour + time.Minute), Log: "/home/example/.qatlas/argus/logs/4d5e6f7a8b9c.log"},
	}
	m.tests.running = 1
	m.tests.results = map[string]*results.Result{
		"2b3c4d5e6f7a": {Passed: 41, Failed: 2, Skipped: 1, Format: results.FormatJUnit, Failures: []results.Failure{
			{Suite: "shop.cart.CartTest", Name: "removes an item"}, {Suite: "shop.pay", Name: "refuses a \x1b[31mbad\x07 card"}}},
		"3c4d5e6f7a8b": {Passed: 12, Format: results.FormatGoJSON},
	}
	m.fillTests()
	m.refresh()
}

// fixBudget replaces the default budget, which follows the cores of the machine, with a fixed one.
func fixBudget(m *model) {
	m.tests.budget = runs.BudgetInfo{Budget: runs.Budget{MaxRuns: 8, Timeout: 15 * time.Minute}}
	m.refresh()
}

func TestGoldenTests(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		openArea(m, areaTests)
		fixBudget(m)
		checkGolden(t, "tests-empty."+lang.code+".golden", m)
		inventRuns(m)
		checkGolden(t, "tests."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		checkGolden(t, "tests-marked."+lang.code+".golden", m)
		m.tests.runs[1].Commit = "0123456789abcdef0123456789abcdef01234567"
		m.fillTests()
		m.refresh()
		checkGolden(t, "tests-commit."+lang.code+".golden", m)
		m.tests.runs[1].Commit = ""
		m.fillTests()
		m.refresh()
		enter(m)
		if m.tests.log == nil {
			t.Fatal("enter did not open the log")
		}
		m.tests.log.lines = []string{"compiling shop", "\x1b[32mok\x1b[0m   shop/cart  0.4s", "evil\x07bell", "--- FAIL: TestCheckout"}
		m.refresh()
		checkGolden(t, "tests-log."+lang.code+".golden", m)
		if strings.ContainsAny(m.view, "\x07") || strings.Contains(m.view, "\x1b[32m") {
			t.Fatal("a control character of the log reached the screen")
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.tests.log != nil {
			t.Fatal("back did not close the log")
		}
	}
}

// TestTestsReadRunsAndLogFromTheStore opens a recorded run and follows its log as it grows.
func TestTestsReadRunsAndLogFromTheStore(t *testing.T) {
	m := newTestModel(t)
	log := t.TempDir() + "/run.log"
	if err := writeFile(log, "first\n"); err != nil {
		t.Fatal(err)
	}
	_, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path)
		VALUES ('r1', 'gone', 'check', 'just', '2026-01-02T03:04:05Z', '2026-01-02T03:04:07Z', 0, 'passed', ?)`, log)
	if err != nil {
		t.Fatal(err)
	}
	openArea(m, areaTests)
	if len(m.tests.runs) != 1 || m.tests.running != 0 {
		t.Fatalf("runs %+v", m.tests.runs)
	}
	enter(m)
	if m.tests.log == nil || len(m.tests.log.lines) != 1 {
		t.Fatalf("log %+v", m.tests.log)
	}
	if err := appendFile(log, "second\n"); err != nil {
		t.Fatal(err)
	}
	m.Update(testsTickMsg{})
	if len(m.tests.log.lines) != 2 || !strings.Contains(m.view, "second") {
		t.Fatalf("the log did not load on: %q\n%s", m.tests.log.lines, m.view)
	}
}

func writeFile(path, s string) error { return os.WriteFile(path, []byte(s), 0o600) }

func appendFile(path, s string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, s...), 0o600)
}

func TestRunsOfThisDeviceAreNotCancelledFromTests(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaTests)
	inventRuns(m)
	press(m, "x")
	if m.projects.dialog != nil {
		t.Fatalf("x offers to cancel a run the source of this device cannot cancel:\n%s", screen(m))
	}
}

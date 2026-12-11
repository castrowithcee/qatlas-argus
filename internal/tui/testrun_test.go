package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// inventRun shows a made-up running test, so the screens depend on neither a process nor the clock. The handle
// is a placeholder that nothing may wait on, so it goes before the model closes.
func inventRun(t *testing.T, m *model) {
	t.Helper()
	m.test = &testView{
		handle: &runs.Handle{},
		run: runs.Run{ID: "1a2b3c4d5e6f", Project: "shop", Recipe: "check", Runner: "just", State: runs.Running,
			Log: "/home/example/.qatlas/argus/logs/1a2b3c4d5e6f.log"},
		elapsed: 72 * time.Second,
		lines:   []string{"compiling shop", "\x1b[32mok\x1b[0m   shop/cart  0.4s", "evil\x07bell", "--- FAIL: TestCheckout"},
	}
	t.Cleanup(func() { m.test = nil })
	m.refresh()
}

func TestGoldenTestRun(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
		press(m, "g")
		typeText(m, "ch")
		checkGolden(t, "test-start."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		inventRun(t, m)
		checkGolden(t, "test-run."+lang.code+".golden", m)
		press(m, "x")
		checkGolden(t, "test-cancel."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		code := 1
		m.test.handle, m.test.run.State, m.test.run.ExitCode = nil, runs.Failed, &code
		m.refresh()
		checkGolden(t, "test-ended."+lang.code+".golden", m)
	}
}

func TestLogControlCharactersStayOutOfTheScreen(t *testing.T) {
	m := newTestModel(t)
	inventRun(t, m)
	if strings.ContainsAny(m.view, "\x07") || strings.Contains(m.view, "\x1b[32m") {
		t.Fatal("a control character of the log reached the screen")
	}
}

// TestStartAndCancelFromProject starts a real recipe from the detail of a project and cancels it with its
// question.
func TestStartAndCancelFromProject(t *testing.T) {
	for _, tool := range []string{"make", "sleep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	m := newTestModel(t)
	dir := filepath.Join(t.TempDir(), "garden")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("slow:\n\t@echo started; sleep 60\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	press(m, "n")
	typeText(m, dir)
	enter(m)
	press(m, "g")
	typeText(m, "slow")
	enter(m)
	if m.test == nil || m.test.handle == nil {
		t.Fatalf("no test started:\n%s", ansi.Strip(m.view))
	}
	h := m.test.handle
	testwait.Until(t, 10*time.Second, "the output of the recipe", func() bool {
		m.Update(testTickMsg{})
		return strings.Contains(ansi.Strip(m.view), "started")
	})
	press(m, "x")
	press(m, "y")
	testwait.Until(t, 20*time.Second, "the end of the test", func() bool {
		select {
		case <-h.Done():
			return true
		default:
			return false
		}
	})
	m.Update(testEndedMsg{})
	if m.test.handle != nil || m.test.run.State != runs.Cancelled {
		t.Fatalf("test %s, exit %v", m.test.run.State, m.test.run.ExitCode != nil)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.test != nil {
		t.Fatal("the ended test did not close")
	}
}

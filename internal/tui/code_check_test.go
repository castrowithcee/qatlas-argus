package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// setLimit types a rule and value into the limit dialog.
func setLimit(m *model, text string) {
	press(m, "v")
	typeText(m, text)
	enter(m)
}

func limitsOf(t *testing.T, m *model) code.Limits {
	t.Helper()
	o, _ := m.marked()
	l, err := code.ReadLimits(context.Background(), m.store, o.Project)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func settingOf(l code.Limits, rule string) code.Setting {
	for _, s := range l.Settings {
		if s.Rule == rule {
			return s
		}
	}
	return code.Setting{}
}

func TestGoldenCheck(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := codeModel(t, inventedFiles)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		press(m, "a")
		checkGolden(t, "check-empty."+lang.code+".golden", m)
		setLimit(m, "lines-code 3")
		checkGolden(t, "check."+lang.code+".golden", m)
		press(m, "v")
		typeText(m, "lines-co")
		checkGolden(t, "check-limit."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		press(m, "p")
		typeText(m, "8 sample table")
		enter(m)
		o, _ := m.marked()
		if _, err := code.AddException(context.Background(), m.store, o.Project, "gone.go", "lines-code", "off", "removed file"); err != nil {
			t.Fatal(err)
		}
		m.reloadCode()
		m.refresh()
		checkGolden(t, "check-exception."+lang.code+".golden", m)
	}
}

func TestCheckLimitSetResetAndOff(t *testing.T) {
	m := codeModel(t, inventedFiles)
	press(m, "a")
	if n := len(m.code.check.result.Violations); n != 0 {
		t.Fatalf("%d violations with the defaults", n)
	}
	setLimit(m, "lines-code 3")
	if got := settingOf(limitsOf(t, m), "lines-code"); got.Limit != 3 || got.Origin != code.OriginProject {
		t.Fatalf("stored %+v", got)
	}
	if v := m.code.check.result.Violations; len(v) != 1 || v[0].Path != "main.go" || v[0].Limit != 3 {
		t.Fatalf("violations %+v", v)
	}
	setLimit(m, "lines-code off")
	if got := settingOf(limitsOf(t, m), "lines-code"); got.Limit != code.Off || len(m.code.check.result.Violations) != 0 {
		t.Fatalf("not off: %+v, %d violations", got, len(m.code.check.result.Violations))
	}
	setLimit(m, "lines-code default")
	if got := settingOf(limitsOf(t, m), "lines-code"); got.Limit != 500 || got.Origin != code.OriginDefault {
		t.Fatalf("not reset: %+v", got)
	}
}

func TestCheckLimitDialogRefusesWhatIsNoLimit(t *testing.T) {
	m := codeModel(t, inventedFiles)
	press(m, "a")
	for _, input := range []string{"lines-code", "speed 3", "lines-code many", "lines-code -1"} {
		setLimit(m, input)
		if m.projects.dialog == nil {
			t.Fatalf("%q: the dialog closed:\n%s", input, ansi.Strip(m.view))
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
	for _, s := range limitsOf(t, m).Settings {
		if s.Origin != code.OriginDefault {
			t.Fatalf("a setting changed: %+v", s)
		}
	}
}

func TestCheckExceptionNeedsAReasonAndLiftsOneFile(t *testing.T) {
	m := codeModel(t, inventedFiles)
	press(m, "a")
	setLimit(m, "lines-code 3")
	press(m, "p")
	enter(m) // prefilled with the marked violation, but neither value nor reason
	if m.projects.dialog == nil || len(limitsOf(t, m).Exceptions) != 0 {
		t.Fatal("an exception without value and reason was taken")
	}
	typeText(m, "off")
	enter(m)
	if m.projects.dialog == nil || len(limitsOf(t, m).Exceptions) != 0 {
		t.Fatalf("an exception without reason was taken:\n%s", ansi.Strip(m.view))
	}
	typeText(m, " generated sample")
	enter(m)
	ex := limitsOf(t, m).Exceptions
	if m.projects.dialog != nil || len(ex) != 1 || ex[0].Path != "main.go" || ex[0].Limit != code.Off || ex[0].Reason != "generated sample" {
		t.Fatalf("exceptions %+v", ex)
	}
	if len(m.code.check.result.Violations) != 0 {
		t.Fatalf("the exception does not lift the limit: %+v", m.code.check.result.Violations)
	}
}

func TestCheckExceptionIsRemoved(t *testing.T) {
	m := codeModel(t, inventedFiles)
	press(m, "a")
	o, _ := m.marked()
	if _, err := code.AddException(context.Background(), m.store, o.Project, "main.go", "lines-code", "2", "sample"); err != nil {
		t.Fatal(err)
	}
	m.reloadCode()
	press(m, "d")
	typeText(m, "tool.py")
	enter(m)
	if m.projects.dialog == nil || len(limitsOf(t, m).Exceptions) != 1 {
		t.Fatal("an exception that does not exist was removed")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "d")
	typeText(m, "main.go lines-code")
	enter(m)
	if m.projects.dialog != nil || len(limitsOf(t, m).Exceptions) != 0 {
		t.Fatalf("the exception stays: %+v", limitsOf(t, m).Exceptions)
	}
}

func TestCheckFreezeFillsOnlyAnEmptyListAndLowerShrinksIt(t *testing.T) {
	m := codeModel(t, inventedFiles)
	press(m, "a")
	setLimit(m, "lines-code 3")
	press(m, "z")
	press(m, "y")
	if fr := limitsOf(t, m).Frozen; m.projects.dialog != nil || len(fr) != 1 || fr[0].Value != 11 {
		t.Fatalf("frozen %+v", fr)
	}
	press(m, "z")
	press(m, "y")
	if m.projects.dialog == nil {
		t.Fatal("a second freeze was taken")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	o, _ := m.marked()
	if err := os.WriteFile(filepath.Join(o.Path, "main.go"), []byte("package main\n\n\n\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	press(m, "u")
	fr := limitsOf(t, m).Frozen
	if len(fr) != 1 || fr[0].Value != 6 || !strings.Contains(ansi.Strip(m.view), "1 lowered, 0 removed") {
		t.Fatalf("frozen %+v:\n%s", fr, ansi.Strip(m.view))
	}
}

func TestCheckKeysDoNothingOutsideTheCheck(t *testing.T) {
	m := codeModel(t, inventedFiles)
	for _, k := range []string{"v", "p", "z", "u"} {
		press(m, k)
		if m.projects.dialog != nil || m.message != nil {
			t.Fatalf("key %q acted on the file view", k)
		}
	}
	press(m, "a")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.code.check.on {
		t.Fatal("back does not leave the check")
	}
}

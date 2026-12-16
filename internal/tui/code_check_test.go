package tui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// setLimit sets the limit of a rule for the marked project and reads the check again.
func setLimit(t *testing.T, m *model, rule, value string) {
	t.Helper()
	o, _ := m.marked()
	if _, err := code.SetLimit(context.Background(), m.store, o.Project, rule, value); err != nil {
		t.Fatal(err)
	}
	m.reloadCode()
	m.refresh()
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
		openCode(m, tabCheck)
		checkGolden(t, "check-empty."+lang.code+".golden", m)
		setLimit(t, m, "lines-code", "3")
		checkGolden(t, "check."+lang.code+".golden", m)
		press(m, "E")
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

func TestCheckFollowsTheLimitsOfTheProject(t *testing.T) {
	m := codeModel(t, inventedFiles)
	openCode(m, tabCheck)
	if n := len(m.code.check.result.Violations); n != 0 {
		t.Fatalf("%d violations with the defaults", n)
	}
	setLimit(t, m, "lines-code", "3")
	if got := settingOf(limitsOf(t, m), "lines-code"); got.Limit != 3 || got.Origin != code.OriginProject {
		t.Fatalf("stored %+v", got)
	}
	if v := m.code.check.result.Violations; len(v) != 1 || v[0].Path != "main.go" || v[0].Limit != 3 {
		t.Fatalf("violations %+v", v)
	}
	setLimit(t, m, "lines-code", "off")
	if got := settingOf(limitsOf(t, m), "lines-code"); got.Limit != code.Off || len(m.code.check.result.Violations) != 0 {
		t.Fatalf("not off: %+v, %d violations", got, len(m.code.check.result.Violations))
	}
	setLimit(t, m, "lines-code", "default")
	if got := settingOf(limitsOf(t, m), "lines-code"); got.Limit != 500 || got.Origin != code.OriginDefault {
		t.Fatalf("not reset: %+v", got)
	}
}

func TestCheckExceptionNeedsAReasonAndLiftsOneFile(t *testing.T) {
	m := codeModel(t, inventedFiles)
	openCode(m, tabCheck)
	setLimit(t, m, "lines-code", "3")
	press(m, "E")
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
	openCode(m, tabCheck)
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
	openCode(m, tabCheck)
	setLimit(t, m, "lines-code", "3")
	press(m, "F")
	press(m, "y")
	if fr := limitsOf(t, m).Frozen; m.projects.dialog != nil || len(fr) != 1 || fr[0].Value != 11 {
		t.Fatalf("frozen %+v", fr)
	}
	press(m, "F")
	if m.projects.dialog != nil {
		t.Fatal("a second freeze is offered")
	}
	o, _ := m.marked()
	if err := os.WriteFile(filepath.Join(o.Path, "main.go"), []byte("package main\n\n\n\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	press(m, "L")
	fr := limitsOf(t, m).Frozen
	if len(fr) != 1 || fr[0].Value != 6 || !strings.Contains(ansi.Strip(m.view), "1 lowered, 0 removed") {
		t.Fatalf("frozen %+v:\n%s", fr, ansi.Strip(m.view))
	}
}

// codeKeys are the keys of the tabs of Code, with what the footer and the overview say about each.
var codeKeys = []struct{ key, hint, explain string }{
	{"s", "s sort", "Changes the order of the files."},
	{"b", "b compare base", "Marks the commit to compare with."},
	{"E", "E exception", "Adds an exception for one file and rule."},
	{"d", "d remove exception", "Removes an exception from the limits."},
	{"F", "F freeze", "Freezes the current overruns."},
	{"L", "L lower", "Lowers the frozen values to the current ones."},
}

// codeState is a tab of Code in one state and the keys of codeKeys that do something there.
type codeState struct {
	name  string
	build buildFunc
	want  []string
}

func codeTabStates() []codeState {
	ctx := context.Background()
	check := func(with func(*testing.T, *model, core.Project)) buildFunc {
		return func(t *testing.T) *model {
			m := codeModel(t, inventedFiles)
			openCode(m, tabCheck)
			o, _ := m.marked()
			with(t, m, o.Project)
			m.reloadCode()
			m.refresh()
			return m
		}
	}
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	except := func(t *testing.T, m *model, p core.Project) {
		_, err := code.AddException(ctx, m.store, p, "tool.py", "lines-code", "9", "sample")
		must(t, err)
	}
	over := func(t *testing.T, m *model, _ core.Project) { setLimit(t, m, "lines-code", "3") }
	freeze := func(t *testing.T, m *model, p core.Project) {
		over(t, m, p)
		_, err := code.Freeze(ctx, m.store, p)
		must(t, err)
	}
	return []codeState{
		{"files", func(t *testing.T) *model { return codeModel(t, inventedFiles) }, []string{"s"}},
		{"history", func(t *testing.T) *model { return historyModel(t, "second") }, []string{"b"}},
		{"history without commits", func(t *testing.T) *model {
			m := codeModel(t, inventedFiles)
			openCode(m, tabHistory)
			return m
		}, nil},
		{"check without violations, exceptions and frozen values", check(func(*testing.T, *model, core.Project) {}), []string{"E"}},
		{"check with violations", check(over), []string{"E", "F"}},
		{"check with an exception", check(except), []string{"E", "d"}},
		{"check with frozen values", check(freeze), []string{"E", "L"}},
		{"check with all", check(func(t *testing.T, m *model, p core.Project) { freeze(t, m, p); except(t, m, p) }), []string{"E", "d", "L"}},
		{"files without project", func(t *testing.T) *model { m := newTestModel(t); openCode(m, tabFiles); return m }, nil},
		{"history without project", func(t *testing.T) *model { m := newTestModel(t); openCode(m, tabHistory); return m }, nil},
		{"check without project", func(t *testing.T) *model { m := newTestModel(t); openCode(m, tabCheck); return m }, nil},
	}
}

func TestEachTabOfCodeOffersWhatDoesSomethingNow(t *testing.T) {
	for _, c := range codeTabStates() {
		t.Run(c.name, func(t *testing.T) {
			m := c.build(t)
			m.Update(tea.WindowSizeMsg{Width: 200, Height: 50})
			footer := lastLine(m)
			press(m, "k")
			overview := screen(m)
			for _, k := range codeKeys {
				wants := slices.Contains(c.want, k.key)
				if got := contains(footer, k.hint); got != wants {
					t.Errorf("%q in the footer %v, want %v: %s", k.hint, got, wants, footer)
				}
				if got := contains(overview, k.explain); got != wants {
					t.Errorf("%q in the overview %v, want %v:\n%s", k.explain, got, wants, overview)
				}
			}
			page := keyProbe{state: pageState{c.name, c.build}}
			for _, k := range []string{"s", "b", "E", "d", "F", "L", "a", "h", "p", "z", "u"} {
				if got, wants := page.acts(t, keyOf(kit.Action{DefaultKeys: []string{k}})), slices.Contains(c.want, k); got != wants {
					t.Errorf("%q does something %v, want %v", k, got, wants)
				}
			}
		})
	}
}

func TestTheTabsOfCodeTakeArrowsAndClicks(t *testing.T) {
	m := codeModel(t, inventedFiles)
	m.prefs.MouseEnabled = true
	m.zone = kit.ZoneTabs
	m.refresh()
	at := func(page string, zone kit.FocusZone) {
		t.Helper()
		if m.page() != page || m.zone != zone {
			t.Fatalf("page %q, focus %q, want %q, %q", m.page(), m.zone, page, zone)
		}
	}
	pressKey(m, tea.KeyDown)
	pressKey(m, tea.KeyRight)
	at(onHistory, kit.ZoneSubtabs)
	pressKey(m, tea.KeyRight)
	at(onCheck, kit.ZoneSubtabs)
	enter(m)
	at(onCheck, kit.ZoneRows)
	pressKey(m, tea.KeyEscape)
	at(onCheck, kit.ZoneSubtabs)
	click(t, m, "Files", "History")
	at(onFiles, kit.ZoneSubtabs)
	click(t, m, "main_test.go", "")
	at(onFiles, kit.ZoneRows)
	pressKey(m, tea.KeyUp)
	at(onFiles, kit.ZoneRows)
	pressKey(m, tea.KeyUp)
	at(onFiles, kit.ZoneSubtabs)
}

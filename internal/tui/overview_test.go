package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// lastLine is the footer of the screen.
func lastLine(m *model) string {
	lines := strings.Split(strings.TrimRight(screen(m), "\n"), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func inGerman(t *testing.T, m *model) {
	t.Helper()
	m.prefs.Language = uiprefs.LanguageGerman
	if err := m.rebuildText(); err != nil {
		t.Fatal(err)
	}
	m.refresh()
}

func TestOverviewOpensWithKAndF4AndClosesAgain(t *testing.T) {
	for _, open := range []tea.KeyPressMsg{{Code: 'k', Text: "k"}, {Code: tea.KeyF4}} {
		m := newTestModel(t)
		invent(t, m)
		m.Update(open)
		if m.actions == nil || !contains(screen(m), "Adds a project by the path") || !contains(screen(m), "Opens the list of all pages") {
			t.Fatalf("%v did not open the overview:\n%s", open, screen(m))
		}
		for _, closing := range []tea.KeyPressMsg{{Code: tea.KeyEscape}, {Code: 'k', Text: "k"}, {Code: tea.KeyF4}} {
			m.Update(closing)
			if m.actions != nil {
				t.Fatalf("%v did not close it", closing)
			}
			m.Update(open)
		}
	}
}

func TestOverviewRowRunsItsActionByEnterAndByClick(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	m.prefs.MouseEnabled = true
	m.refresh()
	press(m, "k")
	enter(m)
	if m.actions != nil || m.projects.dialog == nil || m.projects.removing != "" || m.projects.testDialog != noTestDialog {
		t.Fatalf("enter on the first row did not open the dialog to add a project:\n%s", screen(m))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "k")
	click(t, m, "Starts a recipe", "")
	if m.actions != nil || m.projects.testDialog != startDialog {
		t.Fatalf("a click on the row of start did not open its dialog:\n%s", screen(m))
	}
}

func TestOverviewClosesOnAClickBesideIt(t *testing.T) {
	m := newTestModel(t)
	m.prefs.MouseEnabled = true
	m.refresh()
	press(m, "k")
	m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft})
	if m.actions != nil {
		t.Fatalf("the overview stayed open:\n%s", screen(m))
	}
}

func TestOverviewRowOfBackGoesBackWhileTheKeyOfBackOnlyCloses(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaTests)
	inventRuns(m)
	enter(m)
	m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.actions != nil || m.tests.log == nil {
		t.Fatalf("esc: overview %v, log open %v", m.actions != nil, m.tests.log != nil)
	}
	m.prefs.MouseEnabled = true
	m.refresh()
	press(m, "k")
	click(t, m, "Goes back one step", "")
	if m.actions != nil || m.tests.log != nil {
		t.Fatalf("the row of back: overview %v, log open %v", m.actions != nil, m.tests.log != nil)
	}
}

func TestOverviewKeepsTheKeysOfItsRows(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	press(m, "k")
	press(m, "j")
	if m.actions != nil || m.projects.dialog == nil {
		t.Fatalf("the key of a row did not run it: overview %v, dialog %v", m.actions != nil, m.projects.dialog != nil)
	}
}

func TestFooterNamesNeitherThemeNorLanguageAndKeepsTheOverviewKey(t *testing.T) {
	for _, st := range pageStates() {
		for _, lang := range []string{"en", "de"} {
			t.Run(st.name+" "+lang, func(t *testing.T) {
				m := st.build(t)
				if lang == "de" {
					inGerman(t, m)
				}
				footer := lastLine(m)
				var keys []string
				for _, g := range strings.Split(footer, "  ") {
					if f := strings.Fields(g); len(f) > 0 {
						keys = append(keys, f[0])
					}
				}
				if slices.Contains(keys, "t") || slices.Contains(keys, "l") || contains(footer, "theme") || contains(footer, "Thema") {
					t.Errorf("footer %q names theme or language", footer)
				}
				if want := map[string]string{"en": "k actions", "de": "k Aktionen"}[lang]; !contains(footer, want) {
					t.Errorf("footer %q has no %q", footer, want)
				}
				for _, want := range []string{"?", "m", "q"} {
					if !slices.Contains(keys, want) {
						t.Errorf("footer %q has no %q", footer, want)
					}
				}
			})
		}
	}
}

func TestGoldenActionOverview(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		press(m, "k")
		checkGolden(t, "actions."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		press(m, "m")
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		withHosts(t, m)
		openArea(m, areaHosts)
		press(m, "down")
		press(m, "k")
		checkGolden(t, "actions-hosts."+lang.code+".golden", m)
	}
}

package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// barButtons are the labels in the action bar of the page.
func barButtons(m *model) []string {
	line := strings.Split(screen(m), "\n")[m.frame.Workspace(m.frameSpec()).Y-1]
	var labels []string
	for _, part := range strings.Split(line, "•") {
		for _, label := range strings.Split(part, "  ") { // the room between both ends
			if label = strings.TrimSpace(label); label != "" {
				labels = append(labels, label)
			}
		}
	}
	return labels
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
		if actionsOf(m) == nil || !contains(screen(m), "Adds a project by the path") || !contains(screen(m), "Opens the list of all pages") {
			t.Fatalf("%v did not open the overview:\n%s", open, screen(m))
		}
		for _, closing := range []tea.KeyPressMsg{{Code: tea.KeyEscape}, {Code: 'k', Text: "k"}, {Code: tea.KeyF4}} {
			m.Update(closing)
			if actionsOf(m) != nil {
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
	if actionsOf(m) != nil || m.page() != onProject {
		t.Fatalf("enter on the first row did not open the project:\n%s", screen(m))
	}
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	press(m, "k")
	click(t, m, "Starts the marked recipe", "")
	if actionsOf(m) != nil || m.projects.testDialog != startDialog {
		t.Fatalf("a click on the row of start did not open its dialog:\n%s", screen(m))
	}
}

func TestOverviewClosesOnAClickBesideIt(t *testing.T) {
	m := newTestModel(t)
	m.prefs.MouseEnabled = true
	m.refresh()
	press(m, "k")
	m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft})
	if actionsOf(m) != nil {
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
	if actionsOf(m) != nil || m.tests.log == nil {
		t.Fatalf("esc: overview %v, log open %v", actionsOf(m) != nil, m.tests.log != nil)
	}
	m.prefs.MouseEnabled = true
	m.refresh()
	press(m, "k")
	click(t, m, "Goes back one step", "")
	if actionsOf(m) != nil || m.tests.log != nil {
		t.Fatalf("the row of back: overview %v, log open %v", actionsOf(m) != nil, m.tests.log != nil)
	}
}

func TestOverviewKeepsTheKeysOfItsRows(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	press(m, "k")
	press(m, "n")
	if actionsOf(m) != nil || m.projects.dialog == nil {
		t.Fatalf("the key of a row did not run it: overview %v, dialog %v", actionsOf(m) != nil, m.projects.dialog != nil)
	}
}

func TestTheBarNamesNoSettingNoKeyAndEndsWithActionsAndHelp(t *testing.T) {
	for _, st := range pageStates() {
		for _, lang := range []string{"en", "de"} {
			t.Run(st.name+" "+lang, func(t *testing.T) {
				m := st.build(t)
				if lang == "de" {
					inGerman(t, m)
				}
				bar := barButtons(m)
				if ends := map[string][]string{"en": {"actions", "help"}, "de": {"Aktionen", "Hilfe"}}[lang]; !slices.Equal(bar[max(len(bar)-2, 0):], ends) {
					t.Errorf("the bar %q does not end with %q", bar, ends)
				}
				if text := strings.Join(bar, " "); contains(text, "theme") || contains(text, "Design") {
					t.Errorf("the bar %q names a setting", bar)
				}
				for _, label := range bar {
					if key, _, _ := strings.Cut(label, " "); len([]rune(key)) == 1 || key == "enter" || key == "esc" {
						t.Errorf("the button %q shows a key", label)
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

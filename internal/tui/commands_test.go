package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// typeLine types text into the open command line.
func typeLine(m *model, text string) {
	for _, r := range text {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// runCommand opens the command line, types the name and presses enter, and runs what that starts.
func runCommand(m *model, name string) {
	press(m, ":")
	typeLine(m, name)
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
}

// command is a page or a project the command line must reach: what to type and where it leads.
type command struct {
	name, page, project string
	entry               bool
}

// pageCommands derive the expected commands of the pages from the areas, as the line does, and the commands of the
// projects from the store.
func pageCommands(t *testing.T, m *model) []command {
	t.Helper()
	var want []command
	for _, a := range areas() {
		title := strings.ToLower(m.text.Lookup(a.Title))
		want = append(want, command{name: title, page: pageName(a.ID, a.firstTab())})
		for _, tab := range a.Tabs {
			name := title + " " + strings.ToLower(m.text.Lookup(tab.Title))
			if tab.ID == tabCheck {
				name = m.text.Lookup(textCmdCheckName) // the one command that leads to the check
			}
			want = append(want, command{name: name, page: pageName(a.ID, tab.ID)})
		}
		for _, tab := range a.entry {
			want = append(want, command{name: title + " " + strings.ToLower(m.text.Lookup(tab.Title)), page: pageName(a.ID, tab.ID), entry: true})
		}
	}
	all, err := m.store.Projects(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		want = append(want, command{name: m.text.Lookup(textCmdProject) + " " + strings.ToLower(p.Name), page: onProject, project: p.ID})
	}
	return want
}

func TestEveryPageAndProjectHasACommandThatLeadsThere(t *testing.T) {
	for _, lang := range []string{uiprefs.LanguageEnglish, uiprefs.LanguageGerman} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		for _, c := range pageCommands(t, m) {
			if c.entry {
				runCommand(m, m.text.Lookup(textCmdProject)+" shop")
			}
			runCommand(m, c.name)
			if m.commandLine() != nil || m.page() != c.page || c.project != "" && m.projects.open != c.project {
				t.Errorf("%s %q: page %q, open %q, line open %v, want %q %q", lang, c.name, m.page(), m.projects.open, m.commandLine() != nil, c.page, c.project)
			}
		}
	}
}

func TestACommandThatCannotActNamesItsReason(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	for name, reason := range map[string]string{
		"start test":       "Open a project in Projects, go to",
		"cancel test":      "A test cancels where it runs",
		"service start":    "The service is not supported on",
		"projects recipes": "Open a project in Projects",
	} {
		press(m, ":")
		typeLine(m, name)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.commandLine() == nil || !contains(screen(m), reason) {
			t.Errorf("%q: line open %v, no %q on:\n%s", name, m.commandLine() != nil, reason, screen(m))
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
}

func TestServiceCommandsFollowTheStateOfTheService(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true, Linger: true})
	m.setArea(areaTests)
	for name, want := range map[string]string{"service stop": "not running", "service restart": "not running"} {
		press(m, ":")
		typeLine(m, name)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if !contains(screen(m), want) {
			t.Errorf("%q: no %q on:\n%s", name, want, screen(m))
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
	runCommand(m, "service start")
	if m.area != areaHosts || !slices.Equal(f.did, []string{"start"}) {
		t.Fatalf("area %q, did %v", m.area, f.did)
	}
}

func TestCommandsKeepTheQuestionsOfTheKeys(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 1})
	f.status.Tests = 2
	for name, step := range map[string]string{"service restart": "restart", "service stop": "stop", "service remove": "remove"} {
		f.did = nil
		m.setArea(areaTests)
		runCommand(m, name)
		wantScreen(t, m, "tests of the service: 2")
		if len(f.did) != 0 || m.area != areaHosts {
			t.Fatalf("%q did %v on %q before a yes", name, f.did, m.area)
		}
		act(m, "y")
		if !slices.Equal(f.did, []string{step}) {
			t.Fatalf("%q did %v, want %s", name, f.did, step)
		}
	}
}

func TestStartAndCancelAskWhereTheirKeysAsk(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	m.projects.recipeList.Select("0")
	runCommand(m, "start test")
	if m.projects.dialog == nil || m.projects.testDialog != startDialog {
		t.Fatalf("the recipe with parameters starts without asking:\n%s", screen(m))
	}
	pressKey(m, tea.KeyEscape)
	inventRun(t, m)
	runCommand(m, "cancel test")
	if m.projects.dialog == nil || m.projects.testDialog != cancelDialog || m.test.handle == nil {
		t.Fatalf("the test is cancelled without asking:\n%s", screen(m))
	}
}

func TestCheckCodeChecksAgainWhereTheCheckIsOpen(t *testing.T) {
	m := codeModel(t, inventedFiles)
	for range 2 {
		runCommand(m, "check code")
		if m.page() != onCheck {
			t.Fatalf("the check is not open:\n%s", screen(m))
		}
	}
	var leads int
	for _, c := range m.commands() {
		if c.Action == cmdCheck || c.Tab == tabCheck {
			leads++
		}
	}
	if leads != 1 {
		t.Fatalf("%d commands lead to the check", leads)
	}
}

func TestAddProjectGoesToProjectsAndAsksForThePath(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	openTab(m, "shop", tabProject, kit.ZoneSubtabs)
	runCommand(m, "add project")
	if m.page() != onProjects || m.projects.dialog == nil {
		t.Fatalf("page %q, dialog %v", m.page(), m.projects.dialog != nil)
	}
}

// unsaved opens the form of the general settings with a change that is not saved.
func unsaved(t *testing.T, m *model) {
	t.Helper()
	m.setArea(areaSettings)
	m.currentForm()
	if err := m.form.form.SetValue(fieldMouse, kit.FormValue{Choice: choiceOff}); err != nil {
		t.Fatal(err)
	}
	m.zone = kit.ZoneSubtabs
	m.refresh()
}

func TestAnUnsavedFormAsksBeforeAnyCommandLeavesIt(t *testing.T) {
	for name, after := range map[string]func(*testing.T, *model, *fakeService){
		"tests":       func(t *testing.T, m *model, _ *fakeService) { wantPage(t, m, onTests) },
		"add project": func(t *testing.T, m *model, _ *fakeService) { wantPage(t, m, onProjects); wantDialog(t, m) },
		"service stop": func(t *testing.T, m *model, f *fakeService) {
			wantPage(t, m, onHosts)
			if !slices.Equal(f.did, []string{"stop"}) {
				t.Errorf("did %v", f.did)
			}
		},
	} {
		m, f := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 1})
		unsaved(t, m)
		runCommand(m, name)
		if m.leaving == nil || m.page() != onSettings+"/"+string(tabGeneral) || len(f.did) != 0 {
			t.Fatalf("%q does not ask first: page %q, did %v", name, m.page(), f.did)
		}
		act(m, "y")
		after(t, m, f)
	}
}

func TestAnUnsavedFormKeepsItsAnswerNo(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 1})
	unsaved(t, m)
	runCommand(m, "service stop")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.page() != onSettings+"/"+string(tabGeneral) || len(f.did) != 0 || !m.formDirty() {
		t.Fatalf("page %q, did %v, dirty %v", m.page(), f.did, m.formDirty())
	}
}

func wantPage(t *testing.T, m *model, page string) {
	t.Helper()
	if m.page() != page {
		t.Errorf("page %q, want %q", m.page(), page)
	}
}

func wantDialog(t *testing.T, m *model) {
	t.Helper()
	if m.projects.dialog == nil {
		t.Error("no dialog")
	}
}

func TestAClickOnAMatchRunsItAlsoWhereTheLineIsInTheWorkspace(t *testing.T) {
	for _, size := range [][2]int{{testWidth, testHeight}, {minWidth, minHeight}} {
		m := newTestModel(t)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		press(m, ":")
		typeLine(m, "tests")
		click(t, m, "go tests", "")
		if m.commandLine() != nil || m.area != areaTests {
			t.Errorf("%v: line open %v, area %q:\n%s", size, m.commandLine() != nil, m.area, screen(m))
		}
		press(m, ":")
		click(t, m, "esc", "")
		if m.commandLine() != nil {
			t.Errorf("%v: the key line does not take the click:\n%s", size, screen(m))
		}
	}
}

func TestPasteWheelAndCtrlCBelongToTheLine(t *testing.T) {
	m := newTestModel(t)
	m.setArea(areaTests)
	press(m, ":")
	m.Update(tea.PasteMsg{Content: "tests"})
	if m.commandLine().Query() != "tests" {
		t.Fatalf("query %q", m.commandLine().Query())
	}
	pressKey(m, tea.KeyBackspace)
	pressKey(m, tea.KeyBackspace)
	pressKey(m, tea.KeyBackspace)
	pressKey(m, tea.KeyBackspace)
	pressKey(m, tea.KeyBackspace)
	m.Update(tea.MouseWheelMsg{X: 10, Y: 5, Button: tea.MouseWheelDown})
	enter(m)
	if m.page() != onProjects {
		t.Fatalf("the wheel did not move the choice: page %q", m.page())
	}
	press(m, ":")
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("ctrl+c does not quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c does not quit")
	}
}

func TestAColonIsTextInAFieldThatTakesText(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	openTab(m, "shop", tabOptions, kit.ZoneRows)
	m.currentForm().Focus(core.SettingJUnit)
	press(m, ":")
	if m.commandLine() != nil || !strings.Contains(m.form.form.Values()[core.SettingJUnit].Text, ":") {
		t.Fatalf("the colon opened the line or was lost:\n%s", screen(m))
	}
}

// oddProjects adds projects whose names are hard for a command: that of a page, with blanks and capitals, with
// control characters, alike after the cleaning, and nothing a name could hold.
func oddProjects(t *testing.T, m *model) map[string]string {
	t.Helper()
	names := map[string]string{"p1": "tests", "p2": "Start  Test", "p3": "a\x1b[31mb", "p4": "a b", "p5": "A\tB", "p6": "\U0001D400", "p7": "\x07"}
	for id, name := range names {
		_, err := m.store.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES (?, ?, ?, ?)`,
			id, name, "/home/example/"+id, "2026-01-02T03:04:05Z")
		if err != nil {
			t.Fatal(err)
		}
	}
	m.reloadProjects()
	return names
}

func TestAProjectNamedLikeACommandHidesNoneAndEveryProjectIsReachable(t *testing.T) {
	m := newTestModel(t)
	names := oddProjects(t, m)
	press(m, ":")
	if m.commandLine() == nil {
		t.Fatalf("the line did not open:\n%s", screen(m))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	runCommand(m, "tests")
	wantPage(t, m, onTests)
	seen := map[string]bool{}
	for _, c := range m.commands() {
		id, ok := strings.CutPrefix(string(c.Tab), projectTab)
		if !ok {
			continue
		}
		if seen[c.Name] {
			t.Errorf("the name %q is taken twice", c.Name)
		}
		seen[c.Name] = true
		runCommand(m, c.Name)
		if m.projects.open != id || names[id] == "" {
			t.Errorf("%q opened %q, want %q", c.Name, m.projects.open, id)
		}
	}
	if len(seen) != len(names) {
		t.Errorf("%d project commands for %d projects", len(seen), len(names))
	}
	press(m, ":")
	typeLine(m, "project a")
	if strings.Contains(m.view, "\x1b[31m") || strings.Contains(m.view, "\x07") {
		t.Errorf("a project name reaches the screen unescaped: %q", m.view)
	}
}

func TestGoldenCommands(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		press(m, ":")
		checkGolden(t, "commands."+lang.code+".golden", m)
		typeLine(m, "pro")
		checkGolden(t, "commands-filtered."+lang.code+".golden", m)
	}
}

// commandLine is the open command line, nil without one.
func (m *model) commandLine() *kit.CommandLine {
	line, _ := m.windows.Top().(*kit.CommandLine)
	return line
}

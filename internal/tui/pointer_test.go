package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

func wheel(m *model, x, y, steps int) {
	button := tea.MouseWheelDown
	if steps < 0 {
		button = tea.MouseWheelUp
	}
	m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: button})
}

// rowAt is the line of the screen the row id of the open list takes clicks on.
func rowAt(t *testing.T, m *model, id kit.ItemID) int {
	t.Helper()
	for _, target := range m.workTargets {
		if target.Item == string(id) {
			return target.Rect.Y
		}
	}
	t.Fatalf("row %q takes no click on:\n%s", id, screen(m))
	return 0
}

// standing is what enter in a list can change.
func standing(m *model) string {
	return fmt.Sprint(m.page(), " open:", m.projects.open, " host:", m.host, " log:", m.tests.log != nil, " dialog:", m.projects.dialog != nil)
}

type listCase struct {
	name  string
	build func(*testing.T) *model
	// text is what the second row shows.
	text string
}

func listCases() []listCase {
	return []listCase{
		{"projects", shopModel, "/home/example/old"},
		{"recipes", func(t *testing.T) *model {
			m := shopModel(t)
			openTab(m, "shop", tabRecipes, kit.ZoneRows)
			inventLast(m)
			m.refresh()
			return m
		}, "check"},
		{"tests", func(t *testing.T) *model {
			m := newTestModel(t)
			openArea(m, areaTests)
			inventRuns(m)
			return m
		}, "01:35"},
		{"code", func(t *testing.T) *model { return codeModel(t, inventedFiles) }, "main_test.go"},
		{"history", func(t *testing.T) *model { return historyModel(t, "second") }, "second"},
		{"check", func(t *testing.T) *model {
			m := codeModel(t, inventedFiles)
			openCode(m, tabCheck)
			setLimit(t, m, "lines-code", "1")
			return m
		}, "tool.py"},
		{"hosts", func(t *testing.T) *model {
			m := newTestModel(t)
			withHosts(t, m)
			openArea(m, areaHosts)
			return m
		}, "build1"},
	}
}

// second marks the first row of the open list and names the one after it.
func second(t *testing.T, m *model) kit.ItemID {
	t.Helper()
	shown := m.openList().Shown()
	if len(shown) < 2 {
		t.Fatalf("too few rows on:\n%s", screen(m))
	}
	m.openList().Select(shown[0])
	m.refresh()
	return shown[1]
}

func TestAClickMarksARowAndOnlyADoubleClickDoesWhatEnterDoes(t *testing.T) {
	for _, c := range listCases() {
		t.Run(c.name, func(t *testing.T) {
			m, byKey := c.build(t), c.build(t)
			id := second(t, m)
			before := standing(m)
			y := rowAt(t, m, id)
			if line := strings.Split(screen(m), "\n")[y]; !contains(line, c.text) {
				t.Fatalf("the click target of %q lies on %q", c.text, line)
			}
			press := tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft}
			// Single clicks, each too late for a double click, only mark the row, also when it is marked already.
			for i := range 3 {
				pass(m, kit.DoubleClickTime+time.Millisecond)
				_, cmd := m.Update(press)
				settle(m, cmd)
				if got, _ := m.openList().Selected(); got != id || standing(m) != before {
					t.Fatalf("after %d single clicks %q is marked: %s, before: %s", i+1, got, standing(m), before)
				}
			}
			pass(m, kit.DoubleClickTime)
			_, cmd := m.Update(press)
			settle(m, cmd)

			byKey.openList().Select(second(t, byKey))
			_, cmd = byKey.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			settle(byKey, cmd)
			if standing(m) != standing(byKey) {
				t.Fatalf("the double click led to %s, enter to %s", standing(m), standing(byKey))
			}
		})
	}
}

func TestTheWheelMovesTheMarkOfAListOnlyOverIt(t *testing.T) {
	for _, c := range listCases() {
		t.Run(c.name, func(t *testing.T) {
			m := c.build(t)
			next := second(t, m)
			first, _ := m.openList().Selected()
			y := rowAt(t, m, next)
			steps := []struct {
				y, steps int
				want     kit.ItemID
			}{{0, 1, first}, {y, 1, next}, {y, -1, first}, {y, -1, first}}
			for i, s := range steps {
				wheel(m, 5, s.y, s.steps)
				if got, _ := m.openList().Selected(); got != s.want {
					t.Fatalf("step %d: %q is marked, want %q", i, got, s.want)
				}
			}
		})
	}
}

func TestNothingReactsWhileTheMouseIsOff(t *testing.T) {
	for _, c := range listCases() {
		t.Run(c.name, func(t *testing.T) {
			m := c.build(t)
			y := rowAt(t, m, second(t, m))
			m.prefs.MouseEnabled = false
			m.refresh()
			before := m.view
			wheel(m, 5, y, 1)
			m.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
			m.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
			if m.view != before {
				t.Fatalf("the mouse is off but changed the screen to:\n%s", screen(m))
			}
		})
	}
	m := shopModel(t)
	m.prefs.MouseEnabled = false
	press(m, "d")
	before := m.view
	click(t, m, "Cancel", "Remove")
	if m.projects.dialog == nil || m.view != before {
		t.Fatalf("the mouse is off but answered the dialog:\n%s", screen(m))
	}
	pressKey(m, tea.KeyEscape)
	press(m, "?")
	before = m.view
	wheel(m, 40, 12, 1)
	click(t, m, "close", "")
	if helpOf(m) == nil || m.view != before {
		t.Fatalf("the mouse is off but moved the help:\n%s", screen(m))
	}
}

func TestADialogIsAnsweredByTheMouseAlone(t *testing.T) {
	m := shopModel(t)
	press(m, "d")
	marked, _ := m.projects.list.Selected()
	for y := range testHeight {
		// the first column lies beside the dialog, over the tabs, the list and the footer
		m.Update(tea.MouseClickMsg{X: 1, Y: y, Button: tea.MouseLeft})
		wheel(m, 1, y, 1)
	}
	if now, _ := m.projects.list.Selected(); m.projects.dialog == nil || now != marked || m.page() != onProjects {
		t.Fatalf("a click beside the dialog reached %s, marked %q", standing(m), now)
	}
	click(t, m, "Cancel", "Remove")
	if m.projects.dialog != nil || len(m.projects.overview) != 3 {
		t.Fatalf("cancel left the dialog or removed a project:\n%s", screen(m))
	}
	press(m, "d")
	click(t, m, "Remove", "Cancel")
	if m.projects.dialog != nil || len(m.projects.overview) != 2 {
		t.Fatalf("the answer did not remove the project:\n%s", screen(m))
	}
}

func TestASuggestionIsTakenByTheMouse(t *testing.T) {
	m := newTestModel(t)
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "invented"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	press(m, "n")
	typeText(m, "~/inv")
	doubleClick(t, m, "~/invented", "~/invented")
	if got := m.projects.dialog.Value(); !strings.HasPrefix(got, "~/invented") {
		t.Fatalf("the clicked suggestion left %q:\n%s", got, screen(m))
	}
	click(t, m, "Add", "Cancel")
	if m.projects.dialog != nil || len(m.projects.overview) != 1 {
		t.Fatalf("the project was not added:\n%s", screen(m))
	}
}

func TestAClickBesideAQuestionThatRemovesLeavesItOpen(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true, Running: true, Linger: true})
	act(m, "d")
	m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft})
	if m.projects.dialog == nil {
		t.Fatal("a click beside the dialog of the service closed it")
	}
	click(t, m, "Cancel", "Remove")
	if m.projects.dialog != nil || len(f.did) != 0 {
		t.Fatalf("dialog %v, done %v", m.projects.dialog != nil, f.did)
	}
}

func TestTheHelpTurnsAndClosesByTheMouse(t *testing.T) {
	m := newStartModel(t)
	m.refresh()
	press(m, "?")
	top := m.view
	wheel(m, 40, 12, 1)
	if m.view == top {
		t.Fatal("the wheel did not scroll the help")
	}
	wheel(m, 40, 12, -1)
	if m.view != top {
		t.Fatalf("the wheel did not scroll back:\n%s", screen(m))
	}
	m.Update(tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
	if helpOf(m) == nil || m.page() != onOverview {
		t.Fatalf("a click beside the help reached %s", standing(m))
	}
	topic, _ := helpOf(m).Page()
	click(t, m, "o overview", "search")
	click(t, m, "Recipes", "      Recipes")
	if now, _ := helpOf(m).Page(); now == topic {
		t.Fatalf("the page %q stayed:\n%s", now, screen(m))
	}
	click(t, m, "esc/?", "close")
	if helpOf(m) != nil {
		t.Fatalf("close left the help open:\n%s", screen(m))
	}
}

// On a terminal too small for a layer over the screen, it stands in the workspace with its keys in the footer.
func TestLayersTakeClicksInTheWorkspaceToo(t *testing.T) {
	m := shopModel(t)
	m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	press(m, "d")
	click(t, m, "Projects", "")
	if m.projects.dialog == nil {
		t.Fatal("the tab of an area took a click behind the dialog")
	}
	click(t, m, "Cancel", "Remove")
	if m.projects.dialog != nil {
		t.Fatalf("the click did not answer the dialog:\n%s", screen(m))
	}
	press(m, "?")
	top := m.view
	wheel(m, 5, 6, 1)
	if m.view == top {
		t.Fatalf("the wheel did not scroll the help:\n%s", screen(m))
	}
	click(t, m, "close", "")
	if helpOf(m) != nil {
		t.Fatalf("the click did not close the help:\n%s", screen(m))
	}
}

// A list has at least three rows, which a low terminal cuts; what is cut takes no click over the footer.
func TestARowOutOfSightTakesNoClick(t *testing.T) {
	for _, c := range listCases() {
		t.Run(c.name, func(t *testing.T) {
			m := c.build(t)
			m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
			room := m.frame.Workspace(m.frameSpec())
			for _, target := range m.workTargets {
				if r := target.Rect; r.Y < room.Y || r.Y+r.Height > room.Y+room.Height {
					t.Errorf("%q takes clicks in the lines %d to %d, the page has %+v", target.Item, r.Y, r.Y+r.Height-1, room)
				}
			}
		})
	}
}

func TestAQuestionOverTheHelpTakesTheClicks(t *testing.T) {
	m, _ := serviceModel(t, daemon.Status{Installed: true, Running: true, Linger: true, Tests: 1})
	press(m, "?")
	m.Update(serviceMsg{status: m.hosts.service.status, ask: actServiceStop})
	click(t, m, "Keep", "Stop")
	if m.projects.dialog != nil || helpOf(m) == nil {
		t.Fatalf("the question stayed or took the help with it:\n%s", screen(m))
	}
}

type wheelCase struct {
	name  string
	build func(*testing.T) *model
	// at is what a notch of the wheel moves there.
	at func(*model) any
}

func wheelCases() []wheelCase {
	focused := func(m *model) any { return m.currentForm().Focused() }
	settings := func(tab kit.TabID) func(*testing.T) *model {
		return func(t *testing.T) *model {
			m := newTestModel(t)
			openSettings(m, tab, kit.ZoneSubtabs)
			return m
		}
	}
	return []wheelCase{
		{"overview", fullDash, func(m *model) any { return m.dash.key }},
		{"project", func(t *testing.T) *model {
			m := smallModel(t, tabProject)
			m.refresh()
			return m
		}, func(m *model) any { return m.projects.offset }},
		{"general", settings(tabGeneral), focused},
		{"budget", settings(tabBudget), focused},
		{"options", optionsModel, focused},
		{"options in the smallest terminal", func(t *testing.T) *model { return smallModel(t, tabOptions) }, focused},
	}
}

// wheelRow is a line in the content of every page and layer, in both sizes of the terminal.
const wheelRow = 6

func TestTheWheelMovesAPageOnlyOverItsContent(t *testing.T) {
	for _, c := range wheelCases() {
		t.Run(c.name, func(t *testing.T) {
			m := c.build(t)
			first := c.at(m)
			for _, y := range []int{0, 1, m.frame.Workspace(m.frameSpec()).Y - 1} {
				wheel(m, 5, y, 1)
				if got := c.at(m); got != first {
					t.Fatalf("the wheel in line %d moved from %v to %v", y, first, got)
				}
			}
			wheel(m, 5, wheelRow, 1)
			if c.at(m) == first {
				t.Fatalf("the wheel did not move on from %v:\n%s", first, screen(m))
			}
			for range 2 {
				wheel(m, 5, wheelRow, -1)
				if got := c.at(m); got != first {
					t.Fatalf("the wheel led back to %v, want %v", got, first)
				}
			}
			m.prefs.MouseEnabled = false
			m.refresh()
			before := m.view
			wheel(m, 5, wheelRow, 1)
			if c.at(m) != first || m.view != before {
				t.Fatalf("the mouse is off but the wheel changed the screen to:\n%s", screen(m))
			}
		})
	}
}

func TestTheWheelMovesTheMenuAndTheActionsAndNothingBehind(t *testing.T) {
	for _, c := range wheelCases() {
		for _, open := range []func(*model){(*model).openMenu, (*model).openActions} {
			m := c.build(t)
			first := c.at(m)
			open(m)
			m.refresh()
			top := m.view
			wheel(m, m.width/2, wheelRow, 1)
			if m.view == top { // the menu opens on the last page
				wheel(m, m.width/2, wheelRow, -1)
			}
			if m.view == top {
				t.Fatalf("%s: the wheel did not move the mark:\n%s", c.name, screen(m))
			}
			if got := c.at(m); got != first {
				t.Fatalf("%s: the page behind moved from %v to %v", c.name, first, got)
			}
			m.prefs.MouseEnabled = false
			m.refresh()
			off := m.view
			wheel(m, m.width/2, wheelRow, 1)
			m.Update(tea.MouseClickMsg{X: m.width / 2, Y: wheelRow, Button: tea.MouseLeft})
			if m.view != off {
				t.Fatalf("%s: the mouse is off but changed the screen to:\n%s", c.name, screen(m))
			}
		}
	}
}

func TestTheMenuAndTheActionsTakeClicksInTheSmallestTerminal(t *testing.T) {
	m := shopModel(t)
	m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	press(m, "m")
	m.Update(tea.MouseClickMsg{X: 5, Y: 1, Button: tea.MouseLeft})
	if menuOf(m) == nil || m.page() != onProjects {
		t.Fatalf("a tab behind the menu took a click:\n%s", screen(m))
	}
	click(t, m, "back", "choose")
	if menuOf(m) != nil || m.page() != onProjects {
		t.Fatalf("the click did not close the menu:\n%s", screen(m))
	}
	press(m, "m")
	click(t, m, "      Runs", "")
	if menuOf(m) != nil || m.area != areaTests {
		t.Fatalf("the click in the menu led to %s:\n%s", standing(m), screen(m))
	}
	m.setArea(areaProjects)
	m.refresh()
	press(m, "k")
	click(t, m, "close", "")
	if actionsOf(m) != nil {
		t.Fatalf("the click did not close the actions:\n%s", screen(m))
	}
	press(m, "k")
	wheel(m, m.width/2, wheelRow, 1)
	click(t, m, "Adds a project", "")
	if actionsOf(m) != nil || m.projects.dialog == nil {
		t.Fatalf("the click did not run the action:\n%s", screen(m))
	}
}

func TestTheScrollBarOfAListIsDragged(t *testing.T) {
	m := newTestModel(t)
	for i := range 60 {
		if _, err := m.store.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES (?1, ?1, '/home/example/' || ?1, '2026-01-02T03:04:05Z')`,
			fmt.Sprintf("p%02d", i)); err != nil {
			t.Fatal(err)
		}
	}
	m.reloadProjects()
	m.projects.list.Select("p00")
	m.refresh()
	x, top := m.width-1, rowAt(t, m, "p00")
	m.Update(tea.MouseClickMsg{X: x, Y: top, Button: tea.MouseLeft})
	m.Update(tea.MouseMotionMsg{X: x, Y: m.height - 1, Button: tea.MouseLeft})
	if !contains(screen(m), "p59") || contains(screen(m), "p00") {
		t.Fatalf("dragging did not lead to the end of the list:\n%s", screen(m))
	}
	m.Update(tea.MouseReleaseMsg{X: x, Y: m.height - 1, Button: tea.MouseLeft})
	before := m.view
	m.Update(tea.MouseMotionMsg{X: x, Y: top})
	if m.view != before || m.projects.open != "" {
		t.Fatalf("the bar still follows after the release:\n%s", screen(m))
	}
}

// A click beside an open list of values closes the list and does nothing else.
func TestAClickBesideAnOpenListOfValuesOnlyClosesIt(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabGeneral, kit.ZoneRows)
	for _, beside := range []string{"Tests", "qargus"} {
		enter(m)
		if !m.currentForm().Open() {
			t.Fatalf("no list of values:\n%s", screen(m))
		}
		click(t, m, beside, "")
		if m.currentForm().Open() || m.page() != onGeneral || m.formDirty() {
			t.Fatalf("a click on %q: open %v, page %q", beside, m.currentForm().Open(), m.page())
		}
	}
}

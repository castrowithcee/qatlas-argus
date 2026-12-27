package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

func rightClick(m *model, y int) {
	m.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseRight})
}

// rowMenu is the context menu on top of the screen, nil for none.
func rowMenu(m *model) *kit.ContextMenu { return topOf[kit.ContextMenu](m) }

// checkMenu wants the open menu to hold the possible actions of the page, each of which the overview lists too.
func checkMenu(t *testing.T, m *model) {
	t.Helper()
	menu := rowMenu(m)
	if menu == nil {
		t.Fatalf("no context menu:\n%s", screen(m))
	}
	var want []kit.ActionID
	for _, a := range m.possible() {
		if m.pageSpecific(a) {
			want = append(want, a.ID)
		}
	}
	if got := menu.Actions(); len(got) == 0 || !slices.Equal(got, want) {
		t.Fatalf("the menu lists %v, possible are %v", got, want)
	}
	listed, _ := m.overviewLists()
	for _, id := range menu.Actions() {
		if !slices.ContainsFunc(listed, func(r kit.ActionOverviewRow) bool { return r.Action == id }) {
			t.Fatalf("%q is not in the action overview", id)
		}
	}
}

func TestTheContextMenuOfARowListsWhatIsPossibleThere(t *testing.T) {
	for _, c := range listCases() {
		t.Run(c.name, func(t *testing.T) {
			m := c.build(t)
			id := second(t, m)
			rightClick(m, rowAt(t, m, id))
			if got, _ := m.openList().Selected(); got != id {
				t.Fatalf("%q is marked, want %q", got, id)
			}
			checkMenu(t, m)
			pressKey(m, tea.KeyEscape)
			if rowMenu(m) != nil {
				t.Fatal("back did not close the menu")
			}
		})
	}
}

func TestTheContextMenuOfTheOverviewMarksTheRow(t *testing.T) {
	m := shopModel(t)
	openArea(m, areaOverview)
	rows := m.dashRows()
	row := rows[len(rows)-1]
	i := slices.IndexFunc(m.workTargets, func(k kit.Target) bool { return k.Item == row.key })
	rightClick(m, m.workTargets[i].Rect.Y)
	if m.dash.key != row.key || m.area != areaOverview {
		t.Fatalf("%q is marked on %q, want %q", m.dash.key, m.area, row.key)
	}
	checkMenu(t, m)
}

func TestALongPressOnTheOverviewAsksForTheMenuAndAShortOneOpens(t *testing.T) {
	m := shopModel(t)
	openArea(m, areaOverview)
	i := slices.IndexFunc(m.workTargets, func(k kit.Target) bool { return k.Item != "" })
	y := m.workTargets[i].Rect.Y
	hold := func(d time.Duration, up int) {
		m.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
		pass(m, d)
		m.Update(tea.MouseReleaseMsg{X: 5, Y: up, Button: tea.MouseLeft})
	}
	hold(kit.HoldTime, y)
	checkMenu(t, m)
	pressKey(m, tea.KeyEscape)
	pass(m, time.Minute)
	m.Update(tea.MouseClickMsg{X: 5, Y: y - 1, Button: tea.MouseLeft})
	if m.Update(tea.MouseReleaseMsg{X: 5, Y: y, Button: tea.MouseLeft}); m.area != areaOverview {
		t.Fatal("a press beside the row opened the row of the long press before")
	}
	pass(m, time.Minute)
	if hold(0, 0); m.area != areaOverview {
		t.Fatal("a release beside the row opened it")
	}
	pass(m, time.Minute)
	if hold(0, y); m.area == areaOverview {
		t.Fatal("a click did not open the row")
	}
}

func TestAChoiceOfTheContextMenuAsksWhatItsKeyAsks(t *testing.T) {
	m := shopModel(t)
	id := second(t, m)
	rightClick(m, rowAt(t, m, id))
	press(m, "d")
	if rowMenu(m) != nil || m.projects.dialog == nil || m.projects.removing != string(id) {
		t.Fatalf("no question about %q:\n%s", id, screen(m))
	}
}

func TestALongPressAndAltClickOpenTheMenuAlsoWithoutRightClick(t *testing.T) {
	m := shopModel(t)
	m.clicks.NoRightClick = true
	y := rowAt(t, m, second(t, m))
	rightClick(m, y)
	if rowMenu(m) != nil {
		t.Fatal("a switched off right click opened the menu")
	}
	m.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft, Mod: tea.ModAlt})
	checkMenu(t, m)
	pressKey(m, tea.KeyEscape)
	pass(m, kit.DoubleClickTime+time.Second)
	m.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
	pass(m, kit.HoldTime)
	m.Update(tea.MouseReleaseMsg{X: 5, Y: y, Button: tea.MouseLeft})
	checkMenu(t, m)
}

// buttonAt is a cell of the button that runs action.
func buttonAt(t *testing.T, m *model, action kit.ActionID) (int, int) {
	t.Helper()
	for y := range m.height {
		for x := range m.width {
			if hit := m.mouse.Hit(x, y); hit.Action == action && hit.Item == "" {
				return x, y
			}
		}
	}
	t.Fatalf("no button %q on:\n%s", action, screen(m))
	return 0, 0
}

// rest moves the pointer to the cell and waits until a tooltip is due.
func rest(m *model, x, y int) {
	m.tooltip.Delay = time.Nanosecond
	if _, cmd := m.Update(tea.MouseMotionMsg{X: x, Y: y}); cmd != nil {
		m.Update(cmd())
	}
}

func TestATooltipNamesTheEffectAndTheKey(t *testing.T) {
	m := shopModel(t)
	x, y := buttonAt(t, m, actAdd)
	explain := m.text.Lookup(textExplainAddProject)
	if strings.Contains(flat(m), explain) {
		t.Fatalf("the sentence stands there without a tooltip:\n%s", screen(m))
	}
	rest(m, x, y)
	// The tooltip wraps the sentence.
	if !strings.Contains(screen(m), explain[:20]) || !strings.Contains(screen(m), "["+m.pageKeys().Label(actAdd)+"]") {
		t.Fatalf("no tooltip:\n%s", screen(m))
	}
	off := shopModel(t)
	off.tooltip.Off = true
	rest(off, x, y)
	if strings.Contains(screen(off), explain[:20]) {
		t.Fatalf("a tooltip although off:\n%s", screen(off))
	}
}

func TestOnlyAnotherTargetRedraws(t *testing.T) {
	m := shopModel(t)
	x, y := buttonAt(t, m, actAdd)
	m.Update(tea.MouseMotionMsg{X: x, Y: y})
	m.view = "unchanged"
	if m.Update(tea.MouseMotionMsg{X: x + 1, Y: y}); m.view != "unchanged" {
		t.Fatal("a move on one target drew the screen")
	}
	if m.Update(tea.MouseMotionMsg{X: 0, Y: testHeight - 1}); m.view == "unchanged" {
		t.Fatal("leaving the target did not draw the screen")
	}
}

func TestTheTargetUnderThePointerLightsUp(t *testing.T) {
	m := shopModel(t)
	m.profile = kit.ProfileTrueColor
	m.restyle()
	m.refresh()
	x, y := buttonAt(t, m, actAdd)
	plain := m.view
	m.Update(tea.MouseMotionMsg{X: x, Y: y})
	if m.view == plain || screen(m) == "" {
		t.Fatal("nothing lights up")
	}
}

func TestNothingOfThePointerWithoutTheMouse(t *testing.T) {
	m := shopModel(t)
	x, y := buttonAt(t, m, actAdd)
	row := rowAt(t, m, second(t, m))
	m.prefs.MouseEnabled = false
	m.refresh()
	before := screen(m)
	rest(m, x, y)
	rightClick(m, row)
	if m.View().MouseMode != tea.MouseModeNone || rowMenu(m) != nil || screen(m) != before {
		t.Fatalf("mouse mode %v:\n%s", m.View().MouseMode, screen(m))
	}
}

func TestTheSettingsOfThePointer(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(uiprefs.Path(dir), "theme: terminal\nformat: 2\n"); err != nil {
		t.Fatal(err)
	}
	m := reopen(t, dir)
	if m.toast.Text != "" || m.clicks.NoRightClick || m.tooltip.Off || m.View().MouseMode != tea.MouseModeAllMotion {
		t.Fatalf("toast %q, right off %v, tooltips off %v", m.toast.Text, m.clicks.NoRightClick, m.tooltip.Off)
	}
	if err := writeFile(uiprefs.Path(dir), "right_click: false\ntooltips: false\n"); err != nil {
		t.Fatal(err)
	}
	m = reopen(t, dir)
	if m.toast.Text != "" || !m.clicks.NoRightClick || !m.tooltip.Off {
		t.Fatalf("toast %q, right off %v, tooltips off %v", m.toast.Text, m.clicks.NoRightClick, m.tooltip.Off)
	}
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldTheme, "nord")
	if again := reopen(t, dir); again.prefs.Theme != "nord" || !again.clicks.NoRightClick || !again.tooltip.Off {
		t.Fatalf("saving lost a value: %+v", again.prefs)
	}
}

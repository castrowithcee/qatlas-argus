package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// openArea opens an area the way a person does, by stepping along the tab line.
func openArea(m *model, id kit.AreaID) {
	m.zone = kit.ZoneTabs // elsewhere the arrows step the tabs of an area
	for range m.areas {
		if m.area == id {
			break
		}
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		settle(m, cmd)
	}
	if id == areaTests {
		m.zone = kit.ZoneRows // as after stepping down to the list
		m.refresh()
	}
}

// withTabbedArea adds an area that only the tests have, with two tabs; it stands for the areas with tabs to come.
func withTabbedArea(m *model) {
	m.areas = append(m.areas, area{
		Area: kit.Area{ID: "tabbed", Title: textAreaCode, Tabs: []kit.Tab{
			{ID: "first", Title: textHostLocal}, {ID: "second", Title: textHostChecking}}},
		work: func(m *model, _ kit.Rect) string { return "tab " + string(m.tab) },
	})
	m.refresh()
}

// click presses the left button once on the first cell of text in a line of the screen that holds within.
func click(t *testing.T, m *model, text, within string) {
	t.Helper()
	at := pressAt(t, m, text, within)
	m.Update(tea.MouseReleaseMsg(at))
}

// doubleClick presses it twice there, as fast as a double click.
func doubleClick(t *testing.T, m *model, text, within string) {
	t.Helper()
	m.Update(pressAt(t, m, text, within))
}

// pressAt presses the button too late for a double click with the press before.
func pressAt(t *testing.T, m *model, text, within string) tea.MouseClickMsg {
	t.Helper()
	for y, line := range strings.Split(screen(m), "\n") {
		if i := strings.Index(line, text); i >= 0 && strings.Contains(line, within) {
			at := tea.MouseClickMsg{X: len([]rune(line[:i])), Y: y, Button: tea.MouseLeft}
			pass(m, time.Second)
			m.Update(at)
			return at
		}
	}
	t.Fatalf("no %q on:\n%s", text, screen(m))
	return tea.MouseClickMsg{}
}

func TestAreasAreFixedAndHostsNeedsNoHost(t *testing.T) {
	m := newTestModel(t)
	var ids []kit.AreaID
	for _, a := range m.areas {
		ids = append(ids, a.ID)
	}
	if !slices.Equal(ids, []kit.AreaID{areaOverview, areaProjects, areaTests, areaCode, areaHosts, areaSettings}) {
		t.Fatalf("areas %v", ids)
	}
	for _, k := range []string{"1", "2", "3", "4", "H"} {
		press(m, k)
		if m.area != areaProjects {
			t.Fatalf("%q opened the area %q", k, m.area)
		}
	}
	for range 3 {
		m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	}
	if m.area != areaHosts || !strings.Contains(screen(m), "this device") {
		t.Fatalf("area %q:\n%s", m.area, screen(m))
	}
}

func TestEveryPageOfTheKeyTableExists(t *testing.T) {
	m := newTestModel(t)
	known := append(pages(m.areas), messagesScreen)
	for id, on := range actionPages {
		for _, page := range on {
			if !slices.Contains(known, page) {
				t.Errorf("action %q names the page %q, which does not exist", id, page)
			}
		}
	}
}

func TestKeysActOnTheirPagesOnly(t *testing.T) {
	m := newTestModel(t)
	letter := func(k string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: rune(k[0]), Text: k} }
	for _, c := range []struct {
		area   kit.AreaID
		key    string
		action kit.ActionID
		acts   bool
	}{
		{areaProjects, "E", actException, false}, {areaCode, "E", actException, false},
		{areaProjects, "n", actAdd, true}, {areaCode, "n", actAdd, false},
		{areaHosts, "s", actServiceStart, true}, {areaTests, "s", actStart, true}, {areaCode, "s", actSort, true},
		{areaHosts, "S", actServiceStop, true}, {areaTests, "S", actServiceStop, false},
	} {
		m.area, m.tab = c.area, m.areaOf(c.area).firstTab()
		got, ok := m.pageKeys().Match(letter(c.key), kit.InputNavigation)
		if ok != c.acts || ok && got != c.action {
			t.Errorf("%q on %s: action %q, matched %v, want matched %v", c.key, c.area, got, ok, c.acts)
		}
	}
	// The keys of the kit keep their meaning on every page.
	for _, a := range m.areas {
		m.area = a.ID
		if got, _ := m.pageKeys().Match(letter("m"), kit.InputNavigation); got != actMenu {
			t.Errorf("m on %s is %q", a.ID, got)
		}
	}
}

func TestMenuListsAllPagesAndChoosesOne(t *testing.T) {
	m := newTestModel(t)
	withTabbedArea(m)
	press(m, "m")
	if menuOf(m) == nil {
		t.Fatalf("the menu did not open:\n%s", screen(m))
	}
	for _, want := range []string{"Overview", "Projects", "Tests", "Code", "Hosts", "Settings"} {
		if !strings.Contains(screen(m), want) {
			t.Fatalf("no %q in the menu:\n%s", want, screen(m))
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if menuOf(m) != nil || m.area != areaProjects {
		t.Fatalf("esc: menu %v, area %q", menuOf(m) != nil, m.area)
	}
	press(m, "m")
	for range 8 { // Tests with its two tabs, Code with its three, Hosts
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if menuOf(m) != nil || m.area != areaHosts {
		t.Fatalf("enter: menu %v, area %q", menuOf(m) != nil, m.area)
	}
}

func TestMenuChoosesByClickAndReachesATab(t *testing.T) {
	m := newTestModel(t)
	withTabbedArea(m)
	m.prefs.MouseEnabled = true
	m.refresh()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 40}) // room for every row of the menu
	press(m, "m")
	click(t, m, "Hosts", "║")
	if menuOf(m) != nil || m.area != areaHosts {
		t.Fatalf("click: menu %v, area %q", menuOf(m) != nil, m.area)
	}
	press(m, "m")
	click(t, m, "checking", "║")
	if menuOf(m) != nil || m.page() != "tabbed/second" {
		t.Fatalf("menu %v, page %q:\n%s", menuOf(m) != nil, m.page(), screen(m))
	}
}

func TestSubPagesHaveFocusLinesKeysAndClicks(t *testing.T) {
	m := newTestModel(t)
	withTabbedArea(m)
	m.prefs.MouseEnabled = true
	openArea(m, "tabbed")
	if m.tab != "first" || m.zone != kit.ZoneTabs || !strings.Contains(screen(m), "tab first") {
		t.Fatalf("tab %q, zone %q:\n%s", m.tab, m.zone, screen(m))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if m.zone != kit.ZoneSubtabs || m.tab != "second" || !strings.Contains(screen(m), "tab second") {
		t.Fatalf("tab %q, zone %q:\n%s", m.tab, m.zone, screen(m))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.zone != kit.ZoneRows {
		t.Fatalf("zone %q", m.zone)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if m.zone != kit.ZoneSubtabs {
		t.Fatalf("zone %q after shift+tab", m.zone)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	if m.zone != kit.ZoneTabs {
		t.Fatalf("zone %q after up", m.zone)
	}
	// A click on a tab opens it and puts the focus on its line.
	click(t, m, "Local", "")
	if m.tab != "first" || m.zone != kit.ZoneSubtabs {
		t.Fatalf("tab %q, zone %q after the click", m.tab, m.zone)
	}
	// Stepping to another area leaves the tabs.
	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if m.area == "tabbed" || m.zone != kit.ZoneTabs {
		t.Fatalf("area %q, zone %q", m.area, m.zone)
	}
}

func TestAreasWithoutTabsKeepTheKeysOfTheLists(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	first, _ := m.projects.list.Selected()
	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	if again, _ := m.projects.list.Selected(); again == first {
		t.Fatal("the arrow keys no longer move the list")
	}
}

func TestHeaderShowsOnlyWhatMatters(t *testing.T) {
	m := newTestModel(t)
	head := func() string { return strings.Split(screen(m), "\n")[0] }
	if h := head(); strings.Contains(h, "theme") || strings.Contains(h, "language") || strings.Contains(h, "running") {
		t.Fatalf("header %q", h)
	}
	m.hosts.local.running, m.hosts.local.waiting = 1, 2
	m.refresh()
	if h := head(); !strings.Contains(h, "1 running") || !strings.Contains(h, "2 waiting") {
		t.Fatalf("header %q", h)
	}
	m.host = "build1"
	m.refresh()
	if h := head(); !strings.Contains(h, "host: build1") {
		t.Fatalf("header %q", h)
	}
	m.hosts.status["build1"] = hostStatus{checked: true, running: 3}
	m.refresh()
	if h := head(); !strings.Contains(h, "3 running") || !strings.Contains(h, "source not readable") {
		t.Fatalf("header %q", h)
	}
}

func TestTheBarOffersBackInsideAView(t *testing.T) {
	m := newTestModel(t)
	if slices.Contains(barButtons(m), "back") {
		t.Fatalf("back on the first view:\n%s", screen(m))
	}
	openArea(m, areaTests)
	m.tests.log = &logView{}
	m.refresh()
	if !slices.Contains(barButtons(m), "back") {
		t.Fatalf("no back in a log:\n%s", screen(m))
	}
	click(t, m, " back", "help")
	if m.tests.log != nil {
		t.Fatalf("the click did not lead back:\n%s", screen(m))
	}
}

func TestGoldenFrame(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.hosts.local.running, m.hosts.local.waiting = 1, 1
		m.refresh()
		checkGolden(t, "header-running."+lang.code+".golden", m)
		press(m, "m")
		checkGolden(t, "menu."+lang.code+".golden", m)
		if !strings.Contains(ansi.Strip(m.view), "Hosts") {
			t.Fatal("the menu does not list Hosts")
		}
	}
}

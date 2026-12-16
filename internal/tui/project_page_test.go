package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// shopModel is the area Projects with the invented projects, the second of them marked.
func shopModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t)
	invent(t, m)
	return m
}

func TestAProjectOpensByEnterAndByClickAndGoesBackToItsRow(t *testing.T) {
	for _, way := range []string{"enter", "click"} {
		for _, back := range []string{"esc", "click on back", "click on Projects", "menu"} {
			m := shopModel(t)
			if way == "enter" {
				pressKey(m, tea.KeyDown)
				enter(m)
			} else {
				click(t, m, "old", "/home/example/old")
				click(t, m, "old", "/home/example/old")
			}
			if m.page() != onProject || m.projects.open != "old" || !contains(screen(m), "Path:     /home/example/old") {
				t.Fatalf("%s: page %q, open %q:\n%s", way, m.page(), m.projects.open, screen(m))
			}
			switch back {
			case "esc":
				pressKey(m, tea.KeyEscape)
			case "click on back":
				click(t, m, "[esc] back", "qargus")
			case "click on Projects":
				click(t, m, "Projects", "Hosts")
			case "menu":
				press(m, "m")
				enter(m)
			}
			id, _ := m.projects.list.Selected()
			if m.page() != onProjects || m.projects.open != "" || id != "old" || m.zone != kit.ZoneTabs {
				t.Fatalf("%s, %s: page %q, open %q, marked %q", way, back, m.page(), m.projects.open, id)
			}
		}
	}
}

func TestEscLeadsToTheListFromEveryPageAndLine(t *testing.T) {
	for _, tab := range []kit.TabID{tabProject, tabRecipes, tabOptions} {
		for _, zone := range []kit.FocusZone{kit.ZoneTabs, kit.ZoneSubtabs, kit.ZoneRows} {
			m := shopModel(t)
			openTab(m, "shop", tab, zone)
			pressKey(m, tea.KeyEscape)
			if id, _ := m.projects.list.Selected(); m.page() != onProjects || id != "shop" {
				t.Errorf("%s %s: page %q, marked %q", tab, zone, m.page(), id)
			}
		}
	}
}

func TestThePagesOfAProjectHaveKeysAndClicks(t *testing.T) {
	m := shopModel(t)
	openTab(m, "shop", tabProject, kit.ZoneSubtabs)
	if err := kit.CheckFrame(m.frameSpec()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{onRecipes, onOptions, onProject} {
		pressKey(m, tea.KeyRight)
		if m.page() != want {
			t.Fatalf("page %q, want %q", m.page(), want)
		}
	}
	click(t, m, "Recipes", "Settings")
	if m.page() != onRecipes || m.zone != kit.ZoneSubtabs {
		t.Fatalf("page %q, zone %q", m.page(), m.zone)
	}
	// Down goes into the list, up from its first row back to the line.
	pressKey(m, tea.KeyDown)
	pressKey(m, tea.KeyDown)
	if rec, _ := m.markedRecipe(); m.zone != kit.ZoneRows || rec.Name != "check" {
		t.Fatalf("zone %q, recipe %q", m.zone, rec.Name)
	}
	pressKey(m, tea.KeyUp)
	pressKey(m, tea.KeyUp)
	if m.zone != kit.ZoneSubtabs {
		t.Fatalf("zone %q", m.zone)
	}
	// What was said about one page does not follow to the next.
	m.message = &kit.Message{Kind: kit.MessageError, Text: "no such recipe"}
	pressKey(m, tea.KeyLeft)
	if m.message != nil || m.page() != onProject {
		t.Fatalf("message %v, page %q", m.message, m.page())
	}
	// The line of areas leaves the project.
	pressKey(m, tea.KeyUp)
	pressKey(m, tea.KeyRight)
	if m.area != areaTests || m.projects.open != "" {
		t.Fatalf("area %q, open %q", m.area, m.projects.open)
	}
}

func TestTheArrowsInThePageOfAProjectStepItsPages(t *testing.T) {
	m := shopModel(t)
	openTab(m, "shop", tabProject, kit.ZoneRows)
	pressKey(m, tea.KeyRight)
	if m.page() != onRecipes || m.projects.open != "shop" || m.zone != kit.ZoneSubtabs {
		t.Fatalf("page %q, open %q, zone %q", m.page(), m.projects.open, m.zone)
	}
	m.zone = kit.ZoneRows
	pressKey(m, tea.KeyLeft)
	if m.page() != onProject || m.projects.open != "shop" {
		t.Fatalf("page %q, open %q", m.page(), m.projects.open)
	}
	// An area without pages steps to the next one.
	m.setArea(areaTests)
	pressKey(m, tea.KeyRight)
	if m.area != areaCode {
		t.Fatalf("area %q", m.area)
	}
	pressKey(m, tea.KeyLeft)
	if m.area != areaTests {
		t.Fatalf("area %q", m.area)
	}
}

func TestTheArrowsInAFormChangeItsField(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabGeneral, kit.ZoneRows)
	focusField(t, m, fieldMouse)
	before := string(m.form.form.Values()[fieldMouse].Choice)
	pressKey(m, tea.KeyRight)
	changed := string(m.form.form.Values()[fieldMouse].Choice)
	pressKey(m, tea.KeyLeft)
	if changed == before || string(m.form.form.Values()[fieldMouse].Choice) != before || m.page() != "settings/general" || m.zone != kit.ZoneRows {
		t.Fatalf("value %q, then %q, page %q, zone %q", before, changed, m.page(), m.zone)
	}
}

func TestMenuAndStartPageKnowNoPageOfAProject(t *testing.T) {
	m := shopModel(t)
	openTab(m, "shop", tabRecipes, kit.ZoneSubtabs)
	press(m, "m")
	if contains(screen(m), "║ Recipes") || m.menu == nil {
		t.Fatalf("the menu lists a page of the project:\n%s", screen(m))
	}
	pressKey(m, tea.KeyEscape)
	spec, err := m.generalSpec()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range spec.Fields {
		if f.ID == fieldStart && len(f.Choices) != len(m.areas) {
			t.Fatalf("start pages %v", f.Choices)
		}
	}
	// Without an open project its pages do not exist.
	m.setArea(areaTests)
	m.setPage(areaProjects, tabRecipes)
	if m.page() != onProjects {
		t.Fatalf("page %q", m.page())
	}
}

func TestTheLastRunOpensInTests(t *testing.T) {
	old := time.Now().Add(-200 * time.Hour)
	for name, open := range map[string]func(*testing.T, *model){
		"overview enter": func(t *testing.T, m *model) { openTab(m, "shop", tabProject, kit.ZoneRows); enter(m) },
		"overview click": func(t *testing.T, m *model) {
			openTab(m, "shop", tabProject, kit.ZoneSubtabs)
			click(t, m, "Last run", "")
		},
		"recipes enter": func(t *testing.T, m *model) {
			openTab(m, "shop", tabRecipes, kit.ZoneRows)
			pressKey(m, tea.KeyEnd)
			enter(m)
		},
		"recipes click": func(t *testing.T, m *model) {
			openTab(m, "shop", tabRecipes, kit.ZoneSubtabs)
			click(t, m, "all ", "make")
			if m.page() != onRecipes || m.zone != kit.ZoneRows {
				t.Fatalf("the first click opened %q", m.page())
			}
			click(t, m, "all ", "make")
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := shopModel(t)
			insertEnded(t, m, "old1", "shop", "all", runs.Failed, old)
			for i := range historyRuns {
				insertEnded(t, m, "n"+string(rune('a'+i/26))+string(rune('a'+i%26)), "blog", "x", runs.Passed, old.Add(time.Hour))
			}
			open(t, m)
			if r, ok := m.markedRun(); m.area != areaTests || !ok || r.ID != "old1" || m.projects.open != "" {
				t.Fatalf("area %q marks %q:\n%s", m.area, r.ID, screen(m))
			}
		})
	}
}

func TestTheLastRunsFollowTheClock(t *testing.T) {
	m := shopModel(t)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	pressKey(m, tea.KeyEnd)
	if !contains(screen(m), "no run yet") {
		t.Fatalf("a run nobody started:\n%s", screen(m))
	}
	insertEnded(t, m, "r1", "shop", "all", runs.Passed, time.Now().Add(-time.Hour))
	m.Update(testsTickMsg{})
	if rec, _ := m.markedRecipe(); rec.Name != "all" || !contains(screen(m), "passed · 1 h ago") {
		t.Fatalf("marked %q:\n%s", rec.Name, screen(m))
	}
}

func TestCodeAndTheOverviewFollowTheOpenedProject(t *testing.T) {
	m := newStartModel(t)
	shop, blog := addDir(t, m, "shop", tooLong), addDir(t, m, "blog", nil)
	m.setArea(areaProjects)
	openTab(m, shop.ID, tabOptions, kit.ZoneTabs)
	openArea(m, areaCode)
	if m.code.project != "shop" {
		t.Fatalf("the code of %q", m.code.project)
	}
	m.setArea(areaProjects)
	openTab(m, shop.ID, tabProject, kit.ZoneRows)
	m.openCheck(blog.ID)
	if m.code.project != "blog" || m.projects.open != "" || m.page() != onCheck {
		t.Fatalf("the check of %q, open %q", m.code.project, m.projects.open)
	}
}

func TestAProjectRemovedElsewhereClosesItsPage(t *testing.T) {
	m := shopModel(t)
	openTab(m, "old", tabRecipes, kit.ZoneRows)
	if _, err := m.store.SQL().Exec(`DELETE FROM projects WHERE id = 'old'`); err != nil {
		t.Fatal(err)
	}
	m.reloadProjects()
	m.refresh()
	if m.page() != onProjects || m.projects.open != "" {
		t.Fatalf("page %q, open %q", m.page(), m.projects.open)
	}
}

func TestDataOfAProjectIsEscapedOnItsPages(t *testing.T) {
	m := shopModel(t)
	const evil = "evil\x1b[2Jname"
	o := &m.projects.overview[2]
	o.Name, o.Path, o.Git.Branch, o.Watch.Error = evil, "/x/"+evil, evil, evil
	m.projects.recipes["shop"] = core.Recipes{
		Notes:   []core.Note{{Source: "just", Reason: core.NoteMissing}},
		Recipes: []core.Recipe{{Source: "make", Name: evil, Description: evil, Params: evil}},
	}
	insertEnded(t, m, "r1", "shop", evil, runs.Failed, time.Now())
	for _, tab := range []kit.TabID{tabProject, tabRecipes} {
		openTab(m, "shop", tab, kit.ZoneRows)
		if strings.Contains(m.view, "\x1b[2J") || !contains(screen(m), `evil\x1b[2Jname`) {
			t.Errorf("%s:\n%s", tab, screen(m))
		}
	}
	if !contains(screen(m), "just is not installed") {
		t.Errorf("no note on just:\n%s", screen(m))
	}
}

// smallModel is the invented project shop in the smallest terminal.
func smallModel(t *testing.T, tab kit.TabID) *model {
	t.Helper()
	m := shopModel(t)
	m.projects.overview[2].Watch.Error = strings.Repeat("the remote does not answer ", 10) + "THE END"
	m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	openTab(m, "shop", tab, kit.ZoneRows)
	inventLast(m)
	return m
}

func TestASmallTerminalReachesTheWholeOverview(t *testing.T) {
	m := smallModel(t, tabProject)
	seen := screen(m)
	for range 30 {
		pressKey(m, tea.KeyDown)
		seen += screen(m)
	}
	for _, want := range []string{"Name:     shop", "/home/example/shop", "main 1a2b3c4", "just, make", "Last run: check", "THE END"} {
		if !contains(seen, want) {
			t.Errorf("the overview never shows %q", want)
		}
	}
	for range 30 {
		pressKey(m, tea.KeyUp)
	}
	if m.zone == kit.ZoneRows {
		t.Error("up does not lead out of the overview")
	}
}

func TestASmallTerminalReachesEveryRecipe(t *testing.T) {
	m := smallModel(t, tabRecipes)
	for _, want := range [][2]string{{"build", "target=all +files"}, {"check", "Last run: check cart · passed"},
		{"check", "Still open:  check · failed · 25 min ago"}, {"all", "Build everything"}} {
		if !contains(screen(m), "> "+want[0]) || !contains(screen(m), want[1]) {
			t.Errorf("no row %q with %q:\n%s", want[0], want[1], screen(m))
		}
		if want[0] != "check" || strings.HasPrefix(want[1], "Still") {
			pressKey(m, tea.KeyDown)
		}
	}
}

func TestASmallTerminalReachesEveryField(t *testing.T) {
	m := smallModel(t, tabOptions)
	f := m.currentForm()
	for range len(f.Values()) {
		// The mark of the focus, the frame around the value and the last words of the hint.
		id, s := f.Focused(), screen(m)
		_, below, framed := strings.Cut(s, "╚═")
		if !framed || !contains(s, "\n> ") || !contains(s, "╔═") || !contains(below, ".") {
			t.Errorf("the field %q is not in view:\n%s", id, s)
		}
		pressKey(m, tea.KeyTab)
	}
	if _, onButton := f.FocusedButton(); !onButton || !contains(screen(m), "> F2 save <") {
		t.Errorf("the buttons are not in view but %q:\n%s", f.Focused(), screen(m))
	}
}

func TestASmallTerminalSavesByClickAndShowsARefusalWhole(t *testing.T) {
	m := smallModel(t, tabOptions)
	retype(t, m, core.SettingJUnit, "a.xml")
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	click(t, m, "save", "[")
	if p, _ := storedShop(t, m); p.JUnit != "a.xml" {
		t.Errorf("a click on save stored %q:\n%s", p.JUnit, screen(m))
	}
	retype(t, m, "func-complexity", "many")
	save(m)
	flat := strings.Join(strings.Fields(screen(m)), " ")
	if !contains(flat, `func-complexity "many" is not a whole number from 0 to 16777216, or off`) || !contains(flat, "║ many") {
		t.Errorf("the refusal is not whole:\n%s", screen(m))
	}
	pressKey(m, tea.KeyUp)
	if f := m.currentForm(); m.message != nil || f.Focused() != "func-lines" {
		t.Errorf("message %v, field %q", m.message, f.Focused())
	}
}

func TestGoldenProjectPage(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := shopModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		m.projects.overview[2].Watch.Error = "remote \x1b[31munreachable"
		openTab(m, "shop", tabProject, kit.ZoneRows)
		inventLast(m)
		checkGolden(t, "project."+lang.code+".golden", m)
		openTab(m, "shop", tabRecipes, kit.ZoneRows)
		inventLast(m)
		checkGolden(t, "project-recipes."+lang.code+".golden", m)
		openTab(m, "shop", tabOptions, kit.ZoneRows)
		checkGolden(t, "project-settings."+lang.code+".golden", m)
		retype(t, m, core.SettingWatchBranches, "main")
		save(m)
		checkGolden(t, "project-refused."+lang.code+".golden", m)
		focusField(t, m, "lines-code")
		checkGolden(t, "project-limits."+lang.code+".golden", m)
	}
}

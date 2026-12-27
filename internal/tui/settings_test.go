package tui

import (
	"context"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func openSettings(m *model, tab kit.TabID, zone kit.FocusZone) {
	openArea(m, areaSettings)
	m.setPage(areaSettings, tab)
	m.zone = zone
	m.refresh()
}

// upd gives a key to the model and returns the command it asks for.
func upd(m *model, msg tea.Msg) tea.Cmd { _, cmd := m.Update(msg); return cmd }

func pressKey(m *model, code rune) { m.Update(tea.KeyPressMsg{Code: code}) }

// ctrlS is the key that saves.
var ctrlS = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}

func save(m *model) { m.Update(ctrlS) }

func focusField(t *testing.T, m *model, id kit.FieldID) *kit.Form {
	t.Helper()
	f := m.currentForm()
	for _, key := range []rune{tea.KeyDown, tea.KeyUp} {
		for range 40 {
			if f.Focused() == id {
				return f
			}
			pressKey(m, key)
		}
	}
	t.Fatalf("no way to the field %q", id)
	return nil
}

// choose picks a value of a choice field in its list, from the first one on.
func choose(t *testing.T, m *model, id kit.FieldID, value kit.ChoiceID) {
	t.Helper()
	focusField(t, m, id)
	const most = 64
	for i := range most {
		pressKey(m, tea.KeyEnter)
		if i == 0 {
			for range most {
				pressKey(m, tea.KeyUp)
			}
		} else {
			pressKey(m, tea.KeyDown)
		}
		pressKey(m, tea.KeyEnter)
		// a change of the language opens the form again
		if m.currentForm().Values()[id].Choice == value {
			return
		}
	}
	t.Fatalf("the field %q has no value %q", id, value)
}

// retype replaces the text of a text field by typing.
func retype(t *testing.T, m *model, id kit.FieldID, text string) {
	t.Helper()
	f := focusField(t, m, id)
	for range []rune(f.Values()[id].Text) {
		pressKey(m, tea.KeyBackspace)
	}
	if left := f.Values()[id].Text; left != "" {
		t.Fatalf("the field %q still holds %q", id, left)
	}
	typeText(m, text)
}

func reopen(t *testing.T, dir string) *model {
	t.Helper()
	m, err := newModel(dir, kit.ProfileNone, kit.CharsetUnicode)
	if err != nil {
		t.Fatal(err)
	}
	standStill(m)
	t.Cleanup(func() { _ = m.close() })
	m.Update(tea.WindowSizeMsg{Width: testWidth, Height: testHeight})
	return m
}

func sameSettings(a, b uiprefs.Prefs) bool { return reflect.DeepEqual(a, b) }

// changeGeneral changes every field of the page General but the start page and the switches of the pointer.
func changeGeneral(t *testing.T, m *model) {
	t.Helper()
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldLanguage, uiprefs.LanguageGerman)
	choose(t, m, fieldTheme, "nord")
	pressKey(m, tea.KeyEscape) // the list of themes stays open
	choose(t, m, fieldMouse, choiceOff)
	choose(t, m, fieldIcons, uiprefs.IconsNone)
}

func TestGeneralAppliesWithoutSaving(t *testing.T) {
	m := newTestModel(t)
	changeGeneral(t, m)
	if !strings.Contains(screen(m), "Einstellungen") || m.currentForm().Focused() != fieldIcons {
		t.Fatalf("not applied at once, or the focus is lost:\n%s", screen(m))
	}
	if m.formDirty() || m.View().MouseMode != tea.MouseModeNone {
		t.Fatalf("dirty %v, mouse mode %v", m.formDirty(), m.View().MouseMode)
	}
	spec := m.frameSpec()
	if spec.Icon != "" || slices.ContainsFunc(spec.Areas, func(a kit.Area) bool { return a.Icon != "" }) {
		t.Fatalf("icon %q", spec.Icon)
	}
}

func TestGeneralSettingsSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	m := reopen(t, dir)
	changeGeneral(t, m)
	if again := reopen(t, dir); !sameSettings(again.prefs, m.prefs) || again.prefs.Theme != "nord" || again.prefs.MouseEnabled {
		t.Fatalf("after a restart %+v, want %+v", again.prefs, m.prefs)
	}
}

func TestTheSwitchesOfThePointerApplyAndStay(t *testing.T) {
	dir := t.TempDir()
	m := reopen(t, dir)
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldTooltips, choiceOff)
	choose(t, m, fieldRightClick, choiceOff)
	if !m.tooltip.Off || !m.clicks.NoRightClick {
		t.Fatalf("tooltips off %v, right click off %v", m.tooltip.Off, m.clicks.NoRightClick)
	}
	// Another setting keeps both.
	choose(t, m, fieldIcons, uiprefs.IconsNone)
	again := reopen(t, dir)
	if !again.tooltip.Off || !again.clicks.NoRightClick || again.prefs.Icons != uiprefs.IconsNone {
		t.Fatalf("after a restart: tooltips off %v, right click off %v, %+v", again.tooltip.Off, again.clicks.NoRightClick, again.prefs)
	}
}

func TestASettingThatCannotBeWrittenKeepsTheValueBefore(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabGeneral, kit.ZoneRows)
	// A directory in the place of the file cannot be written on any system.
	path := uiprefs.Path(m.dir)
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	choose(t, m, fieldIcons, uiprefs.IconsNone)
	choose(t, m, fieldTooltips, choiceOff)
	if m.prefs.Icons != uiprefs.IconsUnicode || m.tooltip.Off || m.frameSpec().Icon == "" {
		t.Fatalf("icons %q, tooltips off %v", m.prefs.Icons, m.tooltip.Off)
	}
	// The reason holds the path, so its lines break elsewhere on each system.
	if m.currentForm().Values()[fieldTooltips].Choice != choiceOff || !strings.Contains(screen(m), "still in force: on") ||
		!strings.Contains(screen(m), "[!] ") {
		t.Fatalf("no reason at the field:\n%s", screen(m))
	}
}

func TestEveryIconSetPassesTheFrameCheck(t *testing.T) {
	for _, icons := range []string{uiprefs.IconsUnicode, uiprefs.IconsNerdFont, uiprefs.IconsNone} {
		m := newTestModel(t)
		m.prefs.Icons = icons
		if err := kit.CheckFrame(m.frameSpec()); err != nil {
			t.Errorf("%s: %v", icons, err)
		}
	}
}

func TestLanguageSystemFollowsTheDevice(t *testing.T) {
	// Windows names its language itself and ignores the variable, so the device says what to expect.
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	area, help := "Settings", "Help"
	if i18n.Detect() == i18n.German {
		area, help = "Einstellungen", "Hilfe"
	}
	m := newTestModel(t)
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldLanguage, uiprefs.LanguageSystem)
	if !strings.Contains(screen(m), area) {
		t.Fatalf("the screen does not follow the system language, no %q:\n%s", area, screen(m))
	}
	pressKey(m, tea.KeyF9)
	if !strings.Contains(screen(m), help) {
		t.Fatalf("the help does not follow the system language, no %q:\n%s", help, screen(m))
	}
}

func TestStartPageAppliesFromTheNextStart(t *testing.T) {
	dir := t.TempDir()
	m := reopen(t, dir)
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldStart, kit.ChoiceID(areaHosts))
	if m.area != areaSettings || !strings.Contains(screen(m), "applies from the next") {
		t.Fatalf("area %q:\n%s", m.area, screen(m))
	}
	if again := reopen(t, dir); again.area != areaHosts {
		t.Fatalf("the next start opens %q", again.area)
	}
}

// writtenByV02 writes the settings file the way v0.2.0 does: its schema has no start page choice and no format
// mark, and its keys of theme and language save the start page along.
func writtenByV02(t *testing.T, dir, theme, language string) {
	t.Helper()
	themes, err := kit.NewThemeSet(nil)
	if err != nil {
		t.Fatal(err)
	}
	old := uiprefs.Schema{Themes: themes.Names(), Areas: []string{"projects", "tests", "code", "hosts"}, DefaultArea: "projects"}
	p := uiprefs.Default(old)
	p.Theme, p.Language = theme, language
	if err := uiprefs.Save(uiprefs.Path(dir), p, old); err != nil {
		t.Fatal(err)
	}
}

func TestStartPageOfV02IsNotAChoice(t *testing.T) {
	dir := t.TempDir()
	writtenByV02(t, dir, "nord", uiprefs.LanguageGerman)
	m := reopen(t, dir)
	if m.toast.Text != "" || m.area != areaOverview || m.prefs.Theme != "nord" || m.prefs.Language != uiprefs.LanguageGerman {
		t.Fatalf("toast %v, area %q, prefs %+v", m.toast, m.area, m.prefs)
	}
	// An older file may hold another start page; it is no choice either.
	raw, _ := os.ReadFile(uiprefs.Path(dir))
	if err := os.WriteFile(uiprefs.Path(dir), []byte(strings.Replace(string(raw), "start: projects", "start: hosts", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if again := reopen(t, dir); again.toast.Text != "" || again.area != areaOverview {
		t.Fatalf("toast %v, area %q", again.toast, again.area)
	}
}

func TestStartPageChosenAfterTheTransitionStays(t *testing.T) {
	dir := t.TempDir()
	writtenByV02(t, dir, "nord", uiprefs.LanguageGerman)
	m := reopen(t, dir)
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldStart, kit.ChoiceID(areaCode))
	save(m)
	// A later change of the theme saves the start page along and must not lose it.
	choose(t, m, fieldTheme, kit.ThemeTerminal)
	save(m)
	again := reopen(t, dir)
	if again.area != areaCode || again.toast.Text != "" || again.prefs.Language != uiprefs.LanguageGerman || again.prefs.Theme != kit.ThemeTerminal {
		t.Fatalf("area %q, toast %v, prefs %+v", again.area, again.toast, again.prefs)
	}
}

func TestFileWrittenAgainByV02CountsAsNotSet(t *testing.T) {
	dir := t.TempDir()
	m := reopen(t, dir)
	openSettings(m, tabGeneral, kit.ZoneRows)
	choose(t, m, fieldStart, kit.ChoiceID(areaHosts))
	save(m)
	// After a step back, v0.2.0 saves the file again and drops the mark; the start page is then not a choice again.
	writtenByV02(t, dir, "nord", uiprefs.LanguageEnglish)
	if again := reopen(t, dir); again.area != areaOverview || again.toast.Text != "" || again.prefs.Theme != "nord" {
		t.Fatalf("area %q, toast %v, prefs %+v", again.area, again.toast, again.prefs)
	}
}

// The file of v0.4.0 is read as it is, also with the number of footer lines, which has no field any more and stays in
// the file when it is saved.
func TestSettingsOfV04LoadUnchanged(t *testing.T) {
	const file = "theme: nord\nstart: hosts\nicons: nerdfont\nlanguage: deutsch\nmouse: false\nrelease_check: false\n"
	for _, footer := range []string{"", "footer: 1\n", "footer: 2\n"} {
		dir := t.TempDir()
		if err := writeFile(uiprefs.Path(dir), file+footer+"format: 2\n"); err != nil {
			t.Fatal(err)
		}
		m := reopen(t, dir)
		p := m.prefs
		if m.toast.Text != "" || m.area != areaHosts || p.Theme != "nord" || p.Icons != uiprefs.IconsNerdFont ||
			p.Language != uiprefs.LanguageGerman || p.MouseEnabled || p.ReleaseCheck {
			t.Fatalf("%q: toast %v, area %q, prefs %+v", footer, m.toast, m.area, p)
		}
		openSettings(m, tabGeneral, kit.ZoneRows)
		choose(t, m, fieldTheme, kit.ThemeTerminal)
		save(m)
		raw, err := os.ReadFile(uiprefs.Path(dir))
		if err != nil {
			t.Fatal(err)
		}
		if one := strings.Contains(string(raw), "footer: 1"); m.prefs.Theme != kit.ThemeTerminal || one != (footer == "footer: 1\n") {
			t.Fatalf("%q was saved as:\n%s", footer, raw)
		}
	}
}

func dirtyBudget(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "runs", "3")
	return m
}

func storedRuns(t *testing.T, m *model) int {
	t.Helper()
	info, err := runs.ReadBudget(context.Background(), m.store)
	if err != nil {
		t.Fatal(err)
	}
	return info.MaxRuns
}

// isQuit reports whether cmd quits; a way that opens the page Data asks for a measurement instead.
func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, quit := cmd().(tea.QuitMsg)
	return quit
}

func TestLeavingWithChangesAsksOnEveryWay(t *testing.T) {
	ways := []struct {
		name string
		zone kit.FocusZone
		do   func(t *testing.T, m *model) tea.Cmd
		page string
	}{
		{"tab line right", kit.ZoneTabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyRight}) }, "settings/budget"},
		{"tab line left", kit.ZoneTabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyLeft}) }, "settings/budget"},
		{"sub-tab line right", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyRight}) }, "settings/budget"},
		{"menu", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd {
			press(m, "m")
			pressKey(m, tea.KeyDown)
			return upd(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		}, "settings/budget"},
		{"click on an area", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { click(t, m, "Tests", "Settings"); return nil }, "settings/budget"},
		{"click on a tab", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { click(t, m, "General", "Test budget"); return nil }, "settings/budget"},
		{"quit", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: 'q', Text: "q"}) }, "settings/budget"},
		{"force quit", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}) }, "settings/budget"},
		{"esc", kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyEscape}) }, "settings/budget"},
		{"esc on a line", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyEscape}) }, "settings/budget"},
		{"discard button", kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { click(t, m, "discard", ""); return nil }, "settings/budget"},
	}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			m := dirtyBudget(t)
			m.zone = w.zone
			m.refresh()
			if cmd := w.do(t, m); cmd != nil || m.projects.dialog == nil || m.leaving == nil || m.page() != w.page || !m.formDirty() {
				t.Fatalf("no question: dialog %v, page %q, dirty %v:\n%s", m.projects.dialog != nil, m.page(), m.formDirty(), screen(m))
			}
			if !strings.Contains(screen(m), "Discard the unsaved changes?") {
				t.Fatalf("the question is not on screen:\n%s", screen(m))
			}
			// Keeping on stays on the page with the changes.
			pressKey(m, tea.KeyEscape)
			if m.projects.dialog != nil || m.page() != w.page || !m.formDirty() {
				t.Fatalf("keep editing: dialog %v, page %q, dirty %v", m.projects.dialog != nil, m.page(), m.formDirty())
			}
			// Giving up goes the way, and the changes are gone.
			m.zone = w.zone
			m.refresh()
			w.do(t, m)
			_, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
			if m.projects.dialog != nil || m.formDirty() || storedRuns(t, m) == 3 {
				t.Fatalf("discard: dialog %v, dirty %v", m.projects.dialog != nil, m.formDirty())
			}
			if quits := isQuit(cmd); strings.Contains(w.name, "quit") != quits {
				t.Fatalf("discard: quit command %v", quits)
			}
		})
	}
}

func TestLeavingWithoutChangesAsksNothing(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabGeneral, kit.ZoneSubtabs)
	pressKey(m, tea.KeyRight)
	if m.projects.dialog != nil || m.page() != "settings/budget" {
		t.Fatalf("dialog %v, page %q", m.projects.dialog != nil, m.page())
	}
}

func TestLeavingSettingsOnAWayThatKeepsTheHostAndTheTests(t *testing.T) {
	m := newTestModel(t)
	fake := withHosts(t, m)
	useBuild1(t, m)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "runs", "3")
	save(m)
	if m.host != "build1" || len(fake.queue) != 2 {
		t.Fatalf("host %q, runs on it %d", m.host, len(fake.queue))
	}
	info, err := runs.ReadBudget(context.Background(), m.store)
	if err != nil || info.MaxRuns != 3 || !slices.Equal(info.Custom, []string{runs.SettingRuns}) {
		t.Fatalf("the budget of this device: %+v, %v", info, err)
	}
}

func TestBudgetFormShowsTheStandardAndSavesWhatChanged(t *testing.T) {
	m := newTestModel(t)
	m.standard = func() runs.Budget { return runs.Budget{MaxRuns: 4, Timeout: 15 * time.Minute} }
	openSettings(m, tabBudget, kit.ZoneRows)
	for _, want := range []string{"default: 4", "default: no limit", "default: 15m"} {
		if !strings.Contains(screen(m), want) {
			t.Fatalf("no %q:\n%s", want, screen(m))
		}
	}
	retype(t, m, "timeout", "20m")
	retype(t, m, "memory", "2048")
	save(m)
	info, err := runs.ReadBudget(context.Background(), m.store)
	if err != nil || info.Timeout != 20*time.Minute || info.MemoryMB != 2048 || !slices.Equal(info.Custom, []string{runs.SettingMemory, runs.SettingTimeout}) {
		t.Fatalf("stored %+v, %v", info, err)
	}
	if m.formDirty() || !strings.Contains(screen(m), "The budget is saved.") {
		t.Fatalf("dirty %v:\n%s", m.formDirty(), screen(m))
	}
	// default puts a setting back.
	retype(t, m, "memory", "default")
	save(m)
	if info, _ = runs.ReadBudget(context.Background(), m.store); !slices.Equal(info.Custom, []string{runs.SettingTimeout}) {
		t.Fatalf("stored %+v", info)
	}
}

func TestBudgetFormKeepsARefusalWithTheMessageOfTheCore(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "runs", "0")
	save(m)
	if !m.formDirty() || !strings.Contains(screen(m), "runs \"0\" is not a whole number from 1") || !strings.Contains(screen(m), "Correct the value") {
		t.Fatalf("the refusal is not in the form:\n%s", screen(m))
	}
	if info, _ := runs.ReadBudget(context.Background(), m.store); len(info.Custom) != 0 {
		t.Fatalf("stored %+v", info)
	}
	retype(t, m, "runs", "2")
	save(m)
	if info, _ := runs.ReadBudget(context.Background(), m.store); info.MaxRuns != 2 || m.formDirty() {
		t.Fatalf("stored %+v, dirty %v", info, m.formDirty())
	}
}

func TestTypingInTheBudgetFormDoesNotRunKeys(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "runs", "q m 1")
	if menuOf(m) != nil || m.projects.dialog != nil || !strings.Contains(m.form.form.Values()["runs"].Text, "q m 1") {
		t.Fatalf("the keys were typed text: menu %v, values %v", menuOf(m) != nil, m.form.form.Values())
	}
}

func TestFormsTakeClicks(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneTabs)
	click(t, m, "Time per test", "")
	if m.zone != kit.ZoneRows || m.form.form.Focused() != "timeout" {
		t.Fatalf("zone %q, field %q", m.zone, m.form.form.Focused())
	}
	retype(t, m, "timeout", "20m")
	click(t, m, "save ", "discard")
	if info, _ := runs.ReadBudget(context.Background(), m.store); info.Timeout != 20*time.Minute {
		t.Fatalf("the click on save did not save: %+v", info)
	}
	retype(t, m, "timeout", "30m")
	click(t, m, "discard", "[")
	if m.projects.dialog == nil {
		t.Fatalf("the click on discard did not ask:\n%s", screen(m))
	}
}

func TestSettingsKeysOfTheFormAreFreeOnOtherPages(t *testing.T) {
	m := newTestModel(t)
	for _, a := range m.areas {
		m.area, m.tab = a.ID, a.firstTab()
		if a.ID == areaSettings {
			m.tab = tabBudget // General has nothing to save
		}
		_, ok := m.pageKeys().Match(ctrlS, kit.InputNavigation)
		if ok != (a.ID == areaSettings) {
			t.Errorf("save on %s: %v", a.ID, ok)
		}
	}
}

// oldKeys once set the theme, the language, the budget, the settings of a project and the limit of a rule, started a
// test and opened the dialog of the service.
var oldKeys = []string{"t", "l", "w", "j", "W", "v", "g", "G", "D"}

func TestTheOldKeysDoNothing(t *testing.T) {
	for _, a := range keyTable() {
		for _, k := range a.DefaultKeys {
			if slices.Contains(oldKeys, k) {
				t.Errorf("the action %q is on %q", a.ID, k)
			}
		}
	}
	for _, st := range pageStates() {
		page := keyProbe{state: st}
		for _, k := range oldKeys {
			if page.acts(t, tea.KeyPressMsg{Code: rune(k[0]), Text: k}) {
				t.Errorf("%s: %q does something", st.name, k)
			}
		}
	}
}

func TestGoldenSettings(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.standard = func() runs.Budget { return runs.Budget{MaxRuns: 4, Timeout: 15 * time.Minute} }
		// the budget in force depends on the machine unless it is set
		if _, err := runs.SetBudget(context.Background(), m.store, map[string]string{runs.SettingRuns: "4"}); err != nil {
			t.Fatal(err)
		}
		openSettings(m, tabGeneral, kit.ZoneRows)
		checkGolden(t, "settings-general."+lang.code+".golden", m)
		openSettings(m, tabBudget, kit.ZoneRows)
		checkGolden(t, "settings-budget."+lang.code+".golden", m)
		retype(t, m, "runs", "0")
		save(m)
		checkGolden(t, "settings-refused."+lang.code+".golden", m)
		pressKey(m, tea.KeyUp)
		pressKey(m, tea.KeyRight)
		checkGolden(t, "settings-leave."+lang.code+".golden", m)
	}
}

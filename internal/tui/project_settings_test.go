package tui

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// optionsModel is the settings of the invented project shop with the focus in the form.
func optionsModel(t *testing.T) *model {
	t.Helper()
	m := shopModel(t)
	openTab(m, "shop", tabOptions, kit.ZoneRows)
	return m
}

func storedShop(t *testing.T, m *model) (core.Project, map[string]code.Setting) {
	t.Helper()
	p, err := m.store.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	l, err := code.ReadLimits(context.Background(), m.store, p)
	if err != nil {
		t.Fatal(err)
	}
	set := map[string]code.Setting{}
	for _, s := range l.Settings {
		set[s.Rule] = s
	}
	return p, set
}

// watchShop sets the automatic runs of shop and notes a ref as seen, as the first query does.
func watchShop(t *testing.T, m *model) {
	t.Helper()
	if _, err := m.store.SQL().Exec(`UPDATE projects SET watch_rules = '[{"branches":"main,release/*","tags":"","recipe":"check"}]', watch_seeded = 1,
		watch_error = 'old error' WHERE id = 'shop';
		INSERT INTO watch_seen (project_id, ref, commit_id) VALUES ('shop', 'refs/heads/main', 'a1')`); err != nil {
		t.Fatal(err)
	}
}

// refsKept reports whether the noted refs of shop are as watchShop left them.
func refsKept(t *testing.T, m *model) bool {
	t.Helper()
	var seeded, seen int
	if err := m.store.SQL().QueryRow(`SELECT watch_seeded, (SELECT COUNT(*) FROM watch_seen WHERE project_id = 'shop'
		AND ref = 'refs/heads/main' AND commit_id = 'a1') FROM projects WHERE id = 'shop'`).Scan(&seeded, &seen); err != nil {
		t.Fatal(err)
	}
	return seeded == 1 && seen == 1
}

func TestEverySettingIsStoredAsTyped(t *testing.T) {
	m := optionsModel(t)
	for id, text := range map[kit.FieldID]string{core.SettingJUnit: "out/*.xml", core.SettingRemote: "upstream",
		core.SettingStatusCommand: "report status", core.SettingWatchBranches: "main, dev", core.SettingWatchTags: "v*",
		core.SettingWatchRecipe: "check", core.SettingWatchInterval: "45",
		core.SettingPorts: "3"} {
		retype(t, m, id, text)
	}
	choose(t, m, core.SettingWatchCancelRunning, choiceOn)
	save(m)
	p, _ := storedShop(t, m)
	p.CreatedAt = time.Time{}
	want := core.Project{ID: "shop", Name: "shop", Path: "/home/example/shop", JUnit: "out/*.xml", Remote: "upstream", StatusCommand: "report status", Ports: 3,
		Watch: core.Watch{Rules: []core.WatchRule{{Branches: []string{"main", "dev"}, Tags: []string{"v*"}, Recipe: "check"}}, Interval: 45, CancelRunning: true}}
	if !reflect.DeepEqual(p, want) {
		t.Fatalf("stored %+v, want %+v\n%s", p, want, screen(m))
	}
	if m.formDirty() || !contains(screen(m), "Saved.") || m.projects.open != "shop" {
		t.Fatalf("dirty %v, open %q:\n%s", m.formDirty(), m.projects.open, screen(m))
	}
}

func TestEveryLimitIsStoredAsTyped(t *testing.T) {
	m := optionsModel(t)
	texts := []string{"off", "7"}
	for i, r := range code.Rules {
		retype(t, m, kit.FieldID(r.Name), texts[i%2])
	}
	save(m)
	_, limits := storedShop(t, m)
	f := m.currentForm()
	for i, r := range code.Rules {
		want := texts[i%2]
		if got := limits[r.Name].Limit.String(); got != want {
			t.Errorf("%s: stored %s, want %s", r.Name, got, want)
		}
		// off is the default of some rules, so their field is empty again.
		if r.Default.String() == want {
			want = ""
		}
		if got := f.Values()[kit.FieldID(r.Name)].Text; got != want {
			t.Errorf("%s: the form shows %q, want %q", r.Name, got, want)
		}
	}
}

func TestEmptyFieldsGoBackToTheDefaults(t *testing.T) {
	m := optionsModel(t)
	ids := []kit.FieldID{core.SettingRemote, core.SettingWatchInterval, "lines-test"}
	for i, text := range []string{"upstream", "45", "7"} {
		retype(t, m, ids[i], text)
	}
	save(m)
	for _, id := range ids {
		retype(t, m, id, "")
	}
	save(m)
	p, limits := storedShop(t, m)
	if p.RemoteName() != core.DefaultRemote || p.Watch.Interval != core.DefaultWatchInterval || limits["lines-test"].Origin != code.OriginDefault {
		t.Fatalf("stored %+v, %+v", p, limits["lines-test"])
	}
}

func TestOnlyAChangedStatusCommandKeepsTheNotedRefs(t *testing.T) {
	m := shopModel(t)
	watchShop(t, m)
	openTab(m, "shop", tabOptions, kit.ZoneRows)
	retype(t, m, core.SettingStatusCommand, "report")
	// Other blanks in a pattern are no change of it.
	focusField(t, m, core.SettingWatchBranches)
	typeText(m, " , ")
	save(m)
	p, _ := storedShop(t, m)
	if p.StatusCommand != "report" || strings.Join(p.Watch.Rules[0].Branches, ",") != "main,release/*" || p.Watch.Error != "old error" {
		t.Fatalf("stored %+v", p)
	}
	if !refsKept(t, m) {
		t.Fatal("saving the status command dropped the noted refs")
	}
	retype(t, m, core.SettingWatchRecipe, "all")
	retype(t, m, core.SettingWatchInterval, "90")
	save(m)
	if p, _ := storedShop(t, m); p.Watch.Rules[0].Recipe != "all" || p.Watch.Interval != 90 || !refsKept(t, m) {
		t.Fatalf("saving recipe and interval: %+v, refs kept %v", p.Watch, refsKept(t, m))
	}
	retype(t, m, core.SettingWatchTags, "v*")
	save(m)
	if refsKept(t, m) {
		t.Fatal("a new pattern keeps the refs noted for the old ones")
	}
}

func TestSavingWritesNothingThatWasNotTouched(t *testing.T) {
	m := shopModel(t)
	p, _ := storedShop(t, m)
	// A value of the project that is the default by chance stays the one of the project.
	if _, err := code.SetLimit(context.Background(), m.store, p, "lines-code", "500"); err != nil {
		t.Fatal(err)
	}
	openTab(m, "shop", tabOptions, kit.ZoneRows)
	if v := m.currentForm().Values(); v["lines-code"].Text != "500" || v["lines-test"].Text != "" {
		t.Fatalf("the form shows %q and %q", v["lines-code"].Text, v["lines-test"].Text)
	}
	// Meanwhile the command line changes another setting.
	if _, err := m.store.SetJUnit(context.Background(), "shop", "cli/*.xml"); err != nil {
		t.Fatal(err)
	}
	retype(t, m, core.SettingStatusCommand, "report")
	save(m)
	p, limits := storedShop(t, m)
	if p.StatusCommand != "report" || p.JUnit != "cli/*.xml" || limits["lines-code"].Origin != code.OriginProject {
		t.Fatalf("stored %+v, %+v", p, limits["lines-code"])
	}
	// The value of the default, typed, means the default.
	retype(t, m, "lines-code", "400")
	save(m)
	retype(t, m, "lines-code", "500")
	save(m)
	if _, limits := storedShop(t, m); limits["lines-code"].Origin != code.OriginDefault {
		t.Fatalf("stored %+v", limits["lines-code"])
	}
}

func TestARefusedSettingStaysAtItsFieldAndNothingIsStored(t *testing.T) {
	for id, c := range map[kit.FieldID]struct{ text, says string }{
		core.SettingJUnit:         {"../x.xml", "leaves the project"},
		core.SettingRemote:        {"-x", "remote"},
		core.SettingStatusCommand: {"-x", "status command"},
		core.SettingWatchBranches: {"a..b", "branch pattern"},
		core.SettingWatchTags:     {"a..b", "tag pattern"},
		core.SettingWatchRecipe:   {"", "Automatic runs need a recipe"},
		core.SettingWatchInterval: {"5", "at least 30"},
		core.SettingPorts:         {"11", "0 to 10"},
		core.SettingCleanupRecipe: {"check", "has no recipe"},
		"lines-code":              {"many", "lines-code"},
		"func-complexity":         {"-1", "func-complexity"},
	} {
		t.Run(string(id), func(t *testing.T) {
			m := shopModel(t)
			watchShop(t, m)
			openTab(m, "shop", tabOptions, kit.ZoneRows)
			before, limitsBefore := storedShop(t, m)
			// Another value of the same save, a good one, is not taken either.
			good := kit.FieldID(core.SettingJUnit)
			if id == good {
				good = core.SettingStatusCommand
			}
			retype(t, m, good, "good")
			retype(t, m, "lines-test", "900")
			retype(t, m, id, c.text)
			focusField(t, m, good)
			save(m)
			after, limits := storedShop(t, m)
			if after.JUnit != before.JUnit || after.StatusCommand != before.StatusCommand || limits["lines-test"] != limitsBefore["lines-test"] || !refsKept(t, m) {
				t.Fatalf("a refused save stored %+v, %+v", after, limits["lines-test"])
			}
			flat := strings.Join(strings.Fields(screen(m)), " ")
			if !m.formDirty() || m.form.form.Focused() != id || !contains(flat, c.says) || contains(flat, "--") {
				t.Fatalf("field %q, want %q with %q:\n%s", m.form.form.Focused(), id, c.says, screen(m))
			}
		})
	}
}

func TestAnIntervalThatIsNoNumberIsRefused(t *testing.T) {
	m := optionsModel(t)
	retype(t, m, core.SettingWatchInterval, "often")
	save(m)
	if p, _ := storedShop(t, m); p.Watch.Interval != core.DefaultWatchInterval || !contains(screen(m), "whole number of seconds") {
		t.Fatalf("stored %d:\n%s", p.Watch.Interval, screen(m))
	}
}

func TestLeavingChangedSettingsOfAProjectAsksOnEveryWay(t *testing.T) {
	ways := map[string]struct {
		zone kit.FocusZone
		do   func(t *testing.T, m *model) tea.Cmd
		// page is where giving up the changes leads.
		page string
	}{
		"esc in the form":       {kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyEscape}) }, onOptions},
		"esc on the sub-tabs":   {kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyEscape}) }, onOptions},
		"back in the header":    {kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { click(t, m, "[esc] back", "qargus"); return nil }, onOptions},
		"discard":               {kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { click(t, m, "discard", "["); return nil }, onOptions},
		"another page":          {kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyLeft}) }, onRecipes},
		"click on another page": {kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { click(t, m, "Recipes", "Settings"); return nil }, onRecipes},
		"click on Projects":     {kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { click(t, m, "Projects", "Hosts"); return nil }, onProjects},
		"menu to the list": {kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd {
			press(m, "m")
			return upd(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		}, onProjects},
		"another area":            {kit.ZoneTabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: tea.KeyRight}) }, onTests},
		"the overview":            {kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { click(t, m, "Overview", "Hosts"); return nil }, onOverview},
		"a jump to the code":      {kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { m.setArea(areaCode); m.refresh(); return nil }, onFiles},
		"quit":                    {kit.ZoneSubtabs, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: 'q', Text: "q"}) }, onOptions},
		"force quit, in the form": {kit.ZoneRows, func(t *testing.T, m *model) tea.Cmd { return upd(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}) }, onOptions},
	}
	for name, w := range ways {
		t.Run(name, func(t *testing.T) {
			m := optionsModel(t)
			retype(t, m, core.SettingJUnit, "out/*.xml")
			m.zone = w.zone
			m.refresh()
			if cmd := w.do(t, m); cmd != nil || m.leaving == nil || m.page() != onOptions || !m.formDirty() {
				t.Fatalf("no question: page %q, dirty %v:\n%s", m.page(), m.formDirty(), screen(m))
			}
			pressKey(m, tea.KeyEscape)
			if m.projects.dialog != nil || m.page() != onOptions || !m.formDirty() || m.projects.open != "shop" {
				t.Fatalf("keep editing: page %q, dirty %v", m.page(), m.formDirty())
			}
			w.do(t, m)
			press(m, "y")
			if m.page() != w.page || m.formDirty() {
				t.Fatalf("discard: page %q, want %q, dirty %v", m.page(), w.page, m.formDirty())
			}
			if p, _ := storedShop(t, m); p.JUnit != "" {
				t.Fatalf("stored %q", p.JUnit)
			}
		})
	}
}

func TestTheFormBelongsToTheOpenedProject(t *testing.T) {
	m := optionsModel(t)
	retype(t, m, core.SettingJUnit, "shop/*.xml")
	save(m)
	pressKey(m, tea.KeyEscape)
	openTab(m, "blog", tabOptions, kit.ZoneRows)
	if v := m.currentForm().Values()[core.SettingJUnit].Text; v != "" {
		t.Fatalf("the form of blog shows %q", v)
	}
	retype(t, m, core.SettingJUnit, "blog/*.xml")
	click(t, m, "save", "[")
	blog, err := m.store.FindProject(context.Background(), "blog")
	if p, _ := storedShop(t, m); err != nil || p.JUnit != "shop/*.xml" || blog.JUnit != "blog/*.xml" {
		t.Fatalf("stored %q and %q", p.JUnit, blog.JUnit)
	}
}

func TestAClickOnTheOpenSettingsKeepsTheChanges(t *testing.T) {
	m := optionsModel(t)
	retype(t, m, core.SettingJUnit, "out/*.xml")
	click(t, m, "Settings", "Recipes")
	if !m.formDirty() || m.projects.dialog != nil || m.page() != onOptions {
		t.Fatalf("dirty %v, page %q", m.formDirty(), m.page())
	}
}

func TestStatusQueuedIsShownAndSaved(t *testing.T) {
	m := optionsModel(t)
	id := kit.FieldID(core.SettingStatusQueued)
	if got := m.currentForm().Values()[id].Choice; got != choiceOff {
		t.Fatalf("shown %q, want off", got)
	}
	if err := m.currentForm().SetValue(id, kit.FormValue{Choice: choiceOn}); err != nil {
		t.Fatal(err)
	}
	save(m)
	if p, _ := storedShop(t, m); !p.StatusQueued {
		t.Fatalf("not stored:\n%s", screen(m))
	}
	if got := m.currentForm().Values()[id].Choice; got != choiceOn {
		t.Fatalf("shown %q after saving, want on", got)
	}
}

func TestPortsThatAreNoNumberAreRefused(t *testing.T) {
	m := optionsModel(t)
	retype(t, m, core.SettingPorts, "some")
	save(m)
	if p, _ := storedShop(t, m); p.Ports != 0 || !contains(screen(m), "whole number from 0 to 10") {
		t.Fatalf("stored %d:\n%s", p.Ports, screen(m))
	}
}

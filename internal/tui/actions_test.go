package tui

import (
	"fmt"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// pageState is a page in one state; build returns a model on that page.
type pageState struct {
	name  string
	build func(t *testing.T) *model
}

// useBuild1 marks the host build1 in the area Hosts and chooses it as the source of the area Tests.
func useBuild1(t *testing.T, m *model) {
	t.Helper()
	openArea(m, areaHosts)
	press(m, "down")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
	if m.host != "build1" {
		t.Fatalf("host %q", m.host)
	}
}

func hostModel(t *testing.T, area kit.AreaID, runsOnHost bool) *model {
	t.Helper()
	m := newTestModel(t)
	fake := withHosts(t, m)
	if !runsOnHost {
		fake.active, fake.queue = nil, nil
	}
	useBuild1(t, m)
	openArea(m, area)
	return m
}

type buildFunc = func(*testing.T) *model

// onArea builds the model on an area, then lets with change its state.
func onArea(id kit.AreaID, with func(*testing.T, *model)) buildFunc {
	return func(t *testing.T) *model {
		m := newTestModel(t)
		openArea(m, id)
		if with != nil {
			with(t, m)
		}
		return m
	}
}

// withProjects builds the model with projects, then lets with change its state.
func withProjects(with func(*testing.T, *model)) buildFunc {
	return func(t *testing.T) *model {
		m := newTestModel(t)
		invent(t, m)
		if with != nil {
			with(t, m)
		}
		return m
	}
}

func projectStates() []pageState {
	return []pageState{
		{"projects empty", onArea(areaProjects, nil)},
		{"projects marked", withProjects(nil)},
		{"projects marked with its running test", withProjects(func(t *testing.T, m *model) {
			inventRun(t, m)
			m.projects.list.Select("shop")
		})},
		{"projects marked with the running test of another", withProjects(func(t *testing.T, m *model) { inventRun(t, m) })},
		{"projects on a host", withProjects(onBuild1)},
	}
}

func onBuild1(t *testing.T, m *model) {
	withHosts(t, m)
	useBuild1(t, m)
	openArea(m, areaProjects)
	shape(m)
}

// openStates are the pages of an open project with the focus on the lines and in the page.
func openStates() []pageState {
	on := func(project string, tab kit.TabID, zone kit.FocusZone, with func(*testing.T, *model)) buildFunc {
		return withProjects(func(t *testing.T, m *model) {
			openTab(m, project, tab, zone)
			if with != nil {
				with(t, m)
			}
			m.refresh()
		})
	}
	ran := func(t *testing.T, m *model) { inventLast(m) }
	ended := func(t *testing.T, m *model) {
		inventRun(t, m)
		m.test.handle, m.test.run.State = nil, runs.Passed
	}
	recipe := func(i kit.ItemID, with func(*testing.T, *model)) func(*testing.T, *model) {
		return func(t *testing.T, m *model) {
			if with != nil {
				with(t, m)
			}
			m.projects.recipeList.Select(i)
		}
	}
	return []pageState{
		{"project on the tabs", on("shop", tabProject, kit.ZoneTabs, ran)},
		{"project on the sub-tabs", on("shop", tabProject, kit.ZoneSubtabs, nil)},
		{"project in the page without a run", on("shop", tabProject, kit.ZoneRows, nil)},
		{"project in the page", on("shop", tabProject, kit.ZoneRows, ran)},
		{"recipes on the sub-tabs", on("shop", tabRecipes, kit.ZoneSubtabs, ran)},
		{"recipes without a recipe", on("blog", tabRecipes, kit.ZoneRows, nil)},
		{"recipes, one that never ran", on("shop", tabRecipes, kit.ZoneRows, ran)},
		{"recipes, one that ran", on("shop", tabRecipes, kit.ZoneRows, recipe("1", ran))},
		{"recipes, one hidden by just", on("shop", tabRecipes, kit.ZoneRows, recipe("3", func(t *testing.T, m *model) {
			r := m.projects.recipes["shop"]
			r.Recipes = append(r.Recipes[:3:3], core.Recipe{Source: "make", Name: "check"})
			m.projects.recipes["shop"] = r
			m.fillRecipes()
		}))},
		{"recipes with the running test", on("shop", tabRecipes, kit.ZoneRows, func(t *testing.T, m *model) { inventRun(t, m) })},
		{"recipes with the running test, on the sub-tabs", on("shop", tabRecipes, kit.ZoneSubtabs, func(t *testing.T, m *model) { inventRun(t, m) })},
		{"recipes with the ended test", on("shop", tabRecipes, kit.ZoneRows, ended)},
		{"recipes while another project tests", on("old", tabRecipes, kit.ZoneRows, func(t *testing.T, m *model) {
			m.projects.recipes["old"] = core.Recipes{Recipes: []core.Recipe{{Source: "make", Name: "all"}}}
			m.fillRecipes()
			inventRun(t, m)
		})},
		{"recipes on a host", withProjects(func(t *testing.T, m *model) {
			onBuild1(t, m)
			openTab(m, "shop", tabRecipes, kit.ZoneRows)
		})},
		{"project settings on the sub-tabs", on("shop", tabOptions, kit.ZoneSubtabs, nil)},
		{"project settings changed", on("shop", tabOptions, kit.ZoneSubtabs, func(t *testing.T, m *model) {
			m.currentForm()
			if err := m.form.form.SetValue(core.SettingJUnit, kit.FormValue{Text: "out/*.xml"}); err != nil {
				t.Fatal(err)
			}
		})},
	}
}

func overviewStates() []pageState {
	return []pageState{
		{"overview empty", func(t *testing.T) *model { return newStartModel(t) }},
		{"overview filled", func(t *testing.T) *model { return fullDash(t) }},
	}
}

func testsStates() []pageState {
	return []pageState{
		{"tests empty", onArea(areaTests, nil)},
		{"tests with runs", onArea(areaTests, func(t *testing.T, m *model) { inventRuns(m) })},
		{"tests with log", onArea(areaTests, func(t *testing.T, m *model) {
			inventRuns(m)
			enter(m)
			if m.tests.log == nil {
				t.Fatal("no log")
			}
		})},
		{"tests on a host", func(t *testing.T) *model { return hostModel(t, areaTests, true) }},
		{"tests on a host without runs", func(t *testing.T) *model { return hostModel(t, areaTests, false) }},
	}
}

func codeStates() []pageState {
	return []pageState{
		{"code without project", onArea(areaCode, nil)},
		{"code files", func(t *testing.T) *model { return codeModel(t, inventedFiles) }},
		{"code history", func(t *testing.T) *model { return historyModel(t, "second") }},
		{"code check", func(t *testing.T) *model {
			m := codeModel(t, inventedFiles)
			press(m, "a")
			return m
		}},
	}
}

func hostsStates() []pageState {
	running := daemon.Status{Installed: true, Running: true, PID: 4242, Linger: true}
	markHost := func(service bool) buildFunc {
		return func(t *testing.T) *model {
			m := newTestModel(t)
			withHosts(t, m)
			if !service {
				m.hosts.service.ops = nil
			}
			openArea(m, areaHosts)
			press(m, "down")
			return m
		}
	}
	return []pageState{
		{"hosts this device", onArea(areaHosts, nil)},
		{"hosts service running", func(t *testing.T) *model { m, _ := serviceModel(t, running); return m }},
		{"hosts service not installed", func(t *testing.T) *model { m, _ := serviceModel(t, daemon.Status{}); return m }},
		{"hosts marked host", markHost(true)},
		{"hosts marked host without service", markHost(false)},
	}
}

// settingsStates are the settings pages with the focus on a line and in the form, with changes and without.
func settingsStates() []pageState {
	on := func(tab kit.TabID, zone kit.FocusZone, change string) buildFunc {
		return func(t *testing.T) *model {
			m := newTestModel(t)
			openArea(m, areaSettings)
			m.setPage(areaSettings, tab)
			m.zone = zone
			if change != "" {
				m.currentForm()
				if err := m.form.form.SetValue(fieldMouse, kit.FormValue{Choice: choiceOff}); err != nil {
					t.Fatal(err)
				}
			}
			m.refresh()
			return m
		}
	}
	return []pageState{
		{"settings general on the tabs", on(tabGeneral, kit.ZoneTabs, "")},
		{"settings general on the sub-tabs", on(tabGeneral, kit.ZoneSubtabs, "")},
		{"settings general in the form", on(tabGeneral, kit.ZoneRows, "")},
		{"settings general changed", on(tabGeneral, kit.ZoneSubtabs, "mouse")},
		{"settings general changed in the form", on(tabGeneral, kit.ZoneRows, "mouse")},
		{"settings budget on the sub-tabs", on(tabBudget, kit.ZoneSubtabs, "")},
	}
}

// pageStates are the pages with their essential states, for the tests of the footer and the action overview.
func pageStates() []pageState {
	var all []pageState
	for _, part := range [][]pageState{overviewStates(), projectStates(), openStates(), testsStates(), codeStates(), hostsStates(), settingsStates(), updateStates()} {
		all = append(all, part...)
	}
	return all
}

// outcome is what a person could see change after a key: the page, what is open, the settings and a message
// that is no refusal, and whether the key started a command.
func outcome(m *model, cmd tea.Cmd) string {
	var msg string
	if m.message != nil && m.message.Kind != kit.MessageWarning {
		msg = m.message.Text
	}
	return fmt.Sprint(cmd != nil, m.area, m.tab, m.host, m.projects.dialog != nil, m.test != nil, m.tests.log != nil,
		m.code.check.on, m.code.hist.on, m.code.sortBy, m.code.hist.base, m.menu != nil, m.help != nil, m.actions != nil, m.cmdline != nil,
		m.prefs.Theme, m.prefs.Language, m.zone, m.projects.open, formState(m), msg)
}

// keyProbe presses keys on a page in one state. Building the state is what costs, so a key gets a new model only
// after one that did something or changed the screen.
type keyProbe struct {
	state          pageState
	m              *model
	before, screen string
	used           bool
}

// acts reports whether key does something in the state.
func (p *keyProbe) acts(t *testing.T, key tea.KeyPressMsg) bool {
	t.Helper()
	if p.m == nil || p.used {
		p.m = p.state.build(t)
		p.before, p.screen = outcome(p.m, nil), p.m.view
	}
	_, cmd := p.m.Update(key)
	acts := outcome(p.m, cmd) != p.before
	p.used = acts || p.m.view != p.screen
	return acts
}

// formState is what a person sees of the open form: the field in focus, whether its list is open and whether the
// form holds changes.
func formState(m *model) string {
	if m.form == nil {
		return ""
	}
	return fmt.Sprint(m.form.form.Focused(), m.form.form.Open(), m.form.form.Changed())
}

// keyOf is the key press of the first default key of an action.
func keyOf(a kit.Action) tea.KeyPressMsg {
	switch k := a.DefaultKeys[0]; k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	default:
		return tea.KeyPressMsg{Code: rune(k[0]), Text: k}
	}
}

// notActions are the keys that move or answer; they are no actions of a page.
var notActions = []kit.ActionID{actLeft, actRight, actUp, actDown, actPageUp, actPageDown, actFirst, actLast, actNext, actPrev,
	actSuggestUp, actSuggestDown, actToggle, actConfirm, actOutline, actSearch, actForceQuit, actActions, actActionsF4, actHelpF9}

func TestOverviewHoldsWhatTheKeysDoNowAndNothingElse(t *testing.T) {
	for _, st := range pageStates() {
		t.Run(st.name, func(t *testing.T) {
			probe := st.build(t)
			screenRows, everywhere := probe.overviewLists()
			var listed []kit.ActionID
			for _, r := range screenRows {
				listed = append(listed, r.Action)
			}
			listed = append(listed, everywhere...)
			page := keyProbe{state: st}
			for _, a := range probe.keys.Actions() {
				if slices.Contains(notActions, a.ID) || !probe.onPage(a) {
					continue
				}
				acts := page.acts(t, keyOf(a))
				if acts != slices.Contains(listed, a.ID) {
					t.Errorf("%q (%s): the key does something %v, the overview lists it %v:\n%s", a.ID, a.DefaultKeys[0], acts,
						!acts, screen(page.m))
				}
			}
		})
	}
}

func TestStartAndCancelAreNotOfferedOnHosts(t *testing.T) {
	// The service dialog answers with start and cancel, so the page Hosts carries them, but they do nothing there.
	m, _ := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 4242, Linger: true})
	for _, a := range m.possible() {
		if a.ID == actStart || a.ID == actCancel {
			t.Errorf("%q is offered on Hosts", a.ID)
		}
	}
	if footer := lastLine(m); contains(footer, "start test") || contains(footer, "cancel test") {
		t.Errorf("footer %q", footer)
	}
}

func TestEnterOnTheProjectPagesIsNamedAfterWhatItDoes(t *testing.T) {
	for _, c := range []struct {
		name string
		tab  kit.TabID
		zone kit.FocusZone
		ran  bool
		row  kit.ItemID
		want string
	}{
		{"overview, areas", tabProject, kit.ZoneTabs, true, "", "open"},
		{"overview, sub-pages", tabProject, kit.ZoneSubtabs, true, "", "open"},
		{"overview, page", tabProject, kit.ZoneRows, true, "", "last run"},
		{"overview, page without a run", tabProject, kit.ZoneRows, false, "", ""},
		{"recipes, sub-pages", tabRecipes, kit.ZoneSubtabs, true, "1", "open"},
		{"recipes, one that ran", tabRecipes, kit.ZoneRows, true, "1", "last run"},
		{"recipes, one that never ran", tabRecipes, kit.ZoneRows, true, "0", ""},
	} {
		m := shopModel(t)
		openTab(m, "shop", c.tab, c.zone)
		if c.ran {
			inventLast(m)
		}
		m.projects.recipeList.Select(c.row)
		m.refresh()
		footer := lastLine(m)
		press(m, "k")
		for _, label := range []string{"open", "last run"} {
			shown := c.want == label
			if contains(footer, "enter "+label) != shown || contains(screen(m), "enter  "+label) != shown {
				t.Errorf("%s: enter is %q %v, want %v; footer %q, overview:\n%s", c.name, label, !shown, shown, footer, screen(m))
			}
		}
	}
}

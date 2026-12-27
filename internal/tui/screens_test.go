package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	"github.com/castrowithcee/qatlas-kit/i18n"
	"github.com/castrowithcee/qatlas-kit/selfupdate"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tuitest"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

// world is invented data that every screen starts from: a database to copy and the folder of the project shop, which
// the interface only reads.
type world struct{ db map[string][]byte }

func newWorld(t *testing.T) world {
	t.Helper()
	// The dialog that adds a project offers the folders of the home.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	shop := filepath.Join(home, "shop")
	if err := os.Mkdir(shop, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"Makefile": "all:\n\ntest:\n"}
	for name, text := range inventedFiles {
		files[name] = text
	}
	testgit.Init(t, shop)
	testgit.Commit(t, shop, "first", files)
	dir := t.TempDir()
	s, err := core.OpenStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p, err := s.AddProject(ctx, shop, "shop")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('old', 'old', '/home/example/old', '2026-01-02T03:04:05Z');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, log_path, args) VALUES
			('1a2b3c4d5e6f', ?1, 'all', 'make', '2026-01-02T03:04:05Z', '2026-01-02T03:05:05Z', 'passed', '/x', '[]'),
			('2b3c4d5e6f7a', ?1, 'test', 'make', '2026-01-02T04:04:05Z', '2026-01-02T04:05:05Z', 'failed', '/x', '[]')`, p.ID); err != nil {
		t.Fatal(err)
	}
	for _, message := range []string{"second", "third"} {
		if _, err := code.Record(ctx, s, p); err != nil {
			t.Fatal(err)
		}
		testgit.Commit(t, shop, message, map[string]string{"tool.py": "# " + message + "\nx = 1\n"})
	}
	// The commits are in the database now. Without a repository and without git in the path a start runs no process,
	// which takes long on Windows.
	t.Setenv("PATH", "")
	if err := os.RemoveAll(filepath.Join(shop, ".git")); err != nil {
		t.Fatal(err)
	}
	if _, err := code.SetLimit(ctx, s, p, "lines-code", "3"); err != nil {
		t.Fatal(err)
	}
	if _, err := code.AddException(ctx, s, p, "gone.go", "lines-code", "off", "removed file"); err != nil {
		t.Fatal(err)
	}
	addWorldAccess(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := readFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	return world{db}
}

// addWorldAccess gives the screens of the Git accesses a row.
func addWorldAccess(t *testing.T, s *core.Store) {
	t.Helper()
	if _, err := s.AddGitAccess(context.Background(), core.GitAccess{Name: "work", Server: "git.example.com", Helper: "manager"}); err != nil {
		t.Fatal(err)
	}
}

// screenTime is what the clock of every screen shows. tuitest compares two starts of one screen, so a clock that goes
// on between them makes a difference; clocks does not hide a time that a window covers in part.
var screenTime = epoch.Add(48 * time.Hour)

func stopAtScreenTime(m *model) {
	standStill(m)
	m.now = func() time.Time { return screenTime }
	m.reloadDash() // the start of the model read the overview by the real clock
}

// clocks are the times of runs that go on, the only part of a screen that moves by itself.
var clocks = regexp.MustCompile(`\d\d:\d\d`)

// onDemand is the interface that draws only where somebody looks: before a key or the mouse, which act on what is drawn,
// and for a view. Drawing is most of the time of these tests, and the messages between show nothing to anyone.
type onDemand struct {
	*model
	stale bool
}

func (d *onDemand) drawn() *model {
	if d.stale {
		d.refresh()
		d.stale = false
	}
	return d.model
}

func (d *onDemand) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyPressMsg, tea.MouseMsg:
		d.drawn()
	}
	cmd := d.update(msg)
	d.stale = true
	return d, cmd
}

func (d *onDemand) View() tea.View { return d.drawn().View() }

// start runs the interface on the data of w on the page that open leads to. Nothing of this device and no real
// service stand behind it. The function it returns ends the interface before the test does.
func (w world) start(t testing.TB, env tuitest.Env, open func(*model)) (*tuitest.Program, *model, func()) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range w.db {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prefs := `{"language":"` + map[i18n.Lang]string{i18n.English: uiprefs.LanguageEnglish, i18n.German: uiprefs.LanguageGerman}[env.Language] + `"}`
	if err := writeFile(uiprefs.Path(dir), prefs); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(dir, env.ColorProfile(), kit.CharsetUnicode)
	if err != nil {
		t.Fatal(err)
	}
	stop := func() {
		if m != nil {
			m.test = nil
			_ = m.close()
			m = nil
		}
	}
	t.Cleanup(stop)
	stopAtScreenTime(m)
	m.clicks.Now = nil // a second click of these tests is one of its own unless it comes as fast as by hand
	m.standard = func() runs.Budget { return runs.Budget{MaxRuns: 4, Timeout: 15 * time.Minute} }
	// Nothing here has to survive a power cut, and waiting for the disk takes most of the time on Windows.
	if _, err := m.store.SQL().Exec("PRAGMA synchronous=OFF"); err != nil {
		t.Fatal(err)
	}
	withHosts(t, m)
	local := recordingSource{localSource{m.store}, &[]runs.Request{}, nil}
	m.source, m.local = local, local
	open(m)
	as := func(m tea.Model) *model { return m.(*onDemand).drawn() }
	p := tuitest.Start(t, &onDemand{model: m}, env, tuitest.Options{
		Mouse: func(tm tea.Model) *kit.MouseMap { return as(tm).mouse },
		Keys:  func(tm tea.Model) *kit.Keymap { return as(tm).pageKeys() },
		Hints: func(tm tea.Model) []kit.Hint { return as(tm).shownHints() },
		Input: func(tm tea.Model) kit.InputFocus { return as(tm).shownInput() },
		Overview: func(tm tea.Model) *kit.ActionOverview {
			if o, ok := as(tm).windows.Top().(*kit.ActionOverview); ok {
				return o
			}
			return nil
		},
		Look:  func(tm tea.Model) string { return as(tm).prefs.Theme + " " + as(tm).prefs.Language },
		State: func(tm tea.Model) string { return clocks.ReplaceAllString(as(tm).view, "00:00") + as(tm).typed() },
		Ticks: func(msg tea.Msg) bool {
			switch msg.(type) {
			case testsTickMsg, hostsTickMsg, testTickMsg, vaultTickMsg:
				return true
			}
			return false
		},
		Timeout: testwait.Scaled(20 * time.Second),
	})
	return p, m, stop
}

// typed is the text of the open dialog or command line, which a small terminal may not show.
func (m *model) typed() string {
	switch w := m.windows.Top().(type) {
	case *kit.Dialog:
		return w.Value()
	case *kit.CommandLine:
		return w.Query()
	}
	return ""
}

// shownHints and shownInput are the hints and the input focus of the window on top, else of the page.
func (m *model) shownHints() []kit.Hint {
	if w, ok := m.windows.Top().(interface{ Hints() []kit.Hint }); ok {
		return w.Hints()
	}
	return m.barHints()
}

func (m *model) shownInput() kit.InputFocus {
	switch w := m.windows.Top().(type) {
	case *kit.Dialog:
		return w.Input()
	case *kit.CommandLine:
		return kit.InputText
	case *kit.Form:
		return w.Input()
	}
	return m.input()
}

// goTo opens a page by its name and puts the focus into its work area where rows is set.
func goTo(m *model, page string, rows bool) {
	for _, o := range m.projects.overview {
		if o.Name == "shop" {
			m.projects.list.Select(kit.ItemID(o.ID))
		}
	}
	area, tab, _ := strings.Cut(page, "/")
	m.setArea(kit.AreaID(area))
	if area == onProjects && tab != "" {
		id, _ := m.projects.list.Selected()
		m.openProject(string(id))
	}
	if tab != "" {
		m.setPage(kit.AreaID(area), kit.TabID(tab))
	}
	if rows {
		m.zone = kit.ZoneRows
	}
}

// state is a screen beside the plain pages: a page in another state, a form or a dialog.
type state struct {
	id, page string
	// rows puts the focus into the work area first, and keys are pressed then.
	rows bool
	keys []string
	// set changes the model before the keys.
	set func(t testing.TB, m *model)
	// window marks a dialog or a form.
	window bool
	// screen is the screen ID the help opens with; empty is the page.
	screen string
}

// help is the ID of the help page the screen has to open.
func (s state) help() string {
	if s.screen == "" {
		return s.page
	}
	return s.screen
}

// screens are all screens of the tests: the pages, which follow from areas, and the others.
func screens() []state {
	states := screenStates()
	for _, page := range pages(areas()) {
		// The focus is in the page where its actions are; a form is a screen of its own.
		_, form := formPageOf(page)
		states = append(states, state{id: page, page: page, rows: strings.Contains(page, "/") && !form})
	}
	return states
}

func testsOfHost(_ testing.TB, m *model) {
	m.hosts.list.Select("host:build1")
	m.useHost()
}

// screenStates are the screens that no page shows by itself.
func screenStates() []state {
	return []state{
		{id: "overview/empty", page: onOverview, set: noProjects, screen: onOverview + "/empty"},
		{id: "commands", page: onOverview, keys: []string{":"}, window: true, screen: commandsScreen},
		{id: "messages", page: onOverview, set: withMessages, keys: []string{"M"}, window: true, screen: messagesScreen},
		{id: "projects/add", page: onProjects, keys: []string{"n"}, window: true, screen: dialogAddProject.screen()},
		{id: "projects/remove", page: onProjects, keys: []string{"d"}, window: true, screen: dialogRemoveProject.screen()},
		{id: "projects/recipes/start", page: onRecipes, rows: true, set: withParams, keys: []string{"s"}, window: true, screen: dialogStartTest.screen()},
		{id: "projects/recipes/run", page: onRecipes, rows: true, set: withRun, screen: onRecipes + "/run"},
		{id: "projects/recipes/cancel", page: onRecipes, rows: true, set: withRun, keys: []string{"x"}, window: true, screen: dialogCancelTest.screen()},
		{id: "projects/settings/form", page: onOptions, rows: true, window: true, screen: formScreen(onOptions)},
		{id: "projects/settings/leave", page: onOptions, rows: true, keys: []string{"x", "esc"}, window: true, screen: dialogLeaveForm.screen()},
		{id: "tests/log", page: onTests, rows: true, keys: []string{"enter"}, screen: onTests + "/log"},
		{id: "tests/host", page: onHosts, set: testsOfHost, screen: onTests + "/host"},
		{id: "tests/start", page: onHosts, set: testsOfHost, keys: []string{"s"}, window: true, screen: dialogStartOnHost.screen()},
		{id: "tests/cancel", page: onHosts, set: testsOfHost, keys: []string{"x"}, window: true, screen: dialogCancelOnHost.screen()},
		{id: "code/empty", page: onFiles, set: noProjects},
		{id: "code/check/frozen", page: onCheck, rows: true, keys: []string{"F", "y"}},
		{id: "code/except", page: onCheck, rows: true, keys: []string{"E"}, window: true, screen: dialogExcept.screen()},
		{id: "code/unexcept", page: onCheck, rows: true, keys: []string{"d"}, window: true, screen: dialogUnexcept.screen()},
		{id: "code/freeze", page: onCheck, rows: true, keys: []string{"F"}, window: true, screen: dialogFreeze.screen()},
		{id: "hosts/host", page: onHosts, keys: []string{"down"}},
		{id: "hosts/doctor", page: onHosts, set: openChecks, screen: doctorview.ScreenID},
		{id: "hosts/add", page: onHosts, keys: []string{"n"}, window: true, screen: dialogAddHost.screen()},
		{id: "hosts/remove", page: onHosts, keys: []string{"down", "d"}, window: true, screen: dialogRemoveHost.screen()},
		{id: "hosts/service/setup", page: onHosts, keys: []string{"u"}, window: true, screen: dialogSetupService.screen()},
		{id: "hosts/service/remove", page: onHosts, keys: []string{"d"}, window: true, screen: dialogRemoveService.screen()},
		{id: "hosts/service/cancel", page: onHosts, set: serviceTests, keys: []string{"S"}, window: true, screen: dialogCancelService.screen()},
		{id: "settings/general/form", page: onGeneral, rows: true, window: true, screen: formScreen(onGeneral)},
		{id: "settings/budget/form", page: onBudget, rows: true, window: true, screen: formScreen(onBudget)},
		{id: "settings/offload/form", page: onOffload, rows: true, window: true, screen: formScreen(onOffload)},
		{id: "settings/data/form", page: onData, rows: true, window: true, screen: formScreen(onData)},
		{id: "settings/vault/entries", page: onVault, set: lockedVault, screen: onVault},
		{id: "settings/vault/form", page: onVault, set: lockedVault, keys: []string{"n"}, window: true, screen: dialogVaultForm.screen()},
		{id: "settings/vault/recovery", page: onVault, set: newRecoveryKey, window: true, screen: dialogVaultRecovery.screen()},
		{id: "settings/vault/lock", page: onVault, set: askToLock, window: true, screen: dialogVaultLock.screen()},
		{id: "settings/git/form", page: onAccess, rows: true, keys: []string{"n"}, window: true, screen: formScreen(onAccess)},
		{id: "settings/git/remove", page: onAccess, rows: true, keys: []string{"d"}, window: true, screen: dialogRemoveAccess.screen()},
		{id: "update/ask", page: onOverview, set: askForUpdate, window: true, screen: dialogAskUpdate.screen()},
		{id: "update/done", page: onOverview, set: updateIsDone, window: true, screen: dialogUpdateDone.screen()},
	}
}

func noProjects(t testing.TB, m *model) {
	if _, err := m.store.SQL().Exec(`DELETE FROM runs; DELETE FROM projects`); err != nil {
		t.Fatal(err)
	}
	m.reloadProjects()
	m.reloadDash()
	m.reloadCode()
	m.hosts.hosts = nil
}

func withParams(_ testing.TB, m *model) {
	m.projects.recipes[m.projects.open] = core.Recipes{Recipes: []core.Recipe{{Source: "make", Name: "test", Params: "target=all +files"}}}
	m.fillRecipes()
}

func withMessages(_ testing.TB, m *model) {
	m.warn("the settings file has an unknown key")
	m.fail(errors.New("reading the runs failed: database is locked"))
}

func withRun(_ testing.TB, m *model) {
	done := make(chan struct{})
	m.test = &testView{handle: &fakeHandle{done: done}, elapsed: 72 * time.Second, lines: []string{"compiling shop", "ok"},
		run: runs.Run{ID: "c0ffee000001", ProjectID: m.projects.open, Project: "shop", Recipe: "test", Runner: "make", State: runs.Running, Log: "/x"}}
}

func serviceTests(_ testing.TB, m *model) {
	m.hosts.service.ops.(*fakeService).status.Tests = 2
	m.hosts.service.status.Tests = 2
}

func askForUpdate(t testing.TB, m *model) {
	// A development build never looks for a release by itself.
	m.upd.updater = offlineUpdater(t, "dev")
	m.askUpdate(selfupdate.Consequences{Version: "v0.1.1", OtherProcesses: 2})
}

func updateIsDone(_ testing.TB, m *model) {
	m.upd.done, m.upd.doneVersion = &upgrade.Outcome{}, "v0.1.1"
	m.doneUpdate()
}

func lockedVault(_ testing.TB, m *model) { showVault(m, vault.StateLocked) }

func newRecoveryKey(_ testing.TB, m *model) {
	showVault(m, vault.StateUnlocked)
	m.showRecoveryKey("AGE-SECRET-KEY-1INVENTEDINVENTEDINVENTEDINVENTEDINVENTEDINVENTEDINVENTED00")
}

func askToLock(_ testing.TB, m *model) {
	showVault(m, vault.StateUnlocked)
	m.askVaultLock()
}

// open starts the interface and leads it to the screen s.
func (w world) open(t testing.TB, env tuitest.Env, s state) (*tuitest.Program, *model, func()) {
	t.Helper()
	p, m, stop := w.start(t, env, func(m *model) {
		goTo(m, s.page, s.rows)
		if s.set != nil {
			s.set(t, m)
		}
	})
	p.Press(s.keys...)
	if s.window && !m.windows.Active() && m.focusedForm() == nil {
		t.Fatalf("neither a window nor a form is open:\n%s", ansi.Strip(p.View()))
	}
	return p, m, stop
}

// TestScreens checks every page, dialog and form with tuitest.
func TestScreens(t *testing.T) {
	w := newWorld(t)
	app := tuitest.App{Width: minWidth, Height: minHeight, Languages: []i18n.Lang{i18n.English, i18n.German}, Catalogs: catalog()}
	for _, s := range screens() {
		stop := func() {}
		app.Screens = append(app.Screens, tuitest.Screen{ID: s.id, Window: s.window, Settings: s.page == onGeneral,
			Open: func(t testing.TB, env tuitest.Env) *tuitest.Program {
				// A screen has one interface at a time, and hundreds of them would fill the memory.
				stop()
				p, _, end := w.open(t, env, s)
				stop = end
				return p
			}})
	}
	tuitest.Check(t, app)
}

func TestEveryStartOfAScreenShowsTheSameTime(t *testing.T) {
	w := newWorld(t)
	for _, s := range []state{
		{id: "messages", page: onOverview, set: withMessages},
		{id: "tests", page: onTests},
		{id: "recipes", page: onRecipes},
	} {
		_, m, stop := w.open(t, tuitest.Env{Width: minWidth, Height: minHeight, Language: i18n.English}, s)
		shown := map[string]time.Time{"overview": m.dash.now}
		switch s.page {
		case onTests:
			shown["tests"] = m.tests.now
		case onRecipes:
			shown["recipes"] = m.projects.now
		}
		for _, e := range m.inbox.Entries() {
			shown[e.Title] = e.Time
		}
		for what, at := range shown {
			if !at.Equal(screenTime) {
				t.Errorf("%s: the time of %q is %v, want %v", s.id, what, at, screenTime)
			}
		}
		stop()
	}
}

func TestThePageGeneralNeverOffersSave(t *testing.T) {
	m := shopModel(t)
	goTo(m, onGeneral, true)
	choose(t, m, fieldMouse, choiceOff)
	rows, _ := m.overviewLists()
	if slices.ContainsFunc(rows, func(r kit.ActionOverviewRow) bool { return r.Action == actSave }) || contains(screen(m), "save") {
		t.Fatalf("save is offered:\n%s", screen(m))
	}
}

func TestAFormOffersSaveOnlyWithChanges(t *testing.T) {
	// Save stands in the action overview and as a button of the form.
	offers := func(m *model) (row, button bool) {
		rows, _ := m.overviewLists()
		return slices.ContainsFunc(rows, func(r kit.ActionOverviewRow) bool { return r.Action == actSave }), contains(screen(m), "[ save ]")
	}
	for _, page := range []string{onBudget, onOptions} {
		m := shopModel(t)
		goTo(m, page, true)
		m.refresh()
		if row, button := offers(m); row || button {
			t.Errorf("%s without changes: in the overview %v, a button %v", page, row, button)
		}
		press(m, "1")
		if row, button := offers(m); !row || !button {
			t.Errorf("%s with changes: in the overview %v, a button %v", page, row, button)
		}
	}
}

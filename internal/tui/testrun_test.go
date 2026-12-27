package tui

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// inventRun shows a made-up running test, so the screens depend on neither a process nor the clock. The handle
// is a placeholder that nothing may wait on, so it goes before the model closes.
func inventRun(t *testing.T, m *model) {
	t.Helper()
	shop, err := m.store.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	m.test = &testView{
		handle: &runs.Handle{},
		run: runs.Run{ID: "1a2b3c4d5e6f", ProjectID: shop.ID, Project: "shop", Recipe: "check", Args: []string{}, Runner: "just", State: runs.Running,
			Log: "/home/example/.qatlas/argus/logs/1a2b3c4d5e6f.log"},
		elapsed: 72 * time.Second,
		lines:   []string{"compiling shop", "\x1b[32mok\x1b[0m   shop/cart  0.4s", "evil\x07bell", "--- FAIL: TestCheckout"},
	}
	t.Cleanup(func() { m.test = nil })
	m.refresh()
}

// TestSplitArgsReadsWhatIsShown types the arguments of a run as they are shown.
func TestSplitArgsReadsWhatIsShown(t *testing.T) {
	want := []string{"-v", "a b", "", "it's", `"`, "(x)"}
	if got, closed := splitArgs(runs.ArgsText(want)); !closed || !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGoldenTestRun(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		openTab(m, "shop", tabRecipes, kit.ZoneRows)
		press(m, "s")
		typeText(m, "all 'a b'")
		checkGolden(t, "test-start."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		inventRun(t, m)
		checkGolden(t, "test-run."+lang.code+".golden", m)
		press(m, "x")
		checkGolden(t, "test-cancel."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		code := 1
		m.test.handle, m.test.run.State, m.test.run.ExitCode = nil, runs.Failed, &code
		m.refresh()
		checkGolden(t, "test-ended."+lang.code+".golden", m)
	}
}

func TestLogControlCharactersStayOutOfTheScreen(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	openTab(m, "shop", tabRecipes, kit.ZoneSubtabs)
	inventRun(t, m)
	if !strings.Contains(m.view, "compiling shop") || strings.ContainsAny(m.view, "\x07") || strings.Contains(m.view, "\x1b[32m") {
		t.Fatal("a control character of the log reached the screen")
	}
}

func TestLogTabsReachTheNextColumn(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	openTab(m, "shop", tabRecipes, kit.ZoneSubtabs)
	inventRun(t, m)
	m.test.lines = []string{"ok  \tshop/cart\x07\t0.4s", "\x1b[32mok\x1b[0m\tgreen", "日本\twide", "12345678\tfull", "\tindented"}
	m.refresh()
	got := screen(m)
	for _, want := range []string{"ok      shop/cart\\a     0.4s", "ok      green", "日本    wide", "12345678        full", "        indented"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing:\n%s", want, got)
		}
	}
	if strings.Contains(got, `\t`) {
		t.Errorf("a tab is escaped:\n%s", got)
	}
}

func TestSplitArgs(t *testing.T) {
	for line, want := range map[string][]string{
		"": nil, "  ": nil, "all": {"all"}, " a  b ": {"a", "b"}, `"a b" 'c "d"' e'f 'g`: {"a b", `c "d"`, "ef g"},
		`""`: {""}, `a\ b`: {`a\`, "b"}, "$HOME;ls": {"$HOME;ls"},
	} {
		if got, ok := splitArgs(line); !ok || !slices.Equal(got, want) {
			t.Errorf("%q: %q %v, want %q", line, got, ok, want)
		}
	}
	for _, line := range []string{`"a`, `a 'b c`, `it's`} {
		if _, ok := splitArgs(line); ok {
			t.Errorf("%q: the open quote was taken", line)
		}
	}
}

// recordingSource is this device with starts that only note what they were asked for.
type recordingSource struct {
	localSource
	asked *[]runs.Request
	err   error
}

func (s recordingSource) Start(_ context.Context, req runs.Request) (runHandle, error) {
	*s.asked = append(*s.asked, req)
	if s.err != nil {
		return nil, s.err
	}
	done := make(chan struct{})
	close(done)
	return &fakeHandle{run: runs.Run{ID: "new", ProjectID: req.Project, Project: req.Project, Recipe: req.Recipe, Args: append([]string{}, req.Args...), State: runs.Running}, done: done}, nil
}

// recordStarts replaces the starts of m and lets no placeholder of a run outlive the test.
func recordStarts(t *testing.T, m *model, err error) *[]runs.Request {
	t.Helper()
	asked := &[]runs.Request{}
	m.source = recordingSource{localSource{m.store}, asked, err}
	t.Cleanup(func() { m.test = nil })
	return asked
}

func TestTheMarkedRecipeStartsWithoutItsNameTyped(t *testing.T) {
	for _, way := range []string{"key", "click"} {
		m := newTestModel(t)
		invent(t, m)
		asked := recordStarts(t, m, nil)
		openTab(m, "shop", tabRecipes, kit.ZoneRows)
		pressKey(m, tea.KeyDown)
		if way == "key" {
			press(m, "s")
		} else {
			click(t, m, "start test", "actions")
		}
		if len(*asked) != 1 || m.projects.dialog != nil || (*asked)[0].Recipe != "check" || (*asked)[0].Project != "shop" || len((*asked)[0].Args) != 0 {
			t.Fatalf("%s: asked %+v, dialog %v", way, *asked, m.projects.dialog != nil)
		}
		if m.shownTest() == nil || !contains(screen(m), "shop ›") {
			t.Fatalf("%s: the test is not on the page:\n%s", way, screen(m))
		}
	}
}

func TestARecipeWithParametersAsksForThem(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	asked := recordStarts(t, m, nil)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	press(m, "s")
	if m.projects.dialog == nil || !contains(screen(m), "target=all +files") {
		t.Fatalf("no question for the arguments:\n%s", screen(m))
	}
	typeText(m, `one "two words`)
	enter(m)
	if len(*asked) != 0 || m.projects.dialog == nil || !contains(screen(m), "A quote is not closed.") {
		t.Fatalf("an open quote was taken: %+v\n%s", *asked, screen(m))
	}
	typeText(m, `"`)
	enter(m)
	if len(*asked) != 1 || (*asked)[0].Recipe != "build" || !slices.Equal((*asked)[0].Args, []string{"one", "two words"}) || m.projects.dialog != nil {
		t.Fatalf("asked %+v", *asked)
	}
}

func TestARefusedStartLeavesTheRecipes(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	recordStarts(t, m, errors.New("no \x1b[2Jway"))
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	pressKey(m, tea.KeyDown)
	press(m, "s")
	if m.test != nil || !contains(screen(m), "way") || strings.Contains(m.view, "\x1b[2J") || !contains(screen(m), "RUNNER") {
		t.Fatalf("test %v:\n%s", m.test != nil, screen(m))
	}
}

func TestARecipeHiddenByJustDoesNotStartTheOther(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	asked := recordStarts(t, m, nil)
	m.projects.recipes["shop"] = core.Recipes{Recipes: []core.Recipe{{Source: "just", Name: "check"}, {Source: "make", Name: "check"}}}
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	pressKey(m, tea.KeyDown)
	press(m, "s")
	if len(*asked) != 0 || !contains(screen(m), "starts the one of just") {
		t.Fatalf("asked %+v:\n%s", *asked, screen(m))
	}
}

func TestARunningTestLeavesTheOtherProjectsInReach(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	inventRun(t, m)
	pressKey(m, tea.KeyEscape)
	if m.projects.open != "" || m.test == nil {
		t.Fatalf("open %q, test %v", m.projects.open, m.test != nil)
	}
	// The project of the test stays, as its page is the way to the test.
	press(m, "d")
	if m.projects.dialog != nil || !contains(m.toast.Text, "is still running") || !contains(screen(m), "⚠ The test check") {
		t.Fatalf("removing the project of a running test was offered:\n%s", screen(m))
	}
	// Another project opens, but the interface starts one test at a time and says so.
	m.projects.recipes["old"] = core.Recipes{Recipes: []core.Recipe{{Source: "make", Name: "all"}}}
	openTab(m, "old", tabRecipes, kit.ZoneRows)
	handle := m.test.handle
	press(m, "s")
	if m.test.handle != handle || !contains(flat(m), "The test check of shop is still running") {
		t.Fatalf("a second test started or nothing says why not:\n%s", screen(m))
	}
	press(m, "x")
	if m.projects.dialog != nil {
		t.Fatal("the page of another project cancels the test")
	}
	openTab(m, "shop", tabRecipes, kit.ZoneSubtabs)
	if !contains(screen(m), "compiling shop") {
		t.Fatalf("the test is not on the page of its project:\n%s", screen(m))
	}
	press(m, "x")
	if m.projects.dialog == nil {
		t.Fatal("the test cannot be cancelled from its page")
	}
	pressKey(m, tea.KeyEscape)
	click(t, m, "cancel test", "cancel")
	if m.projects.dialog == nil {
		t.Fatal("a click on cancel does not ask")
	}
}

// queuedSource is an invented source where every run waits at the place.
type queuedSource struct {
	*fakeHost
	place int
}

func (s queuedSource) Position(context.Context, string) (int, error) { return s.place, nil }

func TestALocalTestIsReadFromThisDeviceAfterAHostIsChosen(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	withHosts(t, m)
	local := &fakeHost{log: []string{"first line"}}
	m.local = queuedSource{local, 3}
	inventRun(t, m)
	m.test.run.State = runs.Queued
	m.test.handle = &fakeHandle{run: m.test.run}
	useBuild1(t, m)
	m.Update(testTickMsg{})
	if m.test.run.Position != 3 {
		t.Fatalf("place %d is not the one of this device", m.test.run.Position)
	}
	m.test.run.State = runs.Running
	for _, line := range []string{"second line", "third line"} {
		local.log = append(local.log, line)
		m.Update(testTickMsg{})
		if !slices.Equal(m.test.lines, local.log) {
			t.Fatalf("log %q, want %q", m.test.lines, local.log)
		}
	}
}

// TestStartAndCancelFromProject opens a project, starts a real recipe from its recipes, cancels it with its question and
// goes back to the recipes.
func TestStartAndCancelFromProject(t *testing.T) {
	for _, tool := range []string{"make", "sleep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	m := newTestModel(t)
	addDir(t, m, "garden", map[string]string{"Makefile": "slow:\n\t@echo started; sleep 60\n"})
	m.reloadProjects()
	m.refresh()
	for _, key := range []rune{tea.KeyEnter, tea.KeyRight, tea.KeyDown} {
		pressKey(m, key)
	}
	press(m, "s")
	if m.test == nil || m.test.handle == nil {
		t.Fatalf("no test started:\n%s", screen(m))
	}
	h := m.test.handle
	testwait.Until(t, 10*time.Second, "the output of the recipe", func() bool {
		m.Update(testTickMsg{})
		return strings.Contains(screen(m), "started")
	})
	press(m, "x")
	press(m, "y")
	testwait.Until(t, 20*time.Second, "the end of the test", func() bool {
		select {
		case <-h.Done():
			return true
		default:
			return false
		}
	})
	m.Update(testEndedMsg{})
	if m.test.handle != nil || m.test.run.State != runs.Cancelled {
		t.Fatalf("test %s, exit %v", m.test.run.State, m.test.run.ExitCode != nil)
	}
	pressKey(m, tea.KeyEscape)
	if m.test != nil || m.page() != onRecipes || !strings.Contains(screen(m), "cancelled · just now") {
		t.Fatalf("page %q, test %v:\n%s", m.page(), m.test != nil, screen(m))
	}
	enter(m)
	if r, _ := m.markedRun(); m.area != areaTests || r.ID != h.Run().ID {
		t.Fatalf("enter opened %q in %q", r.ID, m.area)
	}
}

func TestQuittingEndsARunningTest(t *testing.T) {
	for _, tool := range []string{"make", "sleep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	m := newTestModel(t)
	p := addDir(t, m, "garden", map[string]string{"Makefile": "slow:\n\t@sleep 60\n"})
	m.reloadProjects()
	openTab(m, p.ID, tabRecipes, kit.ZoneRows)
	press(m, "s")
	if m.test == nil {
		t.Fatalf("no test started:\n%s", screen(m))
	}
	h := m.test.handle
	pressKey(m, tea.KeyEscape) // the test goes on behind the list
	m.stopTest()
	if r, err := h.Wait(); err != nil || r.State != runs.Cancelled {
		t.Fatalf("state %q, err %v", r.State, err)
	}
}

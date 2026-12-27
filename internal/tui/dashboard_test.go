package tui

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/overview"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// addDir adds a project with a directory of its own that holds a Makefile and files.
func addDir(t *testing.T, m *model, name string, files map[string]string) core.Project {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(dir, "Makefile"), ""); err != nil {
		t.Fatal(err)
	}
	for f, text := range files {
		if err := writeFile(filepath.Join(dir, f), text); err != nil {
			t.Fatal(err)
		}
	}
	p, err := m.store.AddProject(context.Background(), dir, name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// tooLong is a file far over every limit of its lines.
var tooLong = map[string]string{"big.go": "package big\n" + strings.Repeat("var _ = 1\n", 3000)}

func insertEnded(t *testing.T, m *model, id, project, recipe string, state runs.State, at time.Time) {
	t.Helper()
	stamp := at.UTC().Format(time.RFC3339)
	if _, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, log_path, args)
		VALUES (?, ?, ?, 'make', ?, ?, ?, '/x', '[]')`, id, project, recipe, stamp, stamp, string(state)); err != nil {
		t.Fatal(err)
	}
}

// liveSource is this device with a running and a waiting run that no process stands for.
type liveSource struct {
	localSource
	live []runs.Run
}

func (s liveSource) Active(context.Context) ([]runs.Run, error) { return s.live[:1:1], nil }
func (s liveSource) Queue(context.Context) ([]runs.Run, error)  { return slices.Clone(s.live), nil }
func (s liveSource) Get(ctx context.Context, id string) (runs.Run, error) {
	for _, r := range s.live {
		if r.ID == id {
			return r, nil
		}
	}
	return s.localSource.Get(ctx, id)
}

// fullDash is the overview with a row of every kind: a running, a waiting and two failed runs, a project over a
// limit, one that is gone and two hosts. The failure "fold" is older than the runs the area Tests lists.
func fullDash(t *testing.T) *model {
	t.Helper()
	m := newStartModel(t)
	withHosts(t, m)
	shop := addDir(t, m, "shop", tooLong)
	addDir(t, m, "fine", map[string]string{"a.go": "package a\n"})
	gone := addDir(t, m, "gone", nil)
	if err := os.RemoveAll(gone.Path); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	insertEnded(t, m, "fold", shop.ID, "old", runs.Failed, now.Add(-100*time.Hour))
	insertEnded(t, m, "fnew", shop.ID, "new", runs.Failed, now.Add(-2*time.Hour))
	for i := range historyRuns {
		insertEnded(t, m, fmt.Sprintf("p%03d", i), shop.ID, "other", runs.Passed, now.Add(-time.Duration(i+10)*time.Minute))
	}
	live := liveSource{localSource{m.store}, []runs.Run{
		{ID: "live1", ProjectID: shop.ID, Project: "shop", Recipe: "check", Args: []string{}, Runner: "make", State: runs.Running, Started: now},
		{ID: "live2", ProjectID: shop.ID, Project: "shop", Recipe: "e2e", Args: []string{}, Runner: "make", State: runs.Queued, Position: 1, Started: now}}}
	m.source, m.local = live, live
	m.setArea(areaOverview)
	m.dash.Running, m.dash.Waiting = live.live[:1], live.live[1:]
	settle(m, m.nextCheck())
	settle(m, m.probeHosts())
	settle(m, m.readService())
	pressKey(m, tea.KeyHome)
	return m
}

func markDash(t *testing.T, m *model, key string) {
	t.Helper()
	for range m.dashRows() {
		pressKey(m, tea.KeyUp)
	}
	for range m.dashRows() {
		if m.dash.key == key {
			return
		}
		pressKey(m, tea.KeyDown)
	}
	t.Fatalf("no way to the row %q on:\n%s", key, screen(m))
}

func TestOverviewIsTheStandardStartPage(t *testing.T) {
	dir := t.TempDir()
	m := reopen(t, dir)
	if m.area != areaOverview || m.prefs.Start != string(areaOverview) {
		t.Fatalf("area %q, start %q", m.area, m.prefs.Start)
	}
	m.prefs.Start = string(areaProjects)
	if err := uiprefs.Save(uiprefs.Path(dir), m.prefs, m.schema); err != nil {
		t.Fatal(err)
	}
	if again := reopen(t, dir); again.area != areaProjects {
		t.Fatalf("the chosen start page gave way to %q", again.area)
	}
}

// markedIn is the entry the list of the open area marks, or the project whose check the area Code shows.
func markedIn(m *model) string {
	switch m.area {
	case areaTests:
		id, _ := m.tests.list.Selected()
		return string(id)
	case areaHosts:
		id, _ := m.hosts.list.Selected()
		return string(id)
	case areaCode:
		return fmt.Sprintf("%s check %v", m.code.project, m.tab == tabCheck)
	}
	return ""
}

func TestEveryRowOpensItsPlaceByEnterAndByClick(t *testing.T) {
	for _, c := range []struct{ text, area, marked string }{
		{"shop › check", "tests", "live1"},
		{"shop › e2e", "tests", "live2"},
		{"shop › new", "tests", "fnew"},
		{"shop › old", "tests", "fold"},
		{"over the limit", "code", "shop check true"},
		{"folder is gone", "code", "gone check true"},
		{"Local service", "hosts", "local"},
		{"build2", "hosts", "host:build2"},
	} {
		for _, way := range []string{"enter", "click"} {
			t.Run(c.text+" "+way, func(t *testing.T) {
				m := fullDash(t)
				if way == "click" {
					click(t, m, c.text, "")
				} else {
					rows := m.dashRows()
					i := slices.IndexFunc(rows, func(r dashRow) bool { return strings.Contains(r.label+" "+r.word, c.text) })
					if i < 0 {
						t.Fatalf("no row %q on:\n%s", c.text, screen(m))
					}
					markDash(t, m, rows[i].key)
					enter(m)
				}
				if string(m.area) != c.area || markedIn(m) != c.marked {
					t.Fatalf("area %q marks %q:\n%s", m.area, markedIn(m), screen(m))
				}
			})
		}
	}
}

func TestAFailedQueryLeadsToItsProject(t *testing.T) {
	for _, way := range []string{"enter", "click"} {
		m := newStartModel(t)
		shop := addDir(t, m, "shop", nil)
		addDir(t, m, "fine", nil)
		branches, recipe := "main", "check"
		if _, err := m.store.SetWatch(context.Background(), "shop", core.WatchChange{Branches: &branches, Recipe: &recipe}); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.SQL().Exec(`UPDATE projects SET watch_error = 'no answer' WHERE id = ?`, shop.ID); err != nil {
			t.Fatal(err)
		}
		m.setArea(areaOverview)
		m.refresh()
		if way == "click" {
			click(t, m, "shop", "no answer")
		} else {
			markDash(t, m, "watch:"+shop.ID)
			enter(m)
		}
		if m.page() != onProject || m.projects.open != shop.ID || !contains(screen(m), "failed last: no answer") {
			t.Fatalf("%s: page %q, open %q:\n%s", way, m.page(), m.projects.open, screen(m))
		}
		// A query that succeeds takes the row away.
		if _, err := m.store.SQL().Exec(`UPDATE projects SET watch_error = ''`); err != nil {
			t.Fatal(err)
		}
		m.setArea(areaOverview)
		m.refresh()
		if contains(screen(m), "Automatic runs") {
			t.Fatalf("the section stays:\n%s", screen(m))
		}
	}
}

func TestAnOldFailureStaysListedAndMarkedWhileTestsRefreshes(t *testing.T) {
	m := fullDash(t)
	click(t, m, "shop › old", "")
	for range 2 {
		m.Update(testsTickMsg{})
	}
	if r, ok := m.markedRun(); !ok || r.ID != "fold" || !strings.Contains(screen(m), "shop › make old") {
		t.Fatalf("marked %q:\n%s", r.ID, screen(m))
	}
	// The run is only a guest: the list is as ever once it opens on its own.
	openArea(m, areaCode)
	openArea(m, areaTests)
	if slices.ContainsFunc(m.tests.runs, func(r runs.Run) bool { return r.ID == "fold" }) {
		t.Fatal("the old run is still in the list")
	}
}

func TestARunRowLeavesTheHostInUseAndTheOpenLog(t *testing.T) {
	m := fullDash(t)
	useBuild1(t, m)
	enter(m)
	if m.host != "build1" || m.tests.log == nil {
		t.Fatalf("host %q, log %v", m.host, m.tests.log != nil)
	}
	openArea(m, areaOverview)
	click(t, m, "shop › old", "")
	if r, _ := m.markedRun(); m.host != "" || m.area != areaTests || m.tests.log != nil || r.ID != "fold" {
		t.Fatalf("host %q, area %q, log %v, marked %q", m.host, m.area, m.tests.log != nil, r.ID)
	}
	enter(m)
	if m.tests.log == nil || m.tests.log.run.ID != "fold" {
		t.Fatal("enter in Tests does not open the log of the run")
	}
}

func TestACodeRowLeavesARunningTestInProjectsAlone(t *testing.T) {
	m := fullDash(t)
	inventRun(t, m)
	running := *m.test
	click(t, m, "over the limit", "")
	if m.test == nil || m.test.handle != running.handle || m.test.run.ID != running.run.ID || m.code.project != "shop" {
		t.Fatalf("test %+v, project %q", m.test, m.code.project)
	}
	openArea(m, areaProjects)
	if id, _ := m.projects.list.Selected(); string(id) != running.run.ProjectID {
		t.Fatalf("marked %q", id)
	}
	openTab(m, running.run.ProjectID, tabRecipes, kit.ZoneSubtabs)
	if !strings.Contains(screen(m), "compiling shop") {
		t.Fatalf("the running test is gone:\n%s", screen(m))
	}
}

func TestACodeRowOfAProjectAddedByTheCommandLine(t *testing.T) {
	m := fullDash(t)
	addDir(t, m, "late", tooLong)
	_, cmd := m.Update(testsTickMsg{})
	_ = cmd // the tick of the clock
	m.dash.checking = false
	settle(m, m.nextCheck())
	click(t, m, "late", "over the limit")
	if markedIn(m) != "late check true" {
		t.Fatalf("area %q shows %q", m.area, markedIn(m))
	}
}

func TestTheOverviewWorksWhileCodeAndHostsStillRead(t *testing.T) {
	m := newStartModel(t)
	withHosts(t, m)
	for _, name := range []string{"one", "two"} {
		addDir(t, m, name, nil)
	}
	m.setArea(areaOverview)
	release, began, probed := make(chan int), make(chan string, 2), make(chan struct{})
	m.dash.check = func(_ context.Context, p core.Project) overview.CodeStatus {
		began <- p.Name
		return overview.CodeStatus{Project: p, State: overview.CodeChecked, Violations: <-release}
	}
	m.probe = func(context.Context, core.Host) hostStatus {
		<-probed
		return hostStatus{checked: true, reachable: true, version: "9.9.9"}
	}
	msgs := make(chan tea.Msg, 4)
	background := func(cmd tea.Cmd) { go func() { msgs <- cmd() }() }
	background(m.probeHosts())
	background(m.nextCheck())
	m.refresh()

	// Both block now; the page shows every project and host as being read, and the keys work.
	wantScreen(t, m, "one", "two", "reading", "build1", "checking")
	before := m.dash.key
	if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyDown}); cmd != nil || m.dash.key == before {
		t.Fatalf("the mark did not move, or a second check began: %v", cmd != nil)
	}
	openArea(m, areaProjects)
	if cmd := m.nextCheck(); cmd != nil {
		t.Fatal("a second check began")
	}
	openArea(m, areaOverview)

	// The projects fill one by one, then the hosts.
	first := <-began
	release <- 3
	_, next := m.Update(<-msgs)
	wantScreen(t, m, "3 over the limit", "reading", "checking")
	background(next)
	if second := <-began; second == first {
		t.Fatalf("%q was checked twice", first)
	}
	release <- 0
	_, next = m.Update(<-msgs)
	if next != nil || strings.Contains(screen(m), "reading") {
		t.Fatalf("after the last check: command %v\n%s", next != nil, screen(m))
	}
	close(probed)
	m.Update(<-msgs)
	wantScreen(t, m, "reachable", "version 9.9.9")
}

func TestCodeIsCheckedAgainOnlyAfterThePauseOrOnOpening(t *testing.T) {
	m := newStartModel(t)
	addDir(t, m, "one", nil)
	checks := 0
	m.dash.check = func(_ context.Context, p core.Project) overview.CodeStatus {
		checks++
		return overview.CodeStatus{Project: p, State: overview.CodeChecked}
	}
	m.setArea(areaOverview)
	settle(m, m.nextCheck())
	if m.nextCheck() != nil || checks != 1 {
		t.Fatalf("%d checks, or another one at once", checks)
	}
	wantScreen(t, m, "All projects are within their limits.")
	m.dash.checked = time.Now().Add(-codeInterval)
	settle(m, m.nextCheck())
	openArea(m, areaTests)
	m.dash.checked = time.Now().Add(-codeInterval)
	m.Update(testsTickMsg{})
	if m.dash.checking || checks != 2 {
		t.Fatalf("%d checks, one under way outside of the overview: %v", checks, m.dash.checking)
	}
	openArea(m, areaOverview)
	if checks != 3 {
		t.Fatalf("%d checks after opening the page again", checks)
	}
}

func TestClosingCancelsTheCodeCheckBeforeTheStoreCloses(t *testing.T) {
	m := newStartModel(t)
	addDir(t, m, "one", nil)
	m.openDash()
	began, ended := make(chan struct{}), make(chan error, 1)
	m.dash.check = func(ctx context.Context, p core.Project) overview.CodeStatus {
		close(began)
		<-ctx.Done()
		_, err := m.store.Projects(context.Background())
		ended <- err
		return overview.CodeStatus{Project: p, State: overview.CodeFailed}
	}
	cmd := m.nextCheck()
	go cmd()
	<-began
	if err := m.close(); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err != nil {
		t.Fatalf("the check met a closed store: %v", err)
	}
	m.dash.checking = false
	if m.nextCheck() != nil || cmd() != nil {
		t.Fatal("a check began after the end")
	}
}

func TestTheMarkStaysOnItsRowWhileRowsComeAndGo(t *testing.T) {
	m := fullDash(t)
	markDash(t, m, "failed:"+m.dash.Projects[slices.IndexFunc(m.dash.Projects, func(p core.Project) bool { return p.Name == "shop" })].ID+":old")
	key := m.dash.key
	fail := func(id, recipe string) {
		insertEnded(t, m, id, m.dash.Failed[0].Run.ProjectID, recipe, runs.Failed, time.Now())
		m.Update(testsTickMsg{})
	}
	fail("x1", "another")
	if m.dash.key != key || !strings.Contains(screen(m), "> shop › old") {
		t.Fatalf("marked %q:\n%s", m.dash.key, screen(m))
	}
	// The rows of the runs go, as the store knows none; the recipe fails again as another run.
	fail("x2", "old")
	if m.dash.key != key {
		t.Fatalf("marked %q", m.dash.key)
	}
	enter(m)
	if markedIn(m) != "x2" {
		t.Fatalf("enter led to %q", markedIn(m))
	}
	// A row that is gone leaves the mark in its place.
	openArea(m, areaOverview)
	at := m.dash.idx
	insertEnded(t, m, "x3", m.dash.Failed[0].Run.ProjectID, "old", runs.Passed, time.Now().Add(time.Second))
	m.Update(testsTickMsg{})
	if m.dash.key == key || m.dash.idx > at || !strings.Contains(screen(m), "> ") {
		t.Fatalf("marked %q at %d, was at %d", m.dash.key, m.dash.idx, at)
	}
}

func TestTheEmptyOverviewOffersToAddAProject(t *testing.T) {
	for _, way := range []string{"key", "click"} {
		m := newStartModel(t)
		wantScreen(t, m, "A project is a folder", "add a project", "Local service")
		if way == "click" {
			click(t, m, "add a project", "[")
		} else {
			press(m, "n")
		}
		if m.projects.dialog == nil {
			t.Fatalf("%s: no dialog:\n%s", way, screen(m))
		}
		dir := filepath.Join(t.TempDir(), "garden")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := writeFile(filepath.Join(dir, "Makefile"), ""); err != nil {
			t.Fatal(err)
		}
		typeText(m, dir)
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		wantScreen(t, m, "garden", "reading", "No test is running or waiting.")
		settle(m, cmd)
		wantScreen(t, m, "All projects are within their limits.")
		press(m, "n")
		if m.area != areaOverview || m.projects.dialog != nil {
			t.Fatalf("area %q, dialog %v", m.area, m.projects.dialog != nil)
		}
	}
}

func TestASmallTerminalShowsTheMarkedRowAndReachesEveryRow(t *testing.T) {
	m := fullDash(t)
	m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	wantScreen(t, m, "Running", "shop › check", "Failed last", "more lines")
	pressKey(m, tea.KeyHome)
	rows := m.dashRows()
	for i, r := range rows {
		if m.dash.key != r.key || !strings.Contains(strings.Join(strings.Split(screen(m), "\n")[3:], "\n"), "\n> ") && i > 0 {
			t.Fatalf("row %d: marked %q, want %q on:\n%s", i, m.dash.key, r.key, screen(m))
		}
		pressKey(m, tea.KeyDown)
	}
	for _, c := range []struct {
		code rune
		want int
	}{{tea.KeyHome, 0}, {tea.KeyPgDown, m.dash.page}, {tea.KeyPgUp, 0}, {tea.KeyEnd, len(rows) - 1}} {
		pressKey(m, c.code)
		if m.dash.key != rows[c.want].key {
			t.Fatalf("key %v: marked %q, want %q", c.code, m.dash.key, rows[c.want].key)
		}
	}
	wantScreen(t, m, "build2")
}

func TestDataOfTheOverviewIsEscaped(t *testing.T) {
	m := newStartModel(t)
	bad := "evil\x1b[2J\x07"
	m.dash.Projects = []core.Project{{ID: "p", Name: bad}}
	m.dash.Running = []runs.Run{{ID: "r", Project: bad, Recipe: bad, Args: []string{bad}, State: runs.Running}}
	m.dash.code["p"] = overview.CodeStatus{State: overview.CodeFailed, Err: bad}
	m.refresh()
	if strings.Contains(m.view, "\x1b[2J") || strings.Contains(m.view, "\x07") {
		t.Fatalf("a control character reached the screen: %q", m.view)
	}
	m.dash.err = bad
	m.refresh()
	if strings.Contains(m.view, "\x1b[2J") || !strings.Contains(screen(m), "cannot be read") {
		t.Fatalf("the error: %q", m.view)
	}
}

func TestTheServiceHasTheStatesOfTheCommandLine(t *testing.T) {
	m := newStartModel(t)
	if w := m.serviceRow().word; w != "not supported" {
		t.Errorf("without a service: %q", w)
	}
	v := &m.hosts.service
	v.ops = &fakeService{}
	if w := m.serviceRow().word; w != "checking" {
		t.Errorf("before the first read: %q", w)
	}
	for _, c := range []struct {
		msg  serviceMsg
		want string
	}{
		{serviceMsg{status: daemon.Status{Installed: true, Running: true}}, "running"},
		{serviceMsg{status: daemon.Status{Installed: true, ByHand: true}}, "started by hand"},
		{serviceMsg{status: daemon.Status{Installed: true}}, "not running"},
		{serviceMsg{}, "not set up"},
		{serviceMsg{err: service.ErrUnsupported}, "not supported"},
		{serviceMsg{err: errors.New("no bus")}, "not readable"},
	} {
		m.serviceDone(c.msg)
		if w := m.serviceRow().word; w != c.want {
			t.Errorf("%+v: %q, want %q", c.msg, w, c.want)
		}
	}
}

func TestAHostWithAnotherProtocolIsIncompatible(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = bufio.NewReader(c).ReadString('\n')
		_, _ = fmt.Fprintln(c, `{"type":"error","error":{"code":"incompatible","message":"no common protocol"}}`)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), testwait.Scaled(10*time.Second))
	defer cancel()
	st := probeHost(ctx, core.Host{Name: "old", Address: l.Addr().String()})
	m := newStartModel(t)
	if got := m.hostState(st); got != "incompatible" {
		t.Fatalf("state %q of %+v", got, st)
	}
	if got := m.hostState(hostStatus{checked: true}); got != "not reachable" {
		t.Fatalf("state %q without an answer", got)
	}
}

// inventDash fills the overview with made-up rows that depend on neither the clock nor a directory.
func inventDash(t *testing.T, m *model) {
	t.Helper()
	withHosts(t, m)
	settle(m, m.readService())
	v := m.dash
	v.now = epoch
	run := func(id, project, recipe string, state runs.State, ago time.Duration) runs.Run {
		return runs.Run{ID: id, ProjectID: project, Project: project, Recipe: recipe, Args: []string{}, State: state, Started: epoch.Add(-ago), Ended: epoch.Add(-ago)}
	}
	active := run("a1", "shop", "check", runs.Running, 72*time.Second)
	active.Ended = time.Time{}
	waiting := run("a2", "blog", "build", runs.Queued, 3*time.Second)
	waiting.Ended, waiting.Position = time.Time{}, 1
	v.Running, v.Waiting = []runs.Run{active}, []runs.Run{waiting}
	v.Failed = []overview.Failure{
		{Run: run("f1", "shop", "e2e", runs.Failed, 12*time.Minute), Result: &results.Result{Passed: 41, Failed: 2, Skipped: 1}},
		{Run: run("f2", "blog", "lint", runs.Failed, 50*time.Hour)},
	}
	v.Running[0].Args, v.Failed[1].Run.Args = []string{"cart"}, nil // nil are unknown ones
	for _, name := range []string{"blog", "old", "shop", "wiki"} {
		v.Projects = append(v.Projects, core.Project{ID: name, Name: name, Path: "/home/example/" + name})
	}
	v.code["blog"] = overview.CodeStatus{State: overview.CodeChecked}
	v.code["old"] = overview.CodeStatus{State: overview.CodeMissing}
	v.code["shop"] = overview.CodeStatus{State: overview.CodeChecked, Violations: 7}
	m.hosts.status["build1"] = hostStatus{checked: true, reachable: true, version: "9.9.9"}
	m.hosts.status["build2"] = hostStatus{checked: true, err: "refused"}
	pressKey(m, tea.KeyHome)
}

func TestGoldenOverview(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newStartModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.refresh()
		checkGolden(t, "overview-empty."+lang.code+".golden", m)
		inventDash(t, m)
		checkGolden(t, "overview."+lang.code+".golden", m)
		blog := &m.dash.Projects[0]
		blog.Watch = core.Watch{Rules: []core.WatchRule{{Branches: []string{"main"}, Recipe: "build"}},
			Error: "cannot list the refs of remote \"origin\": \x1b[2Jno answer"}
		m.refresh()
		checkGolden(t, "overview-watch."+lang.code+".golden", m)
		blog.Watch = core.Watch{}
		m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
		checkGolden(t, "overview-small."+lang.code+".golden", m)
		for _, line := range strings.Split(ansi.Strip(m.view), "\n") {
			if ansi.StringWidth(line) > minWidth {
				t.Errorf("%s: %q is too wide", lang.code, line)
			}
		}
	}
}

func TestFailuresHereAndOnAHostHaveRowsOfTheirOwn(t *testing.T) {
	m := newStartModel(t)
	here := runs.Run{ProjectID: "p1", Project: "shop", Recipe: "check", Args: []string{}}
	there := here
	there.Host = "build1"
	other := there
	other.ProjectID, other.Project = "", "blog"
	unregistered := there
	unregistered.ProjectID = ""
	keys := map[string]bool{}
	for _, r := range []runs.Run{here, there, other, unregistered} {
		keys[m.failedKey(r)] = true
	}
	if len(keys) != 4 {
		t.Fatalf("keys %v", keys)
	}
}

func TestRepeatOfARunOfAGoneHostStartsNothing(t *testing.T) {
	m := newStartModel(t)
	if cmd := m.repeatOnHost(runs.Run{Project: "shop", Recipe: "check", Host: "gone"}); cmd != nil || len(m.tests.started) != 0 {
		t.Fatal("a run started for a host that is not registered")
	}
}

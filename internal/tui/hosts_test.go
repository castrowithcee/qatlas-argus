package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// fakeHost is an invented source on another machine: it answers from lists and notes what the interface asks.
type fakeHost struct {
	active, queue []runs.Run
	log           []string
	started       []runs.Request
	cancelled     []string
	refreshed     int
}

func (*fakeHost) Caps() sourceCaps { return sourceCaps{} }
func (*fakeHost) Budget(context.Context) (runs.BudgetInfo, error) {
	return runs.BudgetInfo{}, errNotOnHost
}
func (*fakeHost) History(context.Context, int) ([]runs.Run, error)        { return nil, nil }
func (*fakeHost) Result(context.Context, string) (*results.Result, error) { return nil, nil }
func (*fakeHost) SetBudget(context.Context, map[string]string) (runs.BudgetInfo, error) {
	return runs.BudgetInfo{}, errNotOnHost
}
func (f *fakeHost) Active(context.Context) ([]runs.Run, error) {
	return append([]runs.Run(nil), f.active...), nil
}
func (f *fakeHost) Queue(context.Context) ([]runs.Run, error) {
	return append([]runs.Run(nil), f.queue...), nil
}
func (f *fakeHost) Position(context.Context, string) (int, error) { return 0, nil }
func (f *fakeHost) Get(_ context.Context, id string) (runs.Run, error) {
	for _, r := range append(append([]runs.Run(nil), f.active...), f.queue...) {
		if r.ID == id {
			return r, nil
		}
	}
	return runs.Run{}, errRunUnknown
}
func (f *fakeHost) Tail(context.Context, runs.Run, int) ([]string, error) { return f.log, nil }
func (f *fakeHost) Start(_ context.Context, req runs.Request) (runHandle, error) {
	f.started = append(f.started, req)
	done := make(chan struct{})
	close(done)
	return fakeHandle{runs.Run{Project: req.Project, Recipe: req.Recipe, State: runs.Queued}, done}, nil
}
func (f *fakeHost) Refresh() tea.Cmd {
	f.refreshed++
	return func() tea.Msg { return sourceReadMsg{} }
}
func (f *fakeHost) CancelRun(id string) tea.Cmd {
	f.cancelled = append(f.cancelled, id)
	return func() tea.Msg { return hostActionMsg{} }
}

// fakeHandle is a run that has already ended.
type fakeHandle struct {
	run  runs.Run
	done chan struct{}
}

func (h fakeHandle) Run() runs.Run           { return h.run }
func (fakeHandle) Cancel()                   {}
func (h fakeHandle) Done() <-chan struct{}   { return h.done }
func (h fakeHandle) Wait() (runs.Run, error) { return h.run, nil }

// withHosts gives the model two registered hosts, one that answers and one that does not, and a fake source for
// the first. It returns the fake and runs every command the model returns, so no test waits for a clock.
func withHosts(t *testing.T, m *model) *fakeHost {
	t.Helper()
	for _, h := range [][2]string{{"build1", "127.0.0.1:7001"}, {"build2", "127.0.0.1:7002"}} {
		if _, err := m.store.AddHost(context.Background(), h[0], h[1]); err != nil {
			t.Fatal(err)
		}
	}
	fake := &fakeHost{
		active: []runs.Run{{ID: "r1", Project: "shop", Recipe: "check", Runner: "just", State: runs.Running, Started: time.Now().Add(-time.Minute)}},
		queue: []runs.Run{{ID: "r1", Project: "shop", Recipe: "check", State: runs.Running, Started: time.Now()},
			{ID: "r2", Project: "blog", Recipe: "build", State: runs.Queued, Position: 1, Started: time.Now()}},
		log: []string{"compiling shop", "tests pass"},
	}
	m.probe = func(_ context.Context, h core.Host) hostStatus {
		if h.Name == "build2" {
			return hostStatus{checked: true, err: "the qargus service is not reachable at the socket"}
		}
		return hostStatus{checked: true, reachable: true, version: "9.9.9", running: 1, waiting: 1}
	}
	m.connect = func(core.Host) testSource { return fake }
	m.hosts.service.ops = &fakeService{status: daemon.Status{Installed: true, Running: true, PID: 4242, Version: "9.9.9", Linger: true}}
	m.reloadHosts()
	return fake
}

// settle runs the commands a model returns and gives their messages back to it, the way the program would.
func settle(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			settle(m, c)
		}
	case nil:
	default:
		_, next := m.Update(msg)
		settle(m, next)
	}
}

func screen(m *model) string { return ansi.Strip(m.view) }

func TestHostsAreaShowsLocalAndHostsAndAnUnreachableOne(t *testing.T) {
	m := newTestModel(t)
	withHosts(t, m)
	calls := 0
	probe := m.probe
	m.probe = func(ctx context.Context, h core.Host) hostStatus { calls++; return probe(ctx, h) }
	press(m, "H")
	cmd := m.probeHosts()
	if calls != 0 {
		t.Fatal("the interface probed a host before the command ran: a host that hangs would block it")
	}
	settle(m, cmd)
	if calls != 2 {
		t.Fatalf("%d probes, want 2", calls)
	}
	out := screen(m)
	for _, want := range []string{"Local", "this device", "build1", "reachable", "9.9.9", "build2", "not reachable"} {
		if !strings.Contains(out, want) {
			t.Fatalf("no %q on:\n%s", want, out)
		}
	}
}

func TestChoosingAHostShowsAndServesItsRuns(t *testing.T) {
	m := newTestModel(t)
	fake := withHosts(t, m)
	press(m, "H")
	press(m, "down")
	settle(m, m.probeHosts())
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
	if m.host != "build1" || m.area != areaTests {
		t.Fatalf("host %q, area %q", m.host, m.area)
	}
	if fake.refreshed == 0 {
		t.Fatal("the source was not read after the choice")
	}
	out := screen(m)
	for _, want := range []string{"Source:   build1", "shop", "check", "blog", "waiting, place 1", "Running tests: 1", "Waiting: 1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("no %q on:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Budget") || strings.Contains(out, "Earlier runs") {
		t.Fatalf("the screen shows what the host does not carry:\n%s", out)
	}
	enter(m)
	if out = screen(m); !strings.Contains(out, "tests pass") {
		t.Fatalf("no log on:\n%s", out)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "w") // the budget is not the host's to change
	if m.projects.dialog != nil {
		t.Fatal("a budget dialog opened on a host")
	}

}

func TestStartingAndCancellingOnAHost(t *testing.T) {
	m := newTestModel(t)
	fake := withHosts(t, m)
	press(m, "H")
	press(m, "down")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
	press(m, "g")
	typeText(m, "shop")
	enter(m)
	if m.projects.dialog == nil {
		t.Fatal("the dialog closed on an incomplete answer")
	}
	typeText(m, " e2e")
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
	if len(fake.started) != 1 || fake.started[0].Project != "shop" || fake.started[0].Recipe != "e2e" {
		t.Fatalf("started %+v", fake.started)
	}

	press(m, "x")
	if m.projects.dialog == nil {
		t.Fatal("no dialog to cancel the marked run")
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	settle(m, cmd)
	if len(fake.cancelled) != 1 || fake.cancelled[0] != "r1" {
		t.Fatalf("cancelled %v", fake.cancelled)
	}
}

func TestLocalStaysTheDefaultAndCanBeChosenAgain(t *testing.T) {
	m := newTestModel(t)
	withHosts(t, m)
	if m.host != "" {
		t.Fatalf("host %q at the start", m.host)
	}
	press(m, "H")
	press(m, "down")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
	press(m, "H")
	press(m, "up")
	enter(m)
	if _, ok := m.source.(localSource); !ok || m.host != "" || m.area != areaTests {
		t.Fatalf("source %T, host %q, area %q", m.source, m.host, m.area)
	}
}

func TestHostsAreAddedAndRemovedInTheInterface(t *testing.T) {
	m := newTestModel(t)
	m.probe = func(context.Context, core.Host) hostStatus { return hostStatus{checked: true} }
	press(m, "H")
	press(m, "n")
	typeText(m, "build1")
	enter(m)
	if m.projects.dialog == nil {
		t.Fatal("the dialog closed on a name without an address")
	}
	typeText(m, " http://example.org:80")
	enter(m)
	if m.projects.dialog == nil || !strings.Contains(screen(m), "loopback") {
		t.Fatalf("a foreign address was not refused in the dialog:\n%s", screen(m))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "n")
	typeText(m, "build1 127.0.0.1:7001")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	settle(m, cmd)
	if hosts, _ := m.store.Hosts(context.Background()); len(hosts) != 1 || hosts[0].Name != "build1" {
		t.Fatalf("hosts %+v", hosts)
	}
	if out := screen(m); !strings.Contains(out, "build1") {
		t.Fatalf("the host is not listed:\n%s", out)
	}

	press(m, "down")
	press(m, "d")
	m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if hosts, _ := m.store.Hosts(context.Background()); len(hosts) != 0 {
		t.Fatalf("hosts %+v after the removal", hosts)
	}
	if strings.Contains(screen(m), "build1") {
		t.Fatalf("the removed host is still listed:\n%s", screen(m))
	}
}

func TestNoHostsLeavesTheAreasAsTheyWere(t *testing.T) {
	m := newTestModel(t)
	if len(m.areas) != 3 {
		t.Fatalf("%d areas without hosts", len(m.areas))
	}
	press(m, "H")
	if m.area != areaHosts || len(m.areas) != 4 {
		t.Fatalf("area %q, %d areas", m.area, len(m.areas))
	}
	press(m, "1")
	if len(m.areas) != 3 {
		t.Fatalf("%d areas after leaving the empty area Hosts", len(m.areas))
	}
}

func TestGoldenHosts(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		withHosts(t, m)
		act(m, "H")
		settle(m, m.probeHosts())
		checkGolden(t, "hosts."+lang.code+".golden", m)
		press(m, "down")
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		settle(m, cmd)
		v := m.tests
		v.now = epoch
		for i := range v.runs {
			v.runs[i].Started = epoch.Add(-time.Duration(i+1) * time.Minute)
		}
		m.fillTests()
		m.refresh()
		checkGolden(t, "hosts-tests."+lang.code+".golden", m)
	}
}

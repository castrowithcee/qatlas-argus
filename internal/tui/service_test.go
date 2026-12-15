package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// fakeService is an invented service of this device that notes what the interface asks of it.
type fakeService struct {
	status daemon.Status
	err    error
	did    []string
}

func (f *fakeService) Status(context.Context) (daemon.Status, error) { return f.status, nil }
func (f *fakeService) do(what string) error                          { f.did = append(f.did, what); return f.err }
func (f *fakeService) Install(context.Context) error                 { return f.do("install") }
func (f *fakeService) Start(context.Context) error                   { return f.do("start") }
func (f *fakeService) Stop(context.Context) error                    { return f.do("stop") }
func (f *fakeService) Restart(context.Context) error                 { return f.do("restart") }
func (f *fakeService) Remove(context.Context) error                  { return f.do("remove") }

// serviceModel is the area Hosts with the service in the state st.
func serviceModel(t *testing.T, st daemon.Status) (*model, *fakeService) {
	t.Helper()
	m := newTestModel(t)
	f := &fakeService{status: st}
	m.hosts.service.ops = f
	openArea(m, areaHosts)
	return m, f
}

// act presses the key and runs the commands it starts.
func act(m *model, key string) {
	_, cmd := m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
	settle(m, cmd)
}

func wantScreen(t *testing.T, m *model, want ...string) {
	t.Helper()
	out := screen(m)
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Fatalf("no %q on:\n%s", w, out)
		}
	}
}

func TestServiceStateIsShownAtThisDevice(t *testing.T) {
	m, _ := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 4242, Version: "9.9.9", Tests: 2})
	wantScreen(t, m, "set up, running, process 4242, version 9.9.9, tests: 2", daemon.LingerCommand)
	m, _ = serviceModel(t, daemon.Status{ByHand: true, Version: "9.9.9", Linger: true})
	wantScreen(t, m, "not set up, started by hand with qargus serve, version 9.9.9", "Linger:   on")
}

func TestServiceShowsThatItRestartsAfterItsTests(t *testing.T) {
	m, _ := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 42, Version: "9.9.9", Tests: 1, Restarting: true, Linger: true})
	wantScreen(t, m, "tests: 1", "restarts as soon as its tests are done")
}

func TestALongPathLeavesTheHostsInSight(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true})
	if strings.Contains(screen(m), "Path:") {
		t.Fatalf("a path out of nothing:\n%s", screen(m))
	}
	withHosts(t, m)
	m.hosts.service.ops = f
	f.status.Path = strings.Repeat("/opt/some/tools/bin:", 60) + "/last"
	settle(m, m.readService())
	wantScreen(t, m, "Local", "build2", "Path:     /opt/some/tools/bin:/opt", "in full with qargus service status", "q quit")
	f.status.Path = "/first:/last"
	settle(m, m.readService())
	wantScreen(t, m, "Path:     /first:/last")
}

func TestServiceActionsFollowTheState(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{})
	act(m, "D")
	act(m, "g") // not offered: there is nothing to start
	act(m, "n")
	f.status.Installed = true
	settle(m, m.readService())
	act(m, "D")
	act(m, "g")
	f.status.Running = true
	settle(m, m.readService())
	act(m, "D")
	act(m, "G")
	act(m, "D")
	act(m, "x")
	act(m, "D")
	act(m, "d")
	if want := []string{"install", "start", "restart", "stop", "remove"}; !slices.Equal(f.did, want) {
		t.Fatalf("did %v, want %v", f.did, want)
	}
}

func TestServiceAsksBeforeItCancelsTests(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 1})
	f.status.Tests = 2 // since the last read
	for key, did := range map[string]string{"G": "restart", "x": "stop", "d": "remove"} {
		f.did = nil
		act(m, "D")
		act(m, key)
		wantScreen(t, m, "tests of the service: 2")
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if len(f.did) != 0 {
			t.Fatalf("did %v without a yes", f.did)
		}
		act(m, "D")
		act(m, key)
		act(m, "y")
		if !slices.Equal(f.did, []string{did}) {
			t.Fatalf("did %v, want %s", f.did, did)
		}
	}
}

func TestServiceFailureShowsAsMessage(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true})
	f.err = errors.New("a service started by hand runs")
	act(m, "D")
	act(m, "g")
	wantScreen(t, m, "a service started by hand runs")
}

func TestNoServiceActionsWhereItIsNotSupportedOrOnAHost(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaHosts)
	wantScreen(t, m, "not supported on this system yet")
	act(m, "D")
	if m.projects.dialog != nil || strings.Contains(screen(m), "D service") {
		t.Fatalf("actions are offered without a service:\n%s", screen(m))
	}
	m = newTestModel(t)
	withHosts(t, m)
	openArea(m, areaHosts)
	press(m, "down")
	act(m, "D")
	if m.projects.dialog != nil {
		t.Fatal("a registered host offers the service of this device")
	}
}

func TestGoldenService(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.hosts.service.ops = &fakeService{status: daemon.Status{Installed: true, Running: true, PID: 4242, Version: "9.9.9", Tests: 2,
			Path: "/home/example/.local/bin:/home/example/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin"}}
		openArea(m, areaHosts)
		checkGolden(t, "service."+lang.code+".golden", m)
		m.hosts.service.ops.(*fakeService).status.Restarting = true
		settle(m, m.readService())
		checkGolden(t, "service-restarting."+lang.code+".golden", m)
		m.hosts.service.ops.(*fakeService).status.Restarting = false
		settle(m, m.readService())
		act(m, "D")
		checkGolden(t, "service-actions."+lang.code+".golden", m)
		act(m, "x")
		checkGolden(t, "service-cancel."+lang.code+".golden", m)
	}
}

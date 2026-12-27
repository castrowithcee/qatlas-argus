package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// fakeService is an invented service of this device that notes what the interface asks of it.
type fakeService struct {
	status daemon.Status
	err    error
	// unread is the failure of reading the state.
	unread    error
	lingerErr error
	did       []string
}

func (f *fakeService) Status(context.Context) (daemon.Status, error) { return f.status, f.unread }
func (f *fakeService) do(what string) error                          { f.did = append(f.did, what); return f.err }
func (f *fakeService) Install(context.Context) error                 { return f.do("install") }
func (f *fakeService) Start(context.Context) error                   { return f.do("start") }
func (f *fakeService) Stop(context.Context) error                    { return f.do("stop") }
func (f *fakeService) Restart(context.Context) error                 { return f.do("restart") }
func (f *fakeService) Remove(context.Context) error                  { return f.do("remove") }
func (f *fakeService) EnableLinger(context.Context) error {
	f.did = append(f.did, "linger")
	return f.lingerErr
}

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
	_, cmd := m.Update(keyOf(kit.Action{DefaultKeys: []string{key}}))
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
	wantScreen(t, m, "Local", "build2", "Path:     /opt/some/tools/bin:/opt", "in full with qargus service status")
	if len(strings.Split(screen(m), "\n")) != testHeight {
		t.Fatalf("the path does not fit the screen:\n%s", screen(m))
	}
	f.status.Path = "/first:/last"
	settle(m, m.readService())
	wantScreen(t, m, "Path:     /first:/last")
}

// serviceKeys are the keys of the steps, with what the overview says about each.
var serviceKeys = []struct{ key, did, hint, explain string }{
	{"s", "start", "start", "Starts the service"},
	{"S", "stop", "stop", "Stops the service"},
	{"ctrl+r", "restart", "restart", "Restarts the service"},
	{"u", "install", "set up", "Sets up the service"},
	{"d", "remove", "remove", "Removes the service"},
}

func TestEachStateOfTheServiceOffersItsStepsAndNoOther(t *testing.T) {
	for _, c := range []struct {
		name   string
		status daemon.Status
		unread error
		want   []string
	}{
		{"not set up", daemon.Status{}, nil, []string{"install"}},
		{"by hand", daemon.Status{ByHand: true}, nil, []string{"install"}},
		{"stopped", daemon.Status{Installed: true}, nil, []string{"start", "install", "remove"}},
		{"running", daemon.Status{Installed: true, Running: true, PID: 1}, nil, []string{"stop", "restart", "install", "remove"}},
		{"running, not set up", daemon.Status{Running: true, PID: 1}, nil, []string{"stop", "restart", "install", "remove"}},
		{"unreadable", daemon.Status{}, errors.New("no bus"), []string{"install"}},
	} {
		for _, k := range serviceKeys {
			st := c.status
			st.Linger = true // what setting up offers besides has a test of its own
			m, f := serviceModel(t, st)
			f.unread = c.unread
			settle(m, m.readService())
			m.Update(tea.WindowSizeMsg{Width: 200, Height: 40})
			wants := slices.Contains(c.want, k.did)
			if got := slices.Contains(barButtons(m), k.hint); got != wants {
				t.Errorf("%s: %q in the bar %v, want %v: %q", c.name, k.hint, got, wants, barButtons(m))
			}
			press(m, "k")
			if got := contains(screen(m), k.explain); got != wants {
				t.Errorf("%s: %q in the overview %v, want %v:\n%s", c.name, k.explain, got, wants, screen(m))
			}
			press(m, "k")
			act(m, k.key)
			if asks := m.projects.dialog != nil; asks != (wants && (k.did == "install" || k.did == "remove")) {
				t.Errorf("%s: %q asks %v", c.name, k.key, asks)
			} else if asks {
				if len(f.did) != 0 {
					t.Errorf("%s: %q did %v before a yes", c.name, k.key, f.did)
				}
				act(m, "y")
			}
			if wants && !slices.Equal(f.did, []string{k.did}) || !wants && len(f.did) != 0 || m.projects.dialog != nil {
				t.Errorf("%s: %q did %v, possible %v", c.name, k.key, f.did, wants)
			}
		}
	}
}

func TestServiceAsksOnceBeforeItCancelsTests(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 1})
	f.status.Tests = 2 // since the last read
	for key, did := range map[string]string{"ctrl+r": "restart", "S": "stop", "d": "remove"} {
		f.did = nil
		act(m, key)
		wantScreen(t, m, "tests of the service: 2")
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if len(f.did) != 0 {
			t.Fatalf("did %v without a yes", f.did)
		}
		act(m, key)
		act(m, "y")
		if !slices.Equal(f.did, []string{did}) || m.projects.dialog != nil {
			t.Fatalf("did %v, want %s; another question %v", f.did, did, m.projects.dialog != nil)
		}
	}
}

func TestAStepUnderWayHoldsTheNextOne(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true})
	_, first := m.Update(keyOf(kit.Action{DefaultKeys: []string{"s"}}))
	settle(m, m.readService()) // a read that ends meanwhile does not free the keys
	act(m, "s")
	if len(f.did) != 0 {
		t.Fatalf("did %v while a step is under way", f.did)
	}
	settle(m, first)
	if !slices.Equal(f.did, []string{"start"}) || m.hosts.service.acting {
		t.Fatalf("did %v, under way %v", f.did, m.hosts.service.acting)
	}
}

func TestServiceFailureShowsAsMessage(t *testing.T) {
	m, f := serviceModel(t, daemon.Status{Installed: true})
	f.err = errors.New("a service started by hand runs")
	act(m, "s")
	wantScreen(t, m, "a service started by hand runs")
}

func TestNoServiceActionsWhereItIsNotSupportedOrOnAHost(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaHosts)
	wantScreen(t, m, "not supported on this system yet")
	for _, k := range serviceKeys {
		act(m, k.key)
		if m.projects.dialog != nil || slices.Contains(barButtons(m), k.hint) {
			t.Fatalf("%q acts without a service:\n%s", k.key, screen(m))
		}
	}
	for _, st := range []daemon.Status{{Installed: true}, {Installed: true, Running: true, PID: 1}} {
		m = newTestModel(t)
		withHosts(t, m)
		f := &fakeService{status: st}
		m.hosts.service.ops = f
		openArea(m, areaHosts)
		press(m, "down")
		for _, k := range serviceKeys {
			act(m, k.key)
			if k.key == "d" {
				wantScreen(t, m, "Remove the host \"build1\"")
				m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			}
			if m.projects.dialog != nil || len(f.did) != 0 {
				t.Fatalf("%q on a registered host did %v:\n%s", k.key, f.did, screen(m))
			}
		}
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
		act(m, "S")
		checkGolden(t, "service-cancel."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		act(m, "u")
		checkGolden(t, "service-setup."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		m.hosts.service.ops.(*fakeService).status = daemon.Status{Installed: true, Linger: true}
		settle(m, m.readService())
		checkGolden(t, "service-stopped."+lang.code+".golden", m)
		act(m, "d")
		checkGolden(t, "service-remove."+lang.code+".golden", m)
	}
}

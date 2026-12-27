package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// headerLine is the header without the room at its end.
func headerLine(m *model) string {
	return strings.TrimRight(strings.Split(screen(m), "\n")[0], " ")
}

func TestHeaderCountsTheFailuresOnEveryPage(t *testing.T) {
	m := newTestModel(t)
	shop := addDir(t, m, "shop", nil)
	now := time.Now()
	bare := headerLine(m)
	if bare != "◆ qargus" {
		t.Fatalf("header %q without anything to say", bare)
	}
	insertEnded(t, m, "f1", shop.ID, "check", runs.Failed, now.Add(-2*time.Hour))
	insertEnded(t, m, "f2", shop.ID, "e2e", runs.Failed, now.Add(-time.Hour))
	m.Update(testsTickMsg{})
	for range m.areas {
		if h := headerLine(m); !contains(h, "2 failed") {
			t.Errorf("header %q on %s", h, m.page())
		}
		pressKey(m, tea.KeyRight)
	}
	insertEnded(t, m, "p1", shop.ID, "check", runs.Passed, now)
	m.Update(testsTickMsg{})
	if h := headerLine(m); !contains(h, "1 failed") {
		t.Errorf("header %q after one recipe passed", h)
	}
	insertEnded(t, m, "p2", shop.ID, "e2e", runs.Passed, now)
	m.Update(testsTickMsg{})
	if h := headerLine(m); h != bare {
		t.Errorf("header %q after both recipes passed", h)
	}
}

func TestHeaderCountsTheFailuresFromTheStart(t *testing.T) {
	m := newTestModel(t)
	shop := addDir(t, m, "shop", nil)
	insertEnded(t, m, "f1", shop.ID, "check", runs.Failed, time.Now())
	m.prefs.Start = string(areaProjects)
	if err := uiprefs.Save(uiprefs.Path(m.dir), m.prefs, m.schema); err != nil {
		t.Fatal(err)
	}
	if again := reopen(t, m.dir); again.area != areaProjects || !contains(headerLine(again), "1 failed") {
		t.Errorf("area %q, header %q", again.area, headerLine(again))
	}
}

func TestAClickOnAMarkOfTheHeaderOpensItsPlace(t *testing.T) {
	onHost := func(name string) func(*model) {
		return func(m *model) {
			m.useSource(name, m.connect(m.hosts.hosts[0]))
			m.hosts.status[name] = hostStatus{checked: true, running: 1, waiting: 1}
		}
	}
	inLog := func(m *model) { m.tests.log = &logView{} }
	unread := func(m *model) { m.tests.err = "locked" }
	tests := func(m *model) string { return fmt.Sprint(m.page(), " log:", m.tests.log != nil) }
	row := func(m *model) string { return m.page() + " " + markedIn(m) }
	for _, c := range []struct {
		name, mark string
		with       func(*model)
		place      func(*model) string
		want       string
	}{
		{"host", "host: build2", onHost("build2"), row, "hosts host:build2"},
		{"running", "1 running", inLog, tests, "tests/runs log:false"},
		{"waiting", "1 waiting", inLog, tests, "tests/runs log:false"},
		{"failed", "2 failed", nil, func(m *model) string { return m.page() + " " + m.dash.key }, ""},
		{"host not readable", "source not readable", onHost("build2"), row, "hosts host:build2"},
		{"this device not readable", "source not readable", unread, row, "hosts local"},
	} {
		for _, dirty := range []bool{false, true} {
			t.Run(fmt.Sprint(c.name, " unsaved ", dirty), func(t *testing.T) {
				m := fullDash(t)
				m.Update(tea.WindowSizeMsg{Width: 120, Height: testHeight})
				want := c.want
				if c.name == "failed" {
					want = "overview " + m.failedRows()[0].key
				}
				m.setArea(areaProjects)
				m.Update(testsTickMsg{})
				if dirty {
					unsaved(t, m)
				}
				if c.with != nil {
					c.with(m)
				}
				m.refresh()
				from := m.page()
				clickMark(t, m, c.mark)
				if dirty {
					if m.leaving == nil || m.page() != from || !m.formDirty() {
						t.Fatalf("the click does not ask first: page %q", m.page())
					}
					act(m, "y")
				}
				if got := c.place(m); got != want {
					t.Errorf("the click leads to %q, want %q:\n%s", got, want, screen(m))
				}
			})
		}
	}
}

func TestAClickOnTheFailuresShowsTheFirstOneInASmallTerminal(t *testing.T) {
	m := fullDash(t)
	m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	pressKey(m, tea.KeyEnd)
	clickMark(t, m, "2 failed")
	if !contains(screen(m), "> shop › new") {
		t.Errorf("the first failure is not marked:\n%s", screen(m))
	}
}

func TestHeaderKeepsTheFailuresWhenTheRoomRunsShort(t *testing.T) {
	for _, width := range []int{minWidth, 60, testWidth} {
		m := fullDash(t)
		m.host = strings.Repeat("build", 5)
		m.hosts.status[m.host] = hostStatus{checked: true, running: 10, waiting: 10}
		m.Update(tea.WindowSizeMsg{Width: width, Height: testHeight})
		if h := headerLine(m); !contains(h, "2 failed") {
			t.Errorf("%d cells: header %q", width, h)
		}
	}
}

func TestGoldenHeaderFailed(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newStartModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.upd.updater = offlineUpdater(t, "v0.1.0")
		inventDash(t, m)
		m.area = areaProjects
		m.refresh()
		checkGolden(t, "header-failed."+lang.code+".golden", m)
		m.host = "build1"
		m.hosts.status["build1"] = hostStatus{checked: true, running: 1, waiting: 1}
		m.refresh()
		checkGolden(t, "header-full."+lang.code+".golden", m)
		m.Update(tea.WindowSizeMsg{Width: 120, Height: testHeight})
		checkGolden(t, "header-full-wide."+lang.code+".golden", m)
	}
}

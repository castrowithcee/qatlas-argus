package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
)

// started runs what Init starts and waits for the end of the self-check.
func started(t *testing.T, m *model) <-chan tea.Msg {
	t.Helper()
	batch, ok := m.Init()().(tea.BatchMsg)
	if !ok {
		t.Fatal("Init starts no batch")
	}
	out := make(chan tea.Msg, 1)
	for _, cmd := range batch {
		if cmd == nil {
			continue
		}
		go func() {
			if msg, ok := cmd().(selfCheckedMsg); ok {
				out <- msg
			}
		}()
	}
	return out
}

func TestTheHeaderWarnsOfProblemsFromTheStartAndAClickOpensTheChecks(t *testing.T) {
	m := checksModel(t)
	m.setArea(areaProjects)
	m.refresh()
	if strings.Contains(headerLine(m), "device problems") {
		t.Fatalf("a warning before any check: %q", headerLine(m))
	}
	m.Update(within(t, "the self-check", started(t, m)))
	problems, _ := m.self.state()
	mark := "device problems: "
	if problems == 0 || !strings.Contains(headerLine(m), mark) {
		t.Fatalf("%d problems, header %q", problems, headerLine(m))
	}
	// The findings are those of this device, whatever the source in use.
	m.useSource("build1", m.connect(m.hosts.hosts[0]))
	m.refresh()
	settle(m, clickMark(t, m, mark))
	if m.area != areaHosts || !m.doctorShown() || !strings.Contains(screen(m), "just is not on the search path") {
		t.Fatalf("area %q:\n%s", m.area, screen(m))
	}
	if id, _ := m.hosts.list.Selected(); id != localItem {
		t.Errorf("row %q is marked, not this device", id)
	}
	for _, got := range m.headerMarks() {
		if got.Action == doctorview.ActionOpen {
			t.Error("the mark still leads to the open view")
		}
	}
	// A new run of the view that finds nothing takes the warning away.
	found := m.doctorHost.LookPath
	m.doctorHost.LookPath = func(name string) (string, error) {
		if name == "just" {
			return name, nil
		}
		return found(name)
	}
	m.doctorHost.UserManager = func() bool { return true }
	m.doctorHost.Installed = func(context.Context) (bool, error) { return true, nil }
	m.hosts.doctor = nil
	openChecks(t, m)
	m.refresh()
	if now, _ := m.self.state(); now != 0 || strings.Contains(headerLine(m), "device problems") {
		t.Fatalf("%d problems after the next check:\n%s", now, screen(m))
	}
}

func TestAHangingSelfCheckDoesNotHoldTheInterface(t *testing.T) {
	m := newTestModel(t)
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	m.doctorHost.Free = func(string) (uint64, error) {
		<-release
		return 1 << 40, nil
	}
	ended := started(t, m)
	press(m, "?")
	if helpOf(m) == nil {
		t.Fatal("no help while the check runs")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if _, quit := cmd().(tea.QuitMsg); !quit {
		t.Fatal("q does not quit while the check runs")
	}
	pass(m, selfCheckEvery)
	if m.selfCheckDue() != nil {
		t.Fatal("a second check beside the first")
	}
	if err := m.close(); err != nil {
		t.Fatal(err)
	}
	within(t, "the end of the self-check after closing", ended)
}

func TestTheSelfCheckRunsAgainOnlyAfterItsTime(t *testing.T) {
	m := newTestModel(t)
	if m.selfCheckDue() != nil {
		t.Fatal("a check is due before the interface started one")
	}
	m.runSelfCheck()() // the run of the start
	if m.selfCheckDue() != nil {
		t.Fatal("due at once")
	}
	pass(m, selfCheckEvery)
	if m.selfCheckDue() == nil {
		t.Fatal("not due after its time")
	}
}

func TestAnOlderRunThatEndsLaterKeepsTheNewerResult(t *testing.T) {
	s := newSelfCheck()
	older, newer := s.begin(), s.begin()
	s.end(newer, nil, nil, nil)
	s.end(older, nil, []kit.Finding{{Severity: kit.SeverityError}}, nil)
	if n, busy := s.state(); n != 0 || busy {
		t.Fatalf("%d problems, busy %v", n, busy)
	}
	s.end(s.begin(), nil, []kit.Finding{{Severity: kit.SeverityWarning}, {Severity: kit.SeverityInfo}, {Severity: kit.SeverityUnchecked}, {Severity: kit.SeverityOK}}, nil)
	s.end(s.begin(), nil, nil, errors.New("cut"))
	if n, _ := s.state(); n != 1 {
		t.Fatalf("%d problems, want only the warning, kept after a failed run", n)
	}
}

func TestARunOfOneCheckReplacesThatCheckAlone(t *testing.T) {
	problem := func(check string) kit.Finding { return kit.Finding{Check: check, Severity: kit.SeverityError} }
	s := newSelfCheck()
	s.end(s.begin(), nil, []kit.Finding{problem("git"), problem("linger"), problem("linger")}, nil)
	older := s.begin()
	s.end(s.begin(), []string{"linger"}, nil, nil)
	if n, _ := s.state(); n != 1 {
		t.Fatalf("%d problems, want the one of git", n)
	}
	s.end(older, nil, []kit.Finding{problem("git"), problem("linger")}, nil)
	if n, _ := s.state(); n != 1 {
		t.Fatalf("%d problems, an older run brought the repaired one back", n)
	}
}

func TestTheOutputOfTheNewVersionStaysInTheMessages(t *testing.T) {
	m := newTestModel(t)
	m.upd.updater = offlineUpdater(t, "v0.1.0")
	m.updateInstalled(updateInstalledMsg{version: "v0.1.1", notes: "The self-check found problems\n"})
	got := m.inbox.Entries()
	if len(got) != 1 || got[0].Details != "The self-check found problems" {
		t.Fatalf("messages %+v", got)
	}
}

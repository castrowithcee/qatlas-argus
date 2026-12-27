package tui

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

var errRefused = errors.New("tests run no command that changes the machine")

// refusingProvision is what localProvision is in every test.
func refusingProvision(ask func() bool) provision.Runner {
	refuse := func(context.Context, []string) error { return errRefused }
	return provision.Runner{Ask: ask, Change: refuse,
		Query: func(context.Context, []string) ([]byte, error) { return nil, errRefused }}
}

// fakeProvision notes each command with whether it had the terminal, and runs none.
func fakeProvision(t *testing.T, did *[]string, change func(argv []string) error) {
	t.Helper()
	old := localProvision
	t.Cleanup(func() { localProvision = old })
	localProvision = func(ask func() bool) provision.Runner {
		return provision.Runner{Ask: ask,
			Query: func(context.Context, []string) ([]byte, error) { return []byte("just"), nil },
			Change: func(_ context.Context, argv []string) error {
				line := strings.Join(argv, " ")
				if ask() {
					line = "terminal: " + line
				}
				*did = append(*did, line)
				return change(argv)
			}}
	}
}

// gitMissing is a device whose package manager can install git, which a repair then finds.
func gitMissing(m *model, installed *bool) {
	host := inventedDevice()
	look := host.LookPath
	host.LookPath = func(name string) (string, error) {
		if name == "git" && !*installed {
			return "", errors.New("not found")
		}
		return look(name)
	}
	m.doctorHost = host
}

func markFinding(t *testing.T, m *model, subject string) {
	t.Helper()
	for range 40 {
		if f, ok := m.hosts.doctor.Selected(); ok && f.Subject == subject {
			return
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	t.Fatalf("no finding %q:\n%s", subject, screen(m))
}

func repairModel(t *testing.T, installed *bool, terminal func(func() error) error) *model {
	t.Helper()
	m := checksModel(t)
	gitMissing(m, installed)
	m.terminal = terminal
	openChecks(t, m)
	markFinding(t, m, "git")
	return m
}

func TestARepairRunsOnlyAfterAYesAndGivesSudoTheTerminal(t *testing.T) {
	var did []string
	installed := false
	fakeProvision(t, &did, func(argv []string) error {
		installed = installed || slices.Contains(argv, "install")
		return nil
	})
	m := repairModel(t, &installed, func(run func() error) error { return run() })
	before, _ := m.self.state()
	act(m, "F")
	if !m.windows.Active() || len(did) != 0 {
		t.Fatalf("no question, or it did %v:\n%s", did, screen(m))
	}
	act(m, "n")
	if m.windows.Active() || len(did) != 0 {
		t.Fatalf("no answered, and it did %v", did)
	}
	act(m, "F")
	act(m, "y")
	want := []string{"terminal: sudo apt-get update", "terminal: sudo apt-get install -y git"}
	if !slices.Equal(did, want) {
		t.Fatalf("did %q, want %q", did, want)
	}
	// The run after the repair has one check only, and the header keeps the problems of the others.
	if after, _ := m.self.state(); after != before-1 || after == 0 {
		t.Fatalf("problems %d before the repair, %d after", before, after)
	}
}

func TestWithoutATerminalSudoNeverAsksAndTheCommandIsNamed(t *testing.T) {
	var did []string
	installed := false
	fakeProvision(t, &did, func([]string) error { return errors.New("a password is required") })
	m := repairModel(t, &installed, nil)
	act(m, "F")
	act(m, "y")
	if len(did) == 0 || !strings.HasPrefix(did[0], "sudo -n ") {
		t.Fatalf("did %q", did)
	}
	if !strings.Contains(flat(m), "sudo apt-get install -y git") {
		t.Fatalf("no command:\n%s", screen(m))
	}
}

func TestASecondChangeWaitsForNoneToRun(t *testing.T) {
	m := newTestModel(t)
	err := m.change(func() error { return m.change(func() error { t.Fatal("ran beside another"); return nil }) })
	if !errors.Is(err, errChanging) {
		t.Fatalf("got %v", err)
	}
}

func TestSettingUpOffersLingeringAndSetsUpEitherWay(t *testing.T) {
	refused := &provision.Failed{ByHand: "sudo loginctl enable-linger 1000", Err: errors.New("refused")}
	for _, c := range []struct {
		key    string
		err    error
		did    []string
		notice string
	}{
		{"y", nil, []string{"install", "linger"}, ""},
		{"y", refused, []string{"install", "linger"}, refused.ByHand},
		{"n", nil, []string{"install"}, daemon.LingerCommand},
	} {
		m, f := serviceModel(t, daemon.Status{})
		f.lingerErr = c.err
		settle(m, m.readService())
		act(m, "u")
		act(m, c.key)
		got := m.toast.Text
		if !slices.Equal(f.did, c.did) || (c.notice == "") != (got == "") || !strings.Contains(got, c.notice) {
			t.Errorf("%s with %v: did %v, notice %q", c.key, c.err, f.did, got)
		}
	}
	m, f := serviceModel(t, daemon.Status{Linger: true})
	settle(m, m.readService())
	act(m, "u")
	act(m, "n")
	act(m, "y")
	if !slices.Equal(f.did, []string{"install"}) {
		t.Errorf("with lingering on: did %v", f.did)
	}
}

// The step runs in the event loop of a real program, which goes on afterwards.
func TestHandingOverRunsTheStepInTheProgramAndComesBack(t *testing.T) {
	m := newTestModel(t)
	program := tea.NewProgram(m, tea.WithInput(strings.NewReader("")), tea.WithOutput(io.Discard))
	ended := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		_, err := program.Run()
		close(ended)
		finished <- err
	}()
	run := handOver(program.Send, ended)
	results := make(chan error, 2)
	go func() {
		results <- run(func() error { return errRefused })
		results <- run(func() error { return nil })
		program.Quit()
	}()
	for _, want := range []error{errRefused, nil} {
		if err := receive(t, results); !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
	if err := receive(t, finished); err != nil {
		t.Fatal(err)
	}
	if err := run(func() error { t.Error("ran after the program"); return nil }); err == nil {
		t.Error("no failure after the program")
	}
}

func receive(t *testing.T, ch <-chan error) (err error) {
	t.Helper()
	testwait.Until(t, 10*time.Second, "the program", func() bool {
		select {
		case err = <-ch:
			return true
		default:
			return false
		}
	})
	return err
}

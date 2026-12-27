package tui

import (
	"context"
	"errors"
	"io"

	tea "charm.land/bubbletea/v2"

	checks "github.com/castrowithcee/qatlas-kit/doctor"
	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"

	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
)

// localProvision runs what installs a program or turns on lingering; tests replace it, so that none changes the
// machine of the person who runs them.
var localProvision = provision.Local

// provisionRunner hands the terminal to sudo alone, which asks for the password there. Without a terminal to hand
// over nothing waits for one.
func (m *model) provisionRunner() provision.Runner {
	handOver := m.terminal
	quiet := localProvision(func() bool { return false })
	asking := localProvision(func() bool { return true })
	r := quiet
	r.Ask = func() bool { return handOver != nil }
	r.Change = func(ctx context.Context, argv []string) error {
		if handOver == nil || argv[0] != "sudo" {
			return quiet.Change(ctx, argv)
		}
		return handOver(func() error { return asking.Change(ctx, argv) })
	}
	return r
}

// change runs do unless another change of this machine is under way, as two would fight over the package manager
// and the terminal. Closing the interface waits for it.
func (m *model) change(do func() error) error {
	if !m.changing.TryLock() {
		return errChanging
	}
	defer m.changing.Unlock()
	return do()
}

var errChanging = errors.New("another change of this machine is under way")

// repair is the executor of the view of the findings.
func (m *model) repair(busy string) func(context.Context, checks.Finding) error {
	return func(ctx context.Context, f checks.Finding) error {
		err := m.change(func() error { return f.Repair.Run(ctx) })
		if errors.Is(err, errChanging) {
			return errors.New(busy)
		}
		return err
	}
}

// asked opens the question of a repair over the page, where the view asks one now.
func (m *model) asked(v *doctorview.View, cmd tea.Cmd) tea.Cmd {
	v.OpenQuestion(m.windows, nil)
	return cmd
}

// terminalMsg asks the event loop to run a step with the terminal: it stops drawing and reading until the step is
// done. The step takes the files of this process itself.
type terminalMsg struct {
	run  func() error
	done chan error
}

func (t terminalMsg) Run() error        { return t.run() }
func (terminalMsg) SetStdin(io.Reader)  {}
func (terminalMsg) SetStdout(io.Writer) {}
func (terminalMsg) SetStderr(io.Writer) {}

func (t terminalMsg) exec() tea.Cmd {
	return tea.Exec(t, func(err error) tea.Msg {
		t.done <- err
		return nil
	})
}

// handOver runs a step with the terminal of the running program. It may not be called in the event loop. ended
// closes when the program is over, which then runs no step anymore.
func handOver(send func(tea.Msg), ended <-chan struct{}) func(func() error) error {
	return func(run func() error) error {
		done := make(chan error, 1)
		send(terminalMsg{run, done})
		select {
		case err := <-done:
			return err
		case <-ended:
			return errors.New("qargus is closing")
		}
	}
}

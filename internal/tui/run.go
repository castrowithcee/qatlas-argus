package tui

import (
	"errors"
	"io"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// Run opens the interface on out and returns when the person quits. The caller makes sure input and output
// are a terminal.
func Run(out io.Writer, environ []string) error {
	dir, err := core.DataDir()
	if err != nil {
		return err
	}
	m, err := newModel(dir, kit.DetectColorProfile(out, environ), kit.DetectCharsetMode(environ))
	if err != nil {
		return err
	}
	// A system without the service leaves it out of the interface.
	if d, err := daemon.New(daemon.Host{}); err == nil {
		m.hosts.service.ops = d
	}
	filter := kit.NewInputFilter(nil)
	program := tea.NewProgram(m, tea.WithFilter(filter.Filter), tea.WithOutput(out), tea.WithEnvironment(environ))
	filter.Attach(program.Send)
	_, err = program.Run()
	return errors.Join(err, m.close())
}

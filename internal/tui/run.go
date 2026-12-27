package tui

import (
	"errors"
	"io"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

// Run opens the interface on out and returns when the person quits. The caller makes sure input and output
// are a terminal. updater looks for releases and installs one; nil leaves the interface without an update.
func Run(out io.Writer, environ []string, updater *upgrade.Updater) error {
	dir, err := core.DataDir()
	if err != nil {
		return err
	}
	m, err := newModel(dir, kit.DetectColorProfile(out, environ), kit.DetectCharsetMode(environ))
	if err != nil {
		return err
	}
	m.upd.updater = updater
	filter := kit.NewInputFilter(nil)
	program := tea.NewProgram(m, tea.WithFilter(filter.Filter), tea.WithOutput(out), tea.WithEnvironment(environ))
	filter.Attach(program.Send)
	m.terminal = handOver(program.Send, m.self.ctx.Done())
	// A system without the service leaves it out of the interface.
	if d, err := daemon.New(daemon.Host{Runner: m.provisionRunner()}); err == nil {
		m.hosts.service.ops = d
	}
	_, err = program.Run()
	return errors.Join(err, m.close())
}

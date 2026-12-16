package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// newWindows is the stack the dialogs stand on. It opens the help and the action overview over a dialog, which
// keeps its state below them.
func newWindows(m *model) (*kit.WindowStack, error) {
	return kit.NewWindowStack(kit.WindowStackSpec{
		ForceQuit: actForceQuit, OnForceQuit: func() tea.Cmd { return tea.Quit },
		Back: actBack, Help: actHelp, NewHelp: m.newHelp,
		Overview: overviewActions(), OverviewCloseOutside: true,
	}, m.keys, m.text)
}

// openDialog opens a dialog on top of the screen. The answers clear or replace m.projects.dialog, and the window
// of the dialog closes with that.
func (m *model) openDialog(spec kit.DialogSpec, removing string) {
	d, err := kit.NewDialog(spec, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.projects.dialog, m.projects.removing, m.upd.dialog = d, removing, noUpdateDialog
	m.windows.Open(d, func(answer kit.ActionID) (tea.Cmd, bool) {
		cmd := m.dialogAnswer(answer)
		return cmd, m.projects.dialog != d
	})
}

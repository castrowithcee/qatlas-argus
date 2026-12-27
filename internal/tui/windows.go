package tui

import (
	"fmt"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// dialogID names a dialog for its help.
type dialogID string

const (
	dialogAddProject    dialogID = "project.add"
	dialogRemoveProject dialogID = "project.remove"
	dialogStartTest     dialogID = "test.start"
	dialogCancelTest    dialogID = "test.cancel"
	dialogExcept        dialogID = "limit.except"
	dialogUnexcept      dialogID = "limit.unexcept"
	dialogFreeze        dialogID = "limit.freeze"
	dialogAddHost       dialogID = "host.add"
	dialogRemoveHost    dialogID = "host.remove"
	dialogStartOnHost   dialogID = "host.start"
	dialogCancelOnHost  dialogID = "host.cancel"
	dialogSetupService  dialogID = "service.setup"
	dialogCancelService dialogID = "service.cancel"
	dialogRemoveService dialogID = "service.remove"
	dialogLeaveForm     dialogID = "form.leave"
	dialogAskUpdate     dialogID = "update.ask"
	dialogUpdateDone    dialogID = "update.done"
	dialogVaultForm     dialogID = "vault.form"
	dialogVaultRecovery dialogID = "vault.recovery"
	dialogVaultLock     dialogID = "vault.lock"
	dialogRemoveAccess  dialogID = "access.remove"
)

// dialogs are all dialogs; openDialog opens no other, so each has its help and stands in the tests.
var dialogs = []dialogID{dialogAddProject, dialogRemoveProject, dialogStartTest, dialogCancelTest, dialogExcept, dialogUnexcept,
	dialogFreeze, dialogAddHost, dialogRemoveHost, dialogStartOnHost, dialogCancelOnHost, dialogSetupService, dialogCancelService,
	dialogRemoveService, dialogLeaveForm, dialogAskUpdate, dialogUpdateDone, dialogRemoveAccess, dialogVaultForm, dialogVaultRecovery, dialogVaultLock}

// screen is the screen ID of the dialog.
func (id dialogID) screen() string { return "dialog/" + string(id) }

// newWindows is the stack the dialogs and the command line stand on. It opens the help and the action overview over
// them, and they keep their state below.
func newWindows(m *model) (*kit.WindowStack, error) {
	return kit.NewWindowStack(kit.WindowStackSpec{
		ForceQuit: actForceQuit, OnForceQuit: func() tea.Cmd { return tea.Quit },
		Back: actBack, Help: actHelp, NewHelp: m.newHelp,
		Overview: overviewActions(), OverviewCloseOutside: true,
	}, m.keys, m.text)
}

// openDialog opens a dialog on top of the screen. The answers clear or replace m.projects.dialog, and the window
// of the dialog closes with that.
func (m *model) openDialog(id dialogID, spec kit.DialogSpec, removing string) {
	if !slices.Contains(dialogs, id) {
		m.fail(fmt.Errorf("the dialog %q is not in the list of dialogs", id))
		return
	}
	spec.Now = func() time.Time { return m.now() }
	d, err := kit.NewDialog(spec, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.projects.dialog, m.projects.removing, m.upd.dialog = d, removing, noUpdateDialog
	m.windows.Open(d, func(answer kit.ActionID) (tea.Cmd, bool) {
		cmd := m.dialogAnswer(answer)
		return cmd, m.projects.dialog != d
	}).Screen(id.screen())
}

package tui

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/selfupdate"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

const (
	// updateEvery is the least time between two checks of the background; updateTimeout bounds one check.
	updateEvery   = 24 * time.Hour
	updateTimeout = 10 * time.Second
)

// The dialogs of the update; the one open is noted in updateView.dialog.
const (
	noUpdateDialog = iota
	askUpdateDialog
	doneUpdateDialog
)

// updateView is what the interface knows about releases. newModel gives it no updater, so nothing asks a release
// server unless the caller of Run passes one; tests pass an updater that talks to a local fake.
type updateView struct {
	updater *upgrade.Updater
	// ctx ends when the interface closes; it stops a check or a download, never the replacing of the files.
	ctx    context.Context
	cancel context.CancelFunc
	// work counts the installations under way; closing waits for them.
	work    sync.WaitGroup
	timeout time.Duration
	// latest is the newer stable release found, empty while there is none; last is when the last background
	// check began.
	latest string
	last   time.Time
	// checking is a check of the background, asking one the person started, installing an installation.
	checking, asking, installing bool
	// target is what the open question offers.
	target selfupdate.Target
	// done is what the installation of this session meant for the service; the program restarts to use it.
	done        *upgrade.Outcome
	doneVersion string
	dialog      int
}

type (
	updateTickMsg    struct{}
	updateCheckedMsg struct {
		byPerson bool
		res      selfupdate.Result
		target   selfupdate.Target
		cons     selfupdate.Consequences
		err      error
	}
	updateInstalledMsg struct {
		version string
		out     upgrade.Outcome
		err     error
		// notes is what the step after the installation printed: its transitions and what the new version found.
		notes string
	}
)

func newUpdateView() updateView {
	ctx, cancel := context.WithCancel(context.Background())
	return updateView{ctx: ctx, cancel: cancel, timeout: updateTimeout}
}

// closeUpdate stops what only needs the network and waits for an installation, which must not end half way.
func (m *model) closeUpdate() {
	m.upd.cancel()
	m.upd.work.Wait()
}

// updateWanted tells whether the interface may ask for releases: it has an updater, is a release and the
// setting is on.
func (m *model) updateWanted() bool {
	u := &m.upd
	return u.updater != nil && !u.updater.Development() && m.prefs.ReleaseCheck
}

// updateStart is the check at the start and the tick of the next ones.
func (m *model) updateStart() tea.Cmd {
	if m.upd.updater == nil || m.upd.updater.Development() {
		return nil
	}
	return tea.Batch(m.updateBackground(), tea.Tick(updateEvery, func(time.Time) tea.Msg { return updateTickMsg{} }))
}

// updateBackground starts a check when one is wanted and the last began 24 hours ago or there was none.
func (m *model) updateBackground() tea.Cmd {
	u := &m.upd
	if !m.updateWanted() || u.checking || u.installing || u.done != nil || (!u.last.IsZero() && time.Since(u.last) < updateEvery) {
		return nil
	}
	u.checking, u.last = true, time.Now()
	return u.checkCmd(false)
}

// checkCmd looks for a release outside the event loop and within the time limit. A check the person asked for
// also selects the release and reads what installing it does.
func (u *updateView) checkCmd(byPerson bool) tea.Cmd {
	updater, ctx, limit := u.updater, u.ctx, u.timeout
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, limit)
		defer cancel()
		msg := updateCheckedMsg{byPerson: byPerson}
		msg.res, msg.err = updater.Check(ctx)
		if msg.err == nil && msg.res.UpdateAvailable && byPerson {
			if msg.target, msg.err = updater.Target(ctx, msg.res.Latest); msg.err == nil {
				msg.cons = updater.Consequences(msg.target)
			}
		}
		return msg
	}
}

// updateMsg takes the messages of the update.
func (m *model) updateMsg(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case updateTickMsg:
		return m.updateStart()
	case updateCheckedMsg:
		m.updateChecked(msg)
	case updateInstalledMsg:
		m.updateInstalled(msg)
	default:
		return m.vaultMsg(msg)
	}
	return nil
}

// updateChecked keeps what a check found. A check of the background stays silent about a failure; one the person
// asked for names it. What arrives after the setting went off is dropped.
func (m *model) updateChecked(msg updateCheckedMsg) {
	u := &m.upd
	if msg.byPerson {
		u.asking = false
		m.hush()
	} else {
		u.checking = false
	}
	if !m.updateWanted() {
		return
	}
	switch {
	case msg.err != nil:
		if msg.byPerson {
			m.say(kit.MessageError, m.text.Lookup(textUpdateCheckFailed, msg.err.Error()))
		}
	case !msg.res.UpdateAvailable:
		u.latest = ""
		if msg.byPerson {
			m.say(kit.MessageResult, m.text.Lookup(textUpdateCurrent, u.updater.Version()))
		}
	default:
		u.latest = msg.res.Latest
		if msg.byPerson && m.projects.dialog == nil {
			u.target = msg.target
			m.askUpdate(msg.cons)
		}
	}
}

// updateReason says why the action Update does nothing now; empty where it does something.
func (m *model) updateReason() string {
	u := &m.upd
	var id kit.TextID
	switch {
	case u.done != nil:
		return ""
	case u.updater == nil:
		id = textUpdateNone
	case u.updater.Development():
		id = textUpdateDevelopment
	case u.installing:
		id = textUpdateBusy
	case !m.prefs.ReleaseCheck:
		id = textUpdateOff
	case u.asking:
		id = textUpdateChecking
	default:
		return ""
	}
	return m.text.Lookup(id)
}

// updateAction is the key, the click on the mark and the command: it names why it does nothing, shows the end of
// an installation again, or looks for a release and asks.
func (m *model) updateAction() tea.Cmd {
	u := &m.upd
	if reason := m.updateReason(); reason != "" {
		m.say(kit.MessageWarning, reason)
		return nil
	}
	if u.done != nil {
		m.doneUpdate()
		return nil
	}
	u.asking = true
	m.say(kit.MessageStatus, m.text.Lookup(textUpdateChecking))
	m.toast.Duration = u.timeout // the answer takes its place
	return u.checkCmd(true)
}

// testRunning reports whether a test of this interface runs, which quitting cancels.
func (m *model) testRunning() bool { return m.test != nil && m.test.handle != nil }

// askUpdate asks whether to install the release in updateView.target.
func (m *model) askUpdate(c selfupdate.Consequences) {
	t := m.text
	var cons []string
	if c.Older {
		cons = append(cons, t.Lookup(textUpdateOlder))
	}
	if c.Prerelease {
		cons = append(cons, t.Lookup(textUpdatePre))
	}
	if c.RenamesRunning {
		cons = append(cons, t.Lookup(textUpdateRenames))
	}
	if c.OtherProcesses > 0 {
		cons = append(cons, t.Lookup(textUpdateOthers, c.OtherProcesses))
	}
	cons = append(cons, t.Lookup(textUpdateService))
	if m.testRunning() {
		cons = append(cons, t.Lookup(textUpdateTest))
	}
	m.openDialog(dialogAskUpdate, kit.DialogSpec{
		Title: textUpdateTitle, Question: t.Lookup(textUpdateAsk, m.upd.updater.Version(), c.Version),
		Consequence: strings.Join(cons, " "),
		Answers:     []kit.Answer{{Action: actConfirm, Label: textAnswerUpdate}, {Action: actBack, Label: textAnswerCancel}},
		Default:     actBack, CloseOutside: actBack, OpenedBy: actUpdate, Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	m.upd.dialog = askUpdateDialog
}

// installUpdate installs the release of the question in the background; the interface stays usable meanwhile.
func (m *model) installUpdate() tea.Cmd {
	u := &m.upd
	u.installing = true
	u.work.Add(1)
	updater, ctx, target := u.updater, u.ctx, u.target
	m.say(kit.MessageStatus, m.text.Lookup(textUpdateInstalling, target.Version))
	// It starts here and not in the command: a command that the program drops as it quits would never end the wait.
	ended := make(chan tea.Msg, 1)
	go func() {
		defer u.work.Done()
		var notes bytes.Buffer
		out, err := updater.Install(ctx, target, &notes)
		ended <- updateInstalledMsg{version: target.Version, out: out, err: err, notes: notes.String()}
	}()
	return func() tea.Msg { return <-ended }
}

// updateInstalled shows the end of the installation. A dialog that is open stays; the mark in the header then
// says that a restart is due, and the action shows the end again.
func (m *model) updateInstalled(msg updateInstalledMsg) {
	u := &m.upd
	u.installing = false
	m.hush()
	if msg.err != nil {
		m.say(kit.MessageError, m.text.Lookup(textUpdateFailed, msg.err.Error()))
		return
	}
	u.done, u.doneVersion, u.latest = &msg.out, msg.version, ""
	if notes := strings.TrimSpace(msg.notes); notes != "" {
		// This program runs on, so only the messages can show them.
		_ = m.inbox.Put(kit.InboxEntry{ID: "update.notes", Kind: kit.MessageStatus,
			Title: m.text.Lookup(textUpdateNotes), Details: notes, Time: m.now()})
	}
	if m.projects.dialog != nil {
		m.say(kit.MessageResult, m.text.Lookup(textUpdateInstalled, msg.version))
		return
	}
	m.doneUpdate()
}

// doneUpdate says that the program is installed, what that means for the service, and offers to quit.
func (m *model) doneUpdate() {
	t, u := m.text, &m.upd
	cons := []string{t.Lookup(textUpdateRestart)}
	switch o := u.done; {
	case o.Service == upgrade.ServiceNotAsked:
		cons = append(cons, t.Lookup(textUpdateServiceFailed, o.ServiceErr.Error()))
	case o.Service == daemon.UpdateRestarts:
		cons = append(cons, t.Lookup(textUpdateServiceRestarts))
	case o.Service == daemon.UpdateByHand:
		cons = append(cons, t.Lookup(textUpdateServiceByHand))
	default:
		cons = append(cons, t.Lookup(textUpdateServiceNone))
	}
	cons = append(cons, m.vaultUpdateNotes(*u.done)...)
	if u.done.TransitionErr != nil {
		cons = append(cons, t.Lookup(textUpdateTransitions, u.done.TransitionErr.Error(), upgrade.MigrateCommand))
	}
	if m.testRunning() {
		cons = append(cons, t.Lookup(textUpdateTest))
	}
	m.openDialog(dialogUpdateDone, kit.DialogSpec{
		Title: textUpdateTitle, Question: t.Lookup(textUpdateDone, u.doneVersion), Consequence: strings.Join(cons, " "),
		Answers: []kit.Answer{{Action: actConfirm, Label: textAnswerQuit}, {Action: actBack, Label: textAnswerClose}},
		Default: actBack, CloseOutside: actBack, Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	u.dialog = doneUpdateDialog
}

// updateAnswer acts on the answer to a dialog of the update. Quitting goes the way of the key, so it asks about
// unsaved changes first.
func (m *model) updateAnswer(answer kit.ActionID) tea.Cmd {
	u := &m.upd
	kind := u.dialog
	if answer != actConfirm && answer != actBack {
		return nil
	}
	m.projects.dialog, u.dialog = nil, noUpdateDialog
	switch {
	case answer == actConfirm && kind == askUpdateDialog:
		return m.installUpdate()
	case answer == actConfirm:
		return m.run(actQuit)
	}
	return nil
}

// updateStateMarks is the mark of the installation under way or of the restart that is due, which is clickable.
func (m *model) updateStateMarks() []kit.StatusMark {
	u, t := &m.upd, m.text
	switch {
	case u.installing:
		return []kit.StatusMark{{Kind: kit.StatusBusy, Text: t.Lookup(textHeaderUpdating, u.target.Version), Rank: kit.MarkBeforeNormal}}
	case u.done != nil:
		return []kit.StatusMark{{Kind: kit.StatusWarn, Text: t.Lookup(textHeaderRestart), Rank: kit.MarkBeforeNormal, Action: actUpdate}}
	}
	return nil
}

// vaultUpdateNotes say what the update meant for an open vault.
func (m *model) vaultUpdateNotes(o upgrade.Outcome) []string {
	var notes []string
	if o.VaultAffected() {
		id := map[vault.UpdateOutcome]kit.TextID{vault.UpdateKept: textUpdateVaultKept, vault.UpdateReopens: textUpdateVaultReopens,
			vault.UpdateLocked: textUpdateVaultLocked}[o.Vault]
		notes = append(notes, m.text.Lookup(id))
	}
	if o.VaultErr != nil {
		notes = append(notes, m.text.Lookup(textUpdateVaultFailed, o.VaultErr.Error()))
	}
	return notes
}

package tui

import (
	"context"
	"errors"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// userService is the service of this device, as package daemon offers it; tests replace it.
type userService interface {
	Status(ctx context.Context) (daemon.Status, error)
	Install(ctx context.Context) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Restart(ctx context.Context) error
	Remove(ctx context.Context) error
	EnableLinger(ctx context.Context) error
}

// serviceView is what the row of this device shows of its service. ops is nil where the system has none.
type serviceView struct {
	ops     userService
	checked bool
	// busy is set while a read is under way, acting while an action is; only one of each runs at a time.
	busy, acting bool
	// offered says that the open question of setting up offers to turn on lingering.
	offered bool
	status  daemon.Status
	err     error
}

// serviceMsg ends a read or an action. acted tells them apart. ask is the action that waits for a yes.
type serviceMsg struct {
	status daemon.Status
	err    error
	acted  bool
	ask    kit.ActionID
	// failed is the failure of the action; err is that of the read after it.
	failed error
	// lingerBy is the command a person runs where setting up left lingering off.
	lingerBy string
}

// readService reads the state of the service in the background.
func (m *model) readService() tea.Cmd { return m.serviceAct("", false, nil) }

// serviceAct does the action in the background and reads the state after it. Unless sure, an action that needs a
// yes only comes back with the question: removing always, stopping and restarting where they would cancel tests.
// linger runs after an action that worked and returns the command that stays to be run; nil where none follows.
func (m *model) serviceAct(action kit.ActionID, sure bool, linger func(context.Context) string) tea.Cmd {
	v := &m.hosts.service
	if v.ops == nil || v.acting || v.busy && action == "" {
		return nil
	}
	if action == "" {
		v.busy = true
	} else {
		v.acting = true
	}
	ops := v.ops
	do := serviceStep(ops, action)
	asks := !sure && (action == actServiceStop || action == actServiceRestart || action == actServiceRemove)
	return func() tea.Msg {
		ctx := context.Background()
		msg := serviceMsg{acted: action != ""}
		if asks {
			msg.status, msg.err = ops.Status(ctx)
			if msg.err != nil || msg.status.Tests > 0 || action == actServiceRemove {
				msg.ask = action
				return msg
			}
		}
		msg.take(ctx, do, linger)
		msg.status, msg.err = ops.Status(ctx)
		return msg
	}
}

// serviceStep is what an action does; nil for a read.
func serviceStep(ops userService, action kit.ActionID) func(context.Context) error {
	return map[kit.ActionID]func(context.Context) error{actServiceSetup: ops.Install, actServiceStart: ops.Start,
		actServiceStop: ops.Stop, actServiceRestart: ops.Restart, actServiceRemove: ops.Remove}[action]
}

// take does the action, and what follows it where it worked.
func (msg *serviceMsg) take(ctx context.Context, do func(context.Context) error, linger func(context.Context) string) {
	if do != nil {
		msg.failed = do(ctx)
	}
	if linger != nil && msg.failed == nil {
		msg.lingerBy = linger(ctx)
	}
}

// serviceDone shows what a read or an action found.
func (m *model) serviceDone(msg serviceMsg) {
	v := &m.hosts.service
	if msg.acted {
		v.acting = false
	} else {
		v.busy = false
	}
	v.checked, v.status, v.err = true, msg.status, msg.err
	if msg.lingerBy != "" {
		m.warn(m.text.Lookup(textServiceLingerStays, msg.lingerBy))
	}
	switch {
	case msg.failed != nil:
		m.fail(msg.failed)
	case msg.ask != "" && msg.err != nil:
		m.fail(msg.err)
	case msg.ask != "" && m.projects.dialog == nil:
		m.askService(msg.ask)
	}
}

// serviceKey does a step of the service from its row, where the state allows it. Setting up asks first.
func (m *model) serviceKey(step kit.ActionID) tea.Cmd {
	if m.area != areaHosts || !m.onLocalRow() || m.doctorShown() || m.projects.dialog != nil || m.serviceReason(step) != "" {
		return nil
	}
	if step == actServiceSetup {
		m.askService(step)
		return nil
	}
	return m.serviceAct(step, false, nil)
}

// askService asks before a step of the service: one question, which names the tests the step would cancel.
func (m *model) askService(step kit.ActionID) {
	text := m.text.Lookup
	spec := kit.DialogSpec{Title: textServiceTitle, Default: actBack, Danger: actConfirm, CloseOutside: actBack,
		Keys: kit.DialogKeys{Enter: actEnter}}
	label := map[kit.ActionID]kit.TextID{actServiceStop: textServiceStop, actServiceRestart: textServiceRestart,
		actServiceSetup: textServiceInstall, actServiceRemove: textAnswerRemove}[step]
	id, no := dialogRemoveService, textAnswerCancel
	switch tests := m.hosts.service.status.Tests; {
	case step == actServiceSetup:
		id = dialogSetupService
		spec.Question, spec.Consequence, spec.Danger = text(textServiceSetupQuestion), text(textServiceConsequence), ""
	case tests > 0:
		id = dialogCancelService
		spec.Question, spec.Consequence, no = text(textServiceCancelQuestion, tests), text(textServiceCancelConsequence), textAnswerKeep
	default:
		spec.Question, spec.Consequence = text(textServiceRemoveQuestion), text(textServiceRemoveConsequence)
	}
	spec.Answers = []kit.Answer{{Action: actConfirm, Label: label}, {Action: actBack, Label: no}}
	v := &m.hosts.service
	v.offered = step == actServiceSetup && v.checked && v.err == nil && !v.status.Linger
	if v.offered {
		spec.Consequence += " " + text(textServiceLingerOffer)
		spec.Answers = []kit.Answer{{Action: actConfirm, Label: textServiceInstallLinger},
			{Action: actNo, Label: textServiceInstallOnly}, {Action: actBack, Label: no}}
	}
	// Removing has no key of its own: the key that removes a row asks for it.
	if spec.OpenedBy = step; step == actServiceRemove {
		spec.OpenedBy = actRemove
	}
	m.openDialog(id, spec, string(step))
	m.projects.hostDialog = serviceDialog
}

// serviceAnswer acts on the answer to the question of a step of the service.
func (m *model) serviceAnswer(answer kit.ActionID) tea.Cmd {
	pv, offered := m.projects, m.hosts.service.offered
	if answer != actConfirm && answer != actBack && (answer != actNo || !offered) {
		return nil
	}
	pv.dialog, pv.hostDialog = nil, noHostDialog
	if answer == actBack {
		return nil
	}
	var linger func(context.Context) string
	if offered {
		linger = m.lingerAfterSetup(answer == actConfirm)
	}
	return m.serviceAct(kit.ActionID(pv.removing), true, linger)
}

// lingerAfterSetup turns on lingering where the person asked for it and returns the command where it stays off.
func (m *model) lingerAfterSetup(wanted bool) func(context.Context) string {
	ops := m.hosts.service.ops
	return func(ctx context.Context) string {
		if !wanted {
			return daemon.LingerCommand
		}
		err := m.change(func() error { return ops.EnableLinger(ctx) })
		var failed *provision.Failed
		switch {
		case err == nil:
			return ""
		case errors.As(err, &failed):
			return failed.ByHand
		}
		return daemon.LingerCommand
	}
}

// serviceLines is the state of the service of this device: what the command line shows, in words.
func (m *model) serviceLines() []string {
	v, text := &m.hosts.service, m.text.Lookup
	switch {
	case v.ops == nil:
		return []string{text(textServiceState, text(textServiceUnsupported))}
	case v.err != nil:
		return []string{text(textServiceState, v.err.Error())}
	case !v.checked:
		return []string{text(textServiceState, text(textHostChecking))}
	}
	st := v.status
	words := []string{text(textServiceNotInstalled)}
	if st.Installed {
		words[0] = text(textServiceInstalled)
	}
	switch {
	case st.Running:
		words = append(words, text(textServiceRunning), text(textServiceProcess, strconv.Itoa(st.PID)))
	case st.ByHand:
		words = append(words, text(textServiceByHand))
	default:
		words = append(words, text(textServiceStopped))
	}
	if st.Version != "" {
		words = append(words, text(textServiceVersion, st.Version))
	}
	if st.Tests > 0 {
		words = append(words, text(textServiceTests, strconv.Itoa(st.Tests)))
	}
	lines := []string{text(textServiceState, strings.Join(words, ", "))}
	if st.Restarting {
		lines = append(lines, text(textServiceRestarting))
	}
	linger := text(textServiceLingerOn)
	if !st.Linger {
		linger = text(textServiceLingerOff, daemon.LingerCommand)
	}
	return append(lines, linger)
}

// servicePathLines is the search path the service was set up with, over at most rows lines that break between
// its directories.
func (m *model) servicePathLines(width, rows int) []string {
	path := m.hosts.service.status.Path
	if path == "" || m.hosts.service.err != nil || rows < 1 {
		return nil
	}
	indent := strings.Repeat(" ", cells(m.text.Lookup(textServicePath, "")))
	// Wrap breaks at spaces only.
	lines := kit.Wrap(strings.ReplaceAll(path, ":", ": "), max(width-len(indent), 1))
	if len(lines) > rows {
		lines = append(lines[:rows-1:rows-1], m.text.Lookup(textServicePathMore))
	}
	for i, l := range lines {
		l = strings.ReplaceAll(l, ": ", ":")
		if i == 0 {
			lines[i] = m.text.Lookup(textServicePath, l)
		} else {
			lines[i] = indent + l
		}
	}
	return lines
}

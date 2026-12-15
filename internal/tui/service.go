package tui

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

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
}

// serviceView is what the row of this device shows of its service. ops is nil where the system has none.
type serviceView struct {
	ops     userService
	checked bool
	// busy is set while a read or an action is under way; only one runs at a time.
	busy   bool
	status daemon.Status
	err    error
}

// serviceMsg ends a read or an action. ask is the action that waits for a yes, as it would cancel tests.
type serviceMsg struct {
	status daemon.Status
	err    error
	ask    kit.ActionID
	// failed is the failure of the action; err is that of the read after it.
	failed error
}

// readService reads the state of the service in the background.
func (m *model) readService() tea.Cmd { return m.serviceAct("", false) }

// serviceAct does the action in the background and reads the state after it. Unless sure, an action that would
// cancel tests of the service only comes back with the question.
func (m *model) serviceAct(action kit.ActionID, sure bool) tea.Cmd {
	v := &m.hosts.service
	if v.ops == nil || v.busy {
		return nil
	}
	v.busy = true
	ops := v.ops
	do := map[kit.ActionID]func(context.Context) error{actAdd: ops.Install, actStart: ops.Start, actCancel: ops.Stop,
		actRestart: ops.Restart, actRemove: ops.Remove}[action]
	asks := !sure && (action == actCancel || action == actRestart || action == actRemove)
	return func() tea.Msg {
		ctx := context.Background()
		var msg serviceMsg
		if asks {
			if msg.status, msg.err = ops.Status(ctx); msg.err != nil || msg.status.Tests > 0 {
				msg.ask = action
				return msg
			}
		}
		if do != nil {
			msg.failed = do(ctx)
		}
		msg.status, msg.err = ops.Status(ctx)
		return msg
	}
}

// serviceDone shows what a read or an action found.
func (m *model) serviceDone(msg serviceMsg) {
	v := &m.hosts.service
	v.busy, v.checked, v.status, v.err = false, true, msg.status, msg.err
	switch {
	case msg.failed != nil:
		m.fail(msg.failed)
	case msg.ask != "" && msg.err != nil:
		m.fail(msg.err)
	case msg.ask != "" && m.projects.dialog == nil:
		m.openServiceCancel(msg.ask)
	}
}

// openService offers the actions that fit the state of the service.
func (m *model) openService() {
	v := &m.hosts.service
	if _, isHost := m.markedHost(); m.area != areaHosts || isHost || m.projects.dialog != nil || v.ops == nil || !v.checked {
		return
	}
	var answers []kit.Answer
	st := v.status
	switch {
	case st.Running:
		answers = []kit.Answer{{Action: actRestart, Label: textServiceRestart}, {Action: actCancel, Label: textServiceStop}}
	case st.Installed:
		answers = []kit.Answer{{Action: actStart, Label: textServiceStart}}
	}
	answers = append(answers, kit.Answer{Action: actAdd, Label: textServiceInstall})
	if st.Installed || st.Running {
		answers = append(answers, kit.Answer{Action: actRemove, Label: textAnswerRemove})
	}
	m.askService(answers...)
}

// askService asks which of the answers the service of this device takes.
func (m *model) askService(answers ...kit.Answer) {
	m.openDialog(kit.DialogSpec{
		Title: textServiceTitle, Question: m.serviceLines()[0], Consequence: m.text.Lookup(textServiceConsequence),
		Answers: append(answers, kit.Answer{Action: actBack, Label: textAnswerCancel}),
		Default: actBack, Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	m.projects.hostDialog = serviceDialog
}

// openServiceCancel asks before action cancels the tests of the service.
func (m *model) openServiceCancel(action kit.ActionID) {
	label := map[kit.ActionID]kit.TextID{actCancel: textServiceStop, actRestart: textServiceRestart, actRemove: textAnswerRemove}[action]
	m.openDialog(kit.DialogSpec{
		Title: textServiceTitle, Question: m.text.Lookup(textServiceCancelQuestion, m.hosts.service.status.Tests),
		Consequence: m.text.Lookup(textServiceCancelConsequence),
		Answers:     []kit.Answer{{Action: actConfirm, Label: label}, {Action: actBack, Label: textAnswerKeep}},
		Default:     actBack, Danger: actConfirm, CloseOutside: actBack, Keys: kit.DialogKeys{Enter: actEnter},
	}, string(action))
	m.projects.hostDialog = serviceCancelDialog
}

// serviceAnswer acts on an answer to a dialog of the service.
func (m *model) serviceAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	confirmed := pv.hostDialog == serviceCancelDialog
	if answer == "" || confirmed && answer != actConfirm && answer != actBack {
		return nil
	}
	action := answer
	if confirmed {
		action = kit.ActionID(pv.removing)
	}
	pv.dialog, pv.hostDialog = nil, noHostDialog
	if answer == actBack {
		return nil
	}
	// A read under way must not swallow the action: its end is shown, and the action counts as the one under way.
	m.hosts.service.busy = false
	return m.serviceAct(action, confirmed)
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

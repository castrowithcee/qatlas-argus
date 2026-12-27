package tui

import (
	"context"
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// hostStartedMsg ends the follow of a run the interface started on a host.
type hostStartedMsg struct{ h runHandle }

// onHost is the source of the area Tests when it is on another machine.
func (m *model) onHost() (hostSource, bool) {
	h, ok := m.source.(hostSource)
	return h, ok
}

// openHostStart asks for the project and the recipe to start on the host of the area Tests.
func (m *model) openHostStart() {
	if m.projects.dialog != nil || m.host == "" {
		return
	}
	m.openDialog(dialogStartOnHost, kit.DialogSpec{
		Title: textStartTitle, Question: m.text.Lookup(textHostStartQuestion, m.host), Input: &kit.DialogInput{},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerStart}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter, Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}, "")
	m.projects.hostDialog = hostStartDialog
}

// openHostCancel asks whether to cancel the marked run on a host, if it is not over. Runs of this device cannot be
// cancelled from the list.
func (m *model) openHostCancel() {
	r, ok := m.markedRun()
	if !ok || m.projects.dialog != nil || !m.cancellable(r) {
		return
	}
	m.openDialog(dialogCancelOnHost, kit.DialogSpec{
		Title: textCancelTitle, Question: m.text.Lookup(textCancelQuestion, r.Recipe),
		Consequence: m.text.Lookup(textCancelConsequence),
		Answers:     []kit.Answer{{Action: actConfirm, Label: textAnswerStop}, {Action: actBack, Label: textAnswerKeep}},
		Default:     actBack, Danger: actConfirm, CloseOutside: actBack, OpenedBy: actCancel,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, r.ID)
	m.projects.hostDialog = hostCancelDialog
}

// startOrRepeat starts the marked run of a host again from the list of this device, and asks for a new one on a host.
func (m *model) startOrRepeat() tea.Cmd {
	if r, ok := m.markedRun(); ok && m.hostedRepeatable(r) {
		return m.repeatOnHost(r)
	}
	m.openHostStart()
	return nil
}

// startOnSource starts a run on a host. The run belongs to the service of the host.
func (m *model) startOnSource(src testSource, req runs.Request) tea.Cmd {
	h, err := src.Start(context.Background(), req)
	if err != nil {
		m.fail(err)
		return nil
	}
	m.tests.started = append(m.tests.started, h)
	return tea.Batch(func() tea.Msg { <-h.Done(); return hostStartedMsg{h} }, m.sourceRefresh())
}

// hostRunMsg handles the end of a read, of an action and of a run the interface started on a host, and what the
// service of this device did.
func (m *model) hostRunMsg(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case hostStartedMsg:
		m.tests.started = slices.DeleteFunc(m.tests.started, func(h runHandle) bool { return h == msg.h })
		if _, err := msg.h.Wait(); err != nil {
			m.fail(m.startError(err))
		}
		if k, ok := msg.h.(interface{ HistoryError() error }); ok && k.HistoryError() != nil {
			m.fail(errors.New(m.text.Lookup(textNotKept, k.HistoryError().Error())))
		}
		return m.sourceRefresh()
	case hostActionMsg:
		if msg.err != nil {
			m.fail(msg.err)
		}
		return m.sourceRefresh()
	case serviceMsg:
		m.serviceDone(msg)
	case caughtUpMsg:
		m.caughtUp(msg)
	case offloadPreviewMsg, offloadTryMsg, offloadEndMsg:
		return m.offloadMsg(msg)
	case filesFetchedMsg:
		m.filesFetched(msg)
	case sourceReadMsg:
		if m.area == areaTests {
			m.reloadTests()
		}
	}
	return nil
}

// leaveHostRuns lets the runs the interface started on hosts go on in their services.
func (m *model) leaveHostRuns() {
	for _, h := range m.tests.started {
		if d, ok := h.(detacher); ok {
			d.Detach()
		}
	}
}

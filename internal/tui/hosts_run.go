package tui

import (
	"context"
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

// openHostCancel asks whether to cancel the marked run of the host, if it is not over. The source of this device
// cannot cancel a run.
func (m *model) openHostCancel() {
	r, ok := m.markedRun()
	if _, onHost := m.onHost(); !onHost || !ok || m.projects.dialog != nil || (r.State != runs.Running && r.State != runs.Queued) {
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

// startOnHost starts a run on the host of the area Tests. The run belongs to the service of the host.
func (m *model) startOnHost(req runs.Request) tea.Cmd {
	h, err := m.source.Start(context.Background(), req)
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
		return m.sourceRefresh()
	case hostActionMsg:
		if msg.err != nil {
			m.fail(msg.err)
		}
		return m.sourceRefresh()
	case serviceMsg:
		m.serviceDone(msg)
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

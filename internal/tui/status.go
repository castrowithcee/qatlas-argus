package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// openStatus asks for the status command of the marked project.
func (m *model) openStatus() {
	o, ok := m.marked()
	if !ok || m.test != nil {
		return
	}
	m.openDialog(kit.DialogSpec{
		Title: textStatusTitle, Question: m.text.Lookup(textStatusQuestion, o.Name), Input: &kit.DialogInput{Value: o.StatusCommand},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerSave}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys:    kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}, "")
	m.projects.testDialog = statusDialog
}

// statusAnswer acts on the answer to the dialog of the status command; a refused value stays in the dialog.
func (m *model) statusAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	if answer == actEnter {
		o, _ := m.marked()
		if _, err := m.store.SetStatusCommand(context.Background(), o.Name, pv.dialog.Value()); err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		m.reloadProjects()
	} else if answer != actBack {
		return nil
	}
	pv.dialog, pv.testDialog = nil, noTestDialog
	return nil
}

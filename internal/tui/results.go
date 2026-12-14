package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// maxFailureLines is how many failed tests the screen of a run names.
const maxFailureLines = 5

// resultOf is the result read for an ended run, nil when it has none. It is read once per run and kept.
func (m *model) resultOf(r runs.Run) *results.Result {
	v := m.tests
	if r.State == runs.Running || !m.source.Caps().Results {
		return nil
	}
	if res, ok := v.results[r.ID]; ok {
		return res
	}
	res, err := m.source.Result(context.Background(), r.ID)
	if err != nil {
		return nil
	}
	if v.results == nil {
		v.results = map[string]*results.Result{}
	}
	v.results[r.ID] = res
	return res
}

// resultLines is the count of a run's tests and, with failures, the names of the failed ones. They are data of
// the project: the caller escapes them with the other lines.
func (m *model) resultLines(r runs.Run, failures bool) []string {
	res := m.resultOf(r)
	if res == nil {
		return nil
	}
	lines := []string{m.text.Lookup(textResultCounts, res.Passed, res.Failed, res.Skipped)}
	if !failures {
		return lines
	}
	for i, f := range res.Failures {
		if i == maxFailureLines {
			lines = append(lines, m.text.Lookup(textResultMore, res.Failed-i))
			break
		}
		lines = append(lines, m.text.Lookup(textResultFailed, strings.TrimSpace(f.Suite+" › "+f.Name)))
	}
	return lines
}

// openJUnit asks for the pattern of the JUnit files of the marked project.
func (m *model) openJUnit() {
	o, ok := m.marked()
	if !ok || m.test != nil {
		return
	}
	m.openDialog(kit.DialogSpec{
		Title: textJUnitTitle, Question: m.text.Lookup(textJUnitQuestion, o.Name), Input: &kit.DialogInput{Value: o.JUnit},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerSave}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys:    kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}, "")
	m.projects.testDialog = junitDialog
}

// junitAnswer acts on the answer to the dialog of the pattern; a refused pattern stays in the dialog.
func (m *model) junitAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	if answer == actEnter {
		o, _ := m.marked()
		if _, err := m.store.SetJUnit(context.Background(), o.Name, pv.dialog.Value()); err != nil {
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

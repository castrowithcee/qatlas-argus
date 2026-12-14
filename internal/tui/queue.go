package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// budgetDialog is the dialog that changes the budget; it comes after the dialogs of a test run.
const budgetDialog = cancelDialog + 1

// junitDialog is the dialog that sets the pattern of the JUnit files.
const junitDialog = budgetDialog + 1

// stateText names the state of a run; a queued run names its place.
func (m *model) stateText(r runs.Run) string {
	if r.State == runs.Queued {
		return m.text.Lookup(textStateQueued, r.Position)
	}
	return m.text.Lookup(stateTexts[r.State])
}

func (m *model) limitText(n int, unit string) string {
	if n == 0 {
		return m.text.Lookup(textNoLimit)
	}
	return fmt.Sprintf("%d%s", n, unit)
}

// openBudget asks for a setting and its value.
func (m *model) openBudget() {
	if m.area != areaTests || m.projects.dialog != nil || !m.source.Caps().Budget {
		return
	}
	suggest := func(typed string) []kit.Suggestion {
		var out []kit.Suggestion
		for _, name := range runs.Settings {
			if !strings.Contains(typed, " ") && strings.HasPrefix(name, typed) {
				out = append(out, kit.Suggestion{Text: name})
			}
		}
		return out
	}
	m.openDialog(kit.DialogSpec{
		Title: textBudgetTitle, Question: m.text.Lookup(textBudgetQuestion), Input: &kit.DialogInput{Suggest: suggest},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerChange}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown, Complete: actNext, SuggestUp: actSuggestUp,
			SuggestDown: actSuggestDown},
	}, "")
	m.projects.testDialog = budgetDialog
}

// budgetAnswer acts on the answer to the budget dialog; a refusal stays in the dialog.
func (m *model) budgetAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	if answer == actEnter {
		f := strings.Fields(pv.dialog.Value())
		if len(f) != 2 {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: m.text.Lookup(textBudgetUsage)})
			return nil
		}
		if _, err := m.source.SetBudget(context.Background(), map[string]string{f[0]: f[1]}); err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		m.reloadTests()
	} else if answer != actBack {
		return nil
	}
	pv.dialog, pv.testDialog = nil, noTestDialog
	return nil
}

// whole writes a duration without the zero parts the standard form keeps, 15m for 15m0s.
func whole(d time.Duration) string {
	s := d.Round(time.Second).String()
	if t, ok := strings.CutSuffix(s, "m0s"); ok {
		s = t + "m"
	}
	if t, ok := strings.CutSuffix(s, "h0m"); ok {
		s = t + "h"
	}
	return s
}

// budgetHead names the budget in two lines.
func (m *model) budgetHead() []string {
	b := m.tests.budget
	return []string{
		m.text.Lookup(textBudgetRuns, b.MaxRuns),
		m.text.Lookup(textBudgetLimits, m.limitText(b.CPUPercent, "%"), m.limitText(b.MemoryMB, " MB"), whole(b.Timeout)),
	}
}

var noticeTexts = map[string]kit.TextID{runs.NoticeLimitsUnavailable: textNoticeLimits}

// noticeText names a notice of a run in the language in force; a code the catalog does not know stands for itself.
func (m *model) noticeText(code string) string {
	if id, ok := noticeTexts[code]; ok {
		return m.text.Lookup(id)
	}
	return code
}

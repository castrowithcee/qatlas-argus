package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// areaTests is the ID of the area Tests.
const areaTests kit.AreaID = "tests"

// budgetDialog is the dialog that changes the budget; it comes after the dialogs of a test run.
const budgetDialog = cancelDialog + 1

// now is the clock of the queue, a variable so a test can stop it.
var now = time.Now

// queueView is what the area Tests shows: the budget of the machine and the runs that run or wait under it.
type queueView struct {
	budget runs.BudgetInfo
	list   []runs.Run
}

type queueTickMsg struct{}

// queueTick comes every two seconds, as other qargus processes change the queue without this one.
func queueTick() tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return queueTickMsg{} })
}

// reloadQueue reads the budget and the queue again; a failure shows as a message and keeps what was read before.
func (m *model) reloadQueue() {
	ctx := context.Background()
	b, err := runs.ReadBudget(ctx, m.store)
	if err != nil {
		m.fail(err)
		return
	}
	list, err := runs.Queue(ctx, m.store)
	if err != nil {
		m.fail(err)
		return
	}
	m.queue = queueView{budget: b, list: list}
}

// queueMsg reloads the queue on its tick and arms the next one.
func (m *model) queueMsg() tea.Cmd {
	if m.area == areaTests && m.projects.dialog == nil {
		m.reloadQueue()
	}
	return queueTick()
}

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

// testsWorkspace shows the budget and the queue.
func (m *model) testsWorkspace(room kit.Rect) string {
	b := m.queue.budget
	lines := []string{
		m.text.Lookup(textBudgetRuns, b.MaxRuns),
		m.text.Lookup(textBudgetLimits, m.limitText(b.CPUPercent, "%"), m.limitText(b.MemoryMB, " MB"), whole(b.Timeout)),
		"",
	}
	if len(m.queue.list) == 0 {
		lines = append(lines, m.text.Lookup(textQueueEmpty))
	}
	for _, r := range m.queue.list {
		what := r.Project + " › " + r.Recipe
		if r.State == runs.Queued {
			lines = append(lines, m.text.Lookup(textQueueWaiting, r.Position, what, clock(now().Sub(r.Started))))
		} else {
			lines = append(lines, m.text.Lookup(textQueueRunning, what, clock(now().Sub(r.Started))))
		}
	}
	for i, l := range lines {
		lines[i] = ansi.Truncate(kit.Escape(l), room.Width, "…")
	}
	return strings.Join(lines[:min(len(lines), room.Height)], "\n")
}

// openBudget asks for a setting and its value.
func (m *model) openBudget() {
	if m.area != areaTests || m.projects.dialog != nil {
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
		if _, err := runs.SetBudget(context.Background(), m.store, map[string]string{f[0]: f[1]}); err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		m.reloadQueue()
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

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

// testView is the test run started from the detail of a project; it takes the place of the list until the
// person closes it after the end.
type testView struct {
	// handle is nil once the run has ended.
	handle  *runs.Handle
	run     runs.Run
	elapsed time.Duration
	lines   []string
}

// The dialogs of a test run; noTestDialog is a dialog of the projects.
const (
	noTestDialog = iota
	startDialog
	cancelDialog
)

type testTickMsg struct{}

type testEndedMsg struct{}

func testTick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return testTickMsg{} })
}

// openStart asks for the recipe of the marked project, with its recipes as suggestions.
func (m *model) openStart() {
	o, ok := m.marked()
	if !ok || m.test != nil {
		return
	}
	recipes := m.recipesOf(o).Recipes
	suggest := func(typed string) []kit.Suggestion {
		var out []kit.Suggestion
		for _, r := range recipes {
			if strings.HasPrefix(r.Name, typed) {
				out = append(out, kit.Suggestion{Text: r.Name})
			}
		}
		return out
	}
	m.openDialog(kit.DialogSpec{
		Title: textStartTitle, Question: m.text.Lookup(textStartQuestion, o.Name), Input: &kit.DialogInput{Suggest: suggest},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerStart}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown, Complete: actNext, SuggestUp: actSuggestUp,
			SuggestDown: actSuggestDown},
	}, "")
	m.projects.testDialog = startDialog
}

func (m *model) openCancel() {
	if m.test == nil || m.test.handle == nil {
		return
	}
	m.openDialog(kit.DialogSpec{
		Title: textCancelTitle, Question: m.text.Lookup(textCancelQuestion, m.test.run.Recipe),
		Consequence: m.text.Lookup(textCancelConsequence),
		Answers:     []kit.Answer{{Action: actConfirm, Label: textAnswerStop}, {Action: actBack, Label: textAnswerKeep}},
		Default:     actBack, Danger: actConfirm, CloseOutside: actBack,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	m.projects.testDialog = cancelDialog
}

// testDialogAnswer acts on the answer to a dialog of a test run.
func (m *model) testDialogAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	switch {
	case pv.testDialog == budgetDialog:
		return m.budgetAnswer(answer)
	case answer == actBack:
	case answer == actEnter && pv.testDialog == startDialog:
		o, _ := m.marked()
		h, err := runs.Start(context.Background(), m.store, runs.Request{Project: o.Name, Recipe: pv.dialog.Value()})
		if err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		m.test = &testView{handle: h, run: h.Run()}
		pv.dialog, pv.testDialog = nil, noTestDialog
		return tea.Batch(testTick(), func() tea.Msg { <-h.Done(); return testEndedMsg{} })
	case answer == actConfirm && pv.testDialog == cancelDialog:
		if m.test != nil && m.test.handle != nil {
			m.test.handle.Cancel()
		}
	default:
		return nil
	}
	pv.dialog, pv.testDialog = nil, noTestDialog
	return nil
}

// testMsg handles the tick of a running test and its end.
func (m *model) testMsg(msg tea.Msg) tea.Cmd {
	if m.test == nil {
		return nil
	}
	if _, ended := msg.(testEndedMsg); ended && m.test.handle != nil {
		r, err := m.test.handle.Wait()
		if err != nil {
			m.fail(err)
		}
		m.test.run, m.test.handle = r, nil
	}
	m.readTest()
	if m.test.handle != nil {
		return testTick()
	}
	return nil
}

// readTest reads the time and the end of the log; the screen shows what it read last.
func (m *model) readTest() {
	tv := m.test
	if tv.handle != nil && tv.run.State == runs.Queued {
		tv.run = tv.handle.Run()
		if tv.run.State == runs.Queued {
			tv.run.Position, _ = runs.Position(context.Background(), m.store, tv.run.ID)
		}
	}
	tv.elapsed = tv.run.Duration(time.Now())
	if lines, err := runs.Tail(tv.run.Log, 200); err == nil {
		tv.lines = lines
	}
}

// closeTest leaves an ended test for the list of projects.
func (m *model) closeTest() {
	if m.test != nil && m.test.handle == nil {
		m.test = nil
	}
}

// stopTest cancels a running test and waits for its end, so quitting leaves no process behind.
func (m *model) stopTest() {
	if m.test != nil && m.test.handle != nil {
		m.test.handle.Cancel()
		_, _ = m.test.handle.Wait()
	}
}

func clock(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

var stateTexts = map[runs.State]kit.TextID{
	runs.Running: textStateRunning, runs.Passed: textStatePassed, runs.Failed: textStateFailed,
	runs.Cancelled: textStateCancelled, runs.Lost: textStateLost,
}

// testWorkspace shows the run and the end of its log. The log is output of the project: escape sequences are
// dropped and every other control character is escaped.
func (m *model) testWorkspace(room kit.Rect) string {
	tv := m.test
	r := tv.run
	lines := []string{
		m.text.Lookup(textTestRecipe, r.Project, r.Runner, r.Recipe),
		m.text.Lookup(textTestState, m.stateText(r), clock(tv.elapsed)),
	}
	if r.ExitCode != nil {
		lines = append(lines, m.text.Lookup(textTestExit, *r.ExitCode))
	}
	if r.Reason == runs.ReasonTimeout {
		lines = append(lines, m.text.Lookup(textTestReason, m.text.Lookup(textReasonTimeout)))
	}
	if r.Notice != "" {
		lines = append(lines, m.text.Lookup(textTestNotice, r.Notice))
	}
	lines = append(lines, m.text.Lookup(textTestLog, r.Log), "")
	for i, l := range lines {
		lines[i] = kit.Escape(l)
	}
	log := tv.lines
	if len(log) == 0 {
		log = []string{m.text.Lookup(textTestNoOutput)}
	}
	log = log[max(len(log)-(room.Height-len(lines)), 0):]
	for _, l := range log {
		lines = append(lines, ansi.Truncate(kit.Escape(ansi.Strip(l)), room.Width, "…"))
	}
	return strings.Join(lines, "\n")
}

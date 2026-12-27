package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/output"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// testView is the test run started from the recipes of a project; it takes their place on the page of this
// project until the person closes it after the end. While it runs, every other page stays in reach, and the
// interface starts no second one.
type testView struct {
	// handle is nil once the run has ended.
	handle  runHandle
	run     runs.Run
	elapsed time.Duration
	files   runs.FileList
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
	return tea.Tick(tickInterval, func(time.Time) tea.Msg { return testTickMsg{} })
}

// shownTest is the test the open page shows in the place of the recipes.
func (m *model) shownTest() *testView {
	if m.test == nil || m.tab != tabRecipes || m.area != areaProjects || m.test.run.ProjectID != m.projects.open {
		return nil
	}
	return m.test
}

// testRuns reports whether a test the interface started in the project with the ID has not ended.
func (m *model) testRuns(project string) bool {
	return m.test != nil && m.test.handle != nil && m.test.run.ProjectID == project
}

// startBlocked says why a recipe cannot start now; empty where it can.
func (m *model) startBlocked(rec core.Recipe) string {
	switch {
	case m.host != "":
		// The projects of this area are those of this device, not of the host.
		return m.text.Lookup(textStartOnHost)
	case m.test != nil && m.test.handle != nil:
		return m.text.Lookup(textTestBusy, m.test.run.Recipe, m.test.run.Project)
	case m.hidden(rec):
		return m.text.Lookup(textRecipeHidden)
	}
	return ""
}

// openStart starts the marked recipe, and asks for arguments first where the recipe takes any.
func (m *model) openStart() tea.Cmd {
	rec, ok := m.markedRecipe()
	if !ok || m.zone != kit.ZoneRows || m.shownTest() != nil {
		return nil
	}
	m.hush()
	if why := m.startBlocked(rec); why != "" {
		m.say(kit.MessageWarning, why)
		return nil
	}
	o, _ := m.opened()
	away, err := m.offloaded(o.Name, rec.Name)
	if err != nil {
		m.fail(err)
		return nil
	}
	if away {
		return m.openOffloadStart(o.Name, rec)
	}
	if rec.Params == "" {
		cmd, err := m.startRecipe(rec, nil)
		if err != nil {
			m.fail(err)
		}
		return cmd
	}
	m.openDialog(dialogStartTest, kit.DialogSpec{
		Title: textStartTitle, Question: m.text.Lookup(textStartArgs, rec.Name, rec.Params), Input: &kit.DialogInput{},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerStart}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter, Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}, "")
	m.projects.testDialog, m.offload = startDialog, nil
	return nil
}

// startRecipe starts a recipe of the open project with the arguments.
func (m *model) startRecipe(rec core.Recipe, args []string) (tea.Cmd, error) {
	o, _ := m.opened()
	return m.startLocal(m.source, runs.Request{Project: o.Name, Recipe: rec.Name, Args: args})
}

// startLocal starts req on src, which is this machine, unless a test of the interface runs here already.
func (m *model) startLocal(src testSource, req runs.Request) (tea.Cmd, error) {
	if m.test != nil && m.test.handle != nil {
		return nil, errors.New(m.text.Lookup(textTestBusy, m.test.run.Recipe, m.test.run.Project))
	}
	h, err := src.Start(context.Background(), req)
	if err != nil {
		return nil, m.startError(err)
	}
	m.test = &testView{handle: h, run: h.Run()}
	return tea.Batch(testTick(), func() tea.Msg { <-h.Done(); return testEndedMsg{} }), nil
}

// startError puts the refusal of a locked vault, of this device or of a host, into words with what to do.
func (m *model) startError(err error) error {
	var perr *protocol.Error
	if errors.Is(err, vault.ErrLocked) || errors.As(err, &perr) && perr.Code == string(output.CodeVaultLocked) {
		return errors.New(m.text.Lookup(textStartVaultLocked))
	}
	return err
}

// splitArgs splits a line into arguments at spaces. Single or double quotes keep the spaces between them, and
// every other character stands for itself, as no shell reads the line. It reports false for an open quote.
func splitArgs(line string) ([]string, bool) {
	var args []string
	var arg strings.Builder
	var quote rune
	started := false
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '"' || r == '\''):
			quote, started = r, true
		case quote == 0 && unicode.IsSpace(r):
			if started {
				args = append(args, arg.String())
				arg.Reset()
				started = false
			}
		default:
			arg.WriteRune(r)
			started = true
		}
	}
	if started {
		args = append(args, arg.String())
	}
	return args, quote == 0
}

func (m *model) openCancel() {
	if t := m.shownTest(); t == nil || t.handle == nil {
		return
	}
	m.openDialog(dialogCancelTest, kit.DialogSpec{
		Title: textCancelTitle, Question: m.text.Lookup(textCancelQuestion, m.test.run.Recipe),
		Consequence: m.text.Lookup(textCancelConsequence),
		Answers:     []kit.Answer{{Action: actConfirm, Label: textAnswerStop}, {Action: actBack, Label: textAnswerKeep}},
		Default:     actBack, Danger: actConfirm, CloseOutside: actBack, OpenedBy: actCancel,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	m.projects.testDialog = cancelDialog
}

// testDialogAnswer acts on the answer to a dialog of a test run.
func (m *model) testDialogAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	switch {
	case pv.testDialog >= exceptDialog:
		return m.limitAnswer(answer)
	case answer == actBack:
		m.offload = nil
	case answer == actNext && pv.testDialog == startDialog && m.offload != nil:
		m.nextMachine()
		return nil
	case answer == actEnter && pv.testDialog == startDialog:
		return m.startAnswered()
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

// startAnswered starts what the start dialog holds; a refusal stays in the dialog.
func (m *model) startAnswered() tea.Cmd {
	pv := m.projects
	args, closed := splitArgs(pv.dialog.Value())
	err := errors.New(m.text.Lookup(textArgsQuote))
	var cmd tea.Cmd
	switch {
	case closed && m.offload != nil:
		cmd, err = m.startChosen(m.offload, args)
	case closed:
		rec, _ := m.markedRecipe()
		cmd, err = m.startRecipe(rec, args)
	}
	if err != nil {
		pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
		return nil
	}
	pv.dialog, pv.testDialog, m.offload = nil, noTestDialog, nil
	return cmd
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

// readTest reads the time and the end of the log; the screen shows what it read last. A test of
// this area always runs on this device, whatever the area Tests shows.
func (m *model) readTest() {
	tv := m.test
	if tv.handle != nil && tv.run.State == runs.Queued {
		tv.run = tv.handle.Run()
		if tv.run.State == runs.Queued {
			tv.run.Position, _ = m.local.Position(context.Background(), tv.run.ID)
		}
	}
	tv.elapsed = tv.run.Duration(time.Now())
	if lines, err := m.local.Tail(context.Background(), tv.run, 200); err == nil {
		tv.lines = lines
	}
	tv.files = m.runFiles(tv.run, tv.files)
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
	runs.Cancelled: textStateCancelled, runs.Lost: textStateLost, runs.Pending: textStatePending,
}

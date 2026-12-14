package tui

import (
	"context"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// The area Tests lists the running tests of all projects over the earlier runs, and opens the log of one.
const (
	areaTests kit.AreaID = "tests"
	// testsHeadRows and testsDetailRows are the rows above the list and below it.
	testsHeadRows   = 5
	testsDetailRows = 5
	// historyRuns is how many earlier runs the list holds besides the running ones.
	historyRuns = 100
	// logLines is how many lines of the end of a log the screen reads.
	logLines = 200
)

type testsTickMsg struct{}

// testsTick wakes the interface once a second; it reads the runs again only while the area Tests is open.
func testsTick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return testsTickMsg{} })
}

// testsView is the state of the area Tests.
type testsView struct {
	list *kit.List
	runs []runs.Run
	// running is how many of runs are running; they come first, then the waiting ones, then earlier runs.
	running, waiting int
	budget           runs.BudgetInfo
	now              time.Time
	err              string
	// log is the open log; nil shows the list.
	log *logView
	// results keeps the result read for each ended run, nil where it has none.
	results map[string]*results.Result
}

// logView is the end of the log of one run.
type logView struct {
	run   runs.Run
	lines []string
}

func newTestsList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColProject},
			{Title: textColRecipe},
			{Title: textColState},
			{Title: textColTime, Right: true},
			{Title: textColExit, Right: true, Optional: true},
			{Title: textColStarted, Optional: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Empty: textEmptyRuns,
	}, m.keys, m.text)
}

// reloadTests reads the running runs and the newest earlier ones. It runs when the area opens and every second
// after, so the times and the end of a run show without a key. shortcut: the read blocks the interface; the
// queries are indexed by nothing but the table is small, so move it into a command when it hurts.
func (m *model) reloadTests() {
	v := m.tests
	ctx := context.Background()
	var err error
	v.err, v.now = "", time.Now()
	var active, queue, past []runs.Run
	v.budget, err = runs.ReadBudget(ctx, m.store)
	if err == nil {
		active, err = runs.Active(ctx, m.store)
	}
	if err == nil {
		queue, err = runs.Queue(ctx, m.store)
	}
	if err == nil {
		past, err = runs.History(ctx, m.store, runs.Filter{Limit: historyRuns})
	}
	if err == nil {
		v.runs, v.running, v.waiting = active, len(active), 0
		for _, r := range queue {
			if r.State == runs.Queued {
				v.runs, v.waiting = append(v.runs, r), v.waiting+1
			}
		}
		for _, r := range past {
			if r.State != runs.Running && r.State != runs.Queued {
				v.runs = append(v.runs, r)
			}
		}
	}
	if err != nil {
		v.err = err.Error()
	}
	m.fillTests()
	m.readLog()
}

// fillTests shows the runs in the list.
func (m *model) fillTests() {
	v := m.tests
	items := make([]kit.ListItem, len(v.runs))
	for i, r := range v.runs {
		exit := ""
		if r.ExitCode != nil {
			exit = strconv.Itoa(*r.ExitCode)
		}
		recipe := r.Recipe
		if c := runs.CommitValue(r, true); c != nil {
			// shortcut: the commit shares the recipe cell so lists without commits stay as they are; give it a column when it hurts.
			recipe += " @ " + c.(string)
		}
		if r.Origin == runs.OriginPoll {
			recipe += " (" + m.text.Lookup(textOriginPoll) + ")"
		}
		items[i] = kit.ListItem{ID: kit.ItemID(r.ID), Cells: []string{kit.Escape(r.Project), kit.Escape(recipe),
			m.stateText(r), clock(r.Duration(v.now)), exit, r.Started.Local().Format("2006-01-02 15:04")}}
	}
	if err := v.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

// readLog reads the end of the open log again, with the run as recorded now.
func (m *model) readLog() {
	l := m.tests.log
	if l == nil {
		return
	}
	if r, err := runs.Get(context.Background(), m.store, l.run.ID); err == nil {
		l.run = r
	}
	if lines, err := runs.Tail(l.run.Log, logLines); err == nil {
		l.lines = lines
	}
}

// markedRun is the run the list marks.
func (m *model) markedRun() (runs.Run, bool) {
	id, ok := m.tests.list.Selected()
	for _, r := range m.tests.runs {
		if ok && r.ID == string(id) {
			return r, true
		}
	}
	return runs.Run{}, false
}

// testsMsg handles the tick of the area Tests.
func (m *model) testsMsg() tea.Cmd {
	if m.area == areaTests {
		m.reloadTests()
	}
	return testsTick()
}

// testsAction runs a key of the area Tests.
func (m *model) testsAction(action kit.ActionID) {
	v := m.tests
	switch {
	case action == actEnter && v.log == nil:
		if r, ok := m.markedRun(); ok {
			v.log = &logView{run: r}
			m.readLog()
		}
	case action == actBack:
		v.log = nil
	case v.log == nil:
		v.list.Act(action)
	}
}

// testsHead names how many tests run and how many earlier runs are listed.
func (m *model) testsHead() string {
	v := m.tests
	return escapeLines(append(m.budgetHead(),
		m.text.Lookup(textTestsRunning, v.running),
		m.text.Lookup(textTestsWaiting, v.waiting),
		m.text.Lookup(textTestsEarlier, len(v.runs)-v.running-v.waiting),
	))
}

// testsWorkspace is the content of the area: head, list and the marked run, or the open log.
func (m *model) testsWorkspace(room kit.Rect) string {
	v := m.tests
	if v.log != nil {
		return m.runScreen(room, v.log.run, v.log.run.Duration(v.now), v.log.lines)
	}
	if v.err != "" {
		return m.testsHead() + "\n\n" + kit.Escape(m.text.Lookup(textCodeError, v.err))
	}
	if len(v.runs) == 0 {
		return m.testsHead() + "\n\n" + m.text.Lookup(textEmptyTests)
	}
	listRows := max(room.Height-testsHeadRows-testsDetailRows-2, 3)
	v.list.SetFocused(true)
	rows, _ := v.list.View(m.styles, room.Width, listRows)
	detail := ""
	if r, ok := m.markedRun(); ok {
		detail = m.runHeader(r, r.Duration(v.now))
	}
	return m.testsHead() + "\n\n" + rows + "\n\n" + detail
}

// runHeader names a run, its state and time, its exit code and its log.
func (m *model) runHeader(r runs.Run, elapsed time.Duration) string {
	lines := []string{
		m.text.Lookup(textTestRecipe, r.Project, r.Runner, r.Recipe),
		m.text.Lookup(textTestState, m.stateText(r), clock(elapsed)),
	}
	if r.Commit != "" {
		lines = append(lines, m.text.Lookup(textTestCommit, r.Commit))
	}
	if r.Origin == runs.OriginPoll {
		lines = append(lines, m.text.Lookup(textTestOrigin, m.text.Lookup(textOriginPoll)))
	}
	if r.ExitCode != nil {
		lines = append(lines, m.text.Lookup(textTestExit, *r.ExitCode))
	}
	if r.Reason == runs.ReasonTimeout {
		lines = append(lines, m.text.Lookup(textTestReason, m.text.Lookup(textReasonTimeout)))
	}
	if r.Notice != "" {
		lines = append(lines, m.text.Lookup(textTestNotice, m.noticeText(r.Notice)))
	}
	lines = append(lines, m.resultLines(r, false)...)
	return escapeLines(append(lines, m.text.Lookup(textTestLog, r.Log)))
}

// runScreen shows a run and the end of its log. The log is output of the project: escape sequences are dropped
// and every other control character is escaped.
func (m *model) runScreen(room kit.Rect, r runs.Run, elapsed time.Duration, log []string) string {
	head := m.runHeader(r, elapsed) + "\n"
	if res := m.resultLines(r, true); len(res) > 1 {
		head += escapeLines(res[1:]) + "\n"
	}
	if len(log) == 0 {
		log = []string{m.text.Lookup(textTestNoOutput)}
	}
	log = log[max(len(log)-(room.Height-strings.Count(head, "\n")-1), 0):]
	lines := []string{head}
	for _, l := range log {
		lines = append(lines, ansi.Truncate(kit.Escape(ansi.Strip(l)), room.Width, "…"))
	}
	return strings.Join(lines, "\n")
}

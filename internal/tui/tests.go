package tui

import (
	"context"
	"errors"
	"slices"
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
	// testsDetailRows is the room of the detail below the list.
	testsDetailRows = 5
	// historyRuns is how many earlier runs the list holds besides the running ones.
	historyRuns = 100
	// logLines is how many lines of the end of a log the screen reads.
	logLines = 200
)

// tickInterval is the pause between two ticks of the interface and hostsInterval that between two reads of the hosts,
// far longer as it asks other machines. Tests shorten both before they start.
var (
	tickInterval  = time.Second
	hostsInterval = 10 * time.Second
)

type testsTickMsg struct{}

// testsTick wakes the interface every tickInterval.
func testsTick() tea.Cmd {
	return tea.Tick(tickInterval, func(time.Time) tea.Msg { return testsTickMsg{} })
}

// testsView is the state of the area Tests.
type testsView struct {
	list *kit.List
	// flakyList and flaky are those of the tab Flaky.
	flakyList *kit.List
	flaky     []runs.Flaky
	runs      []runs.Run
	// running is how many of runs are running; they come first, then the waiting ones, then earlier runs.
	running, waiting int
	budget           runs.BudgetInfo
	now              time.Time
	err              string
	// log is the open log; nil shows the list.
	log *logView
	// pinned is the ID of the run the overview led to, which the list holds however old it is; empty for none.
	pinned string
	// results keeps the result read for each ended run, nil where it has none.
	results map[string]*results.Result
	// started are the runs the interface started on a host and still follows.
	started []runHandle
}

// logView is the end of the log of one run.
type logView struct {
	run   runs.Run
	files runs.FileList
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
		Search: kit.SearchNone, Menu: true, Empty: textEmptyRuns,
	}, m.keys, m.text)
}

// reloadTests reads the running runs and the newest earlier ones. It runs when the area opens and every second
// after, so the times and the end of a run show without a key. shortcut: the read blocks the interface; the
// queries are indexed by nothing but the table is small, so move it into a command when it hurts.
func (m *model) reloadTests() {
	v := m.tests
	ctx := context.Background()
	var err error
	v.err, v.now = "", m.now()
	var active, queue, past []runs.Run
	caps := m.source.Caps()
	if caps.Budget {
		v.budget, err = m.source.Budget(ctx)
	}
	if err == nil {
		active, err = m.source.Active(ctx)
	}
	if err == nil {
		queue, err = m.source.Queue(ctx)
	}
	if err == nil && caps.History {
		past, err = m.source.History(ctx, historyRuns)
	}
	// A host that does not answer leaves what this machine keeps of its runs.
	var hostErr error
	if err != nil && m.host != "" && caps.History {
		hostErr, active, queue = err, nil, nil
		past, err = m.source.History(ctx, historyRuns)
	}
	if err == nil {
		v.runs, v.running, v.waiting = shownRuns(active, queue, past)
		m.keepPinned(ctx)
		err = hostErr
	}
	if err != nil {
		v.err = err.Error()
	}
	m.fillTests()
	m.readLog()
	if m.tab == tabFlaky {
		m.reloadFlaky(ctx)
	}
}

// keepPinned adds the pinned run where it is older than the runs the list holds.
func (m *model) keepPinned(ctx context.Context) {
	v := m.tests
	if v.pinned == "" || slices.ContainsFunc(v.runs, func(r runs.Run) bool { return r.ID == v.pinned }) {
		return
	}
	if r, err := m.source.Get(ctx, v.pinned); err == nil {
		v.runs = append(v.runs, r)
	}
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
		recipe := strings.TrimSuffix(kit.Escape(r.Recipe)+" "+m.argsCell(r), " ")
		if c := runs.CommitValue(r, true); c != nil {
			// shortcut: the commit shares the recipe cell so lists without commits stay as they are; give it a column when it hurts.
			recipe += " @ " + c.(string)
		}
		if r.Origin == runs.OriginPoll {
			recipe += " (" + m.text.Lookup(textOriginPoll) + ")"
		}
		recipe += m.onHostText(r)
		items[i] = kit.ListItem{ID: kit.ItemID(r.ID), Cells: []string{kit.Escape(r.Project), recipe,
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
	if r, err := m.source.Get(context.Background(), l.run.ID); err == nil {
		l.run = r
	}
	// A run the host only names has no files here; one this machine started there has what was fetched.
	if m.host == "" || l.run.Host != "" {
		l.files = m.runFiles(l.run, l.files)
	}
	lines, err := m.source.Tail(context.Background(), l.run, logLines)
	switch {
	case err == nil:
		l.lines = lines
	case errors.Is(err, runs.ErrLogGone):
		l.lines = []string{m.text.Lookup(textLogGone)}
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

// testsMsg handles the tick: it reads what the open page and the header show again.
func (m *model) testsMsg() tea.Cmd {
	m.reloadDash()
	if m.area == areaTests {
		m.reloadTests()
		return tea.Batch(testsTick(), m.sourceRefresh())
	}
	if m.host == "" {
		m.countLocal()
	}
	if m.projects.open != "" {
		m.reloadLast()
	}
	return testsTick()
}

// testsAction runs a key of the area Tests.
func (m *model) testsAction(action kit.ActionID) {
	v := m.tests
	if m.tab == tabFlaky {
		m.flakyAction(action)
		return
	}
	switch {
	case action == actEnter && v.log == nil:
		if r, ok := m.markedRun(); ok {
			v.log = &logView{run: r}
			m.readLog()
		}
	case action == actBack && v.log != nil:
		v.log = nil
	case action == actBack:
		m.leaveRows()
	case v.log == nil:
		m.codeMove(v.list, action)
	}
}

// testsHead names the source, the budget if the source has one, how many tests run and wait, and how many
// earlier runs are listed if the source keeps them. The source is named once there is a host to choose.
func (m *model) testsHead() string {
	v, caps := m.tests, m.source.Caps()
	var lines []string
	switch {
	case m.host != "":
		lines = append(lines, m.text.Lookup(textTestsSource, m.host))
	case len(m.hosts.hosts) > 0:
		lines = append(lines, m.text.Lookup(textTestsSource, m.text.Lookup(textHostLocal)))
	}
	if caps.Budget {
		lines = append(lines, m.budgetHead()...)
	}
	lines = append(lines, m.text.Lookup(textTestsRunning, v.running), m.text.Lookup(textTestsWaiting, v.waiting))
	if caps.History {
		lines = append(lines, m.text.Lookup(textTestsEarlier, len(v.runs)-v.running-v.waiting))
	}
	return escapeLines(lines)
}

// testsWorkspace is the content of the area: head, list and the marked run, or the open log.
func (m *model) testsWorkspace(room kit.Rect) string {
	v := m.tests
	if m.tab == tabFlaky {
		return m.flakyWorkspace(room)
	}
	if v.log != nil {
		return m.runScreen(room, v.log.run, v.log.run.Duration(v.now), v.log.files, v.log.lines)
	}
	failure := ""
	if v.err != "" {
		failure = kit.Escape(m.text.Lookup(textCodeError, v.err))
		if m.host == "" || len(v.runs) == 0 {
			return m.testsHead() + "\n\n" + failure
		}
		failure = "\n" + failure
	}
	head := m.testsHead() + failure
	if len(v.runs) == 0 {
		empty := textEmptyTests
		if m.host != "" {
			empty = textEmptyHostRuns
		}
		return head + "\n\n" + m.text.Lookup(empty)
	}
	detail, extra := "", 0
	if r, ok := m.markedRun(); ok {
		detail, extra = m.runHeader(r, r.Duration(v.now)), len(m.hostFileLines(r))
	}
	listRows := max(room.Height-strings.Count(head, "\n")-1-testsDetailRows-extra-2, 3)
	return m.drawList(v.list, room, head+"\n\n", listRows) + "\n\n" + detail
}

// runHeader names a run, its state and time, its exit code and its log.
func (m *model) runHeader(r runs.Run, elapsed time.Duration) string {
	lines := []string{
		m.text.Lookup(textTestRecipe, r.Project, r.Runner, m.recipeText(r)),
		m.text.Lookup(textTestState, m.stateText(r), clock(elapsed)),
	}
	if r.Host != "" {
		lines = append(lines, m.text.Lookup(textTestHost, r.Host))
		lines = append(lines, m.hostFileLines(r)...)
	}
	if r.Commit != "" {
		lines = append(lines, m.text.Lookup(textTestCommit, r.Commit))
	}
	if r.TargetBranch != "" {
		lines = append(lines, m.text.Lookup(textTestTarget, r.TargetBranch, r.TargetCommit))
	}
	if r.Origin == runs.OriginPoll {
		lines = append(lines, m.text.Lookup(textTestOrigin, m.text.Lookup(textOriginPoll)))
	}
	if r.ExitCode != nil {
		lines = append(lines, m.text.Lookup(textTestExit, *r.ExitCode))
	}
	if id, ok := reasonTexts[r.Reason]; ok {
		lines = append(lines, m.text.Lookup(textTestReason, m.text.Lookup(id)))
	}
	if len(r.Variables) > 0 {
		lines = append(lines, m.text.Lookup(textTestVariables, ansi.Truncate(strings.Join(r.Variables, " "), variablesWidth, "…")))
	}
	if r.Notice != "" {
		lines = append(lines, m.text.Lookup(textTestNotice, m.noticeText(r.Notice)))
	}
	lines = append(lines, m.repeatLines(r)...)
	lines = append(lines, m.resultLines(r, false)...)
	return escapeLines(append(lines, m.text.Lookup(textTestLog, r.Log)))
}

// runScreen shows a run, its files and the end of its log.
func (m *model) runScreen(room kit.Rect, r runs.Run, elapsed time.Duration, files runs.FileList, log []string) string {
	head := m.runHeader(r, elapsed) + "\n"
	if res := m.resultLines(r, true); len(res) > 1 {
		head += escapeLines(res[1:]) + "\n"
	}
	if f := m.fileLines(r, files); len(f) > 0 {
		head += escapeLines(f) + "\n"
	}
	if len(log) == 0 {
		log = []string{m.text.Lookup(textTestNoOutput)}
	}
	log = log[len(log)-min(max(room.Height-strings.Count(head, "\n")-1, 0), len(log)):]
	lines := []string{head}
	for _, l := range log {
		lines = append(lines, ansi.Truncate(logLine(l), room.Width, "…"))
	}
	return strings.Join(lines, "\n")
}

// logLine makes a line of a log fit for the screen. The log is output of the project: escape sequences are
// dropped, a tab becomes spaces up to the next column of 8 cells and every other control character is escaped.
func logLine(line string) string {
	const tabWidth = 8
	var b strings.Builder
	width := 0
	for i, part := range strings.Split(ansi.Strip(line), "\t") {
		if i > 0 {
			gap := tabWidth - width%tabWidth
			b.WriteString(strings.Repeat(" ", gap))
			width += gap
		}
		part = kit.Escape(part)
		b.WriteString(part)
		width += ansi.StringWidth(part)
	}
	return b.String()
}

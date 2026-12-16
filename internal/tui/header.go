package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The actions of the marks in the header, which only a click runs. They are not in the key table, which takes no
// action without a key; the line of areas leads to the same pages.
const (
	openSource kit.ActionID = "header.source"
	openTests  kit.ActionID = "header.tests"
	openFailed kit.ActionID = "header.failed"
)

// headerMarks are the marks at the right of the header: only what matters now. They read the state the
// interface already holds, so drawing never waits for a host.
func (m *model) headerMarks() []kit.StatusMark {
	var marks []kit.StatusMark
	if m.host != "" {
		marks = append(marks, kit.StatusMark{Text: m.text.Lookup(textHeaderHost, kit.Escape(m.host)), Rank: kit.MarkBeforeBack, Action: openSource})
	}
	running, waiting := m.runCounts()
	if running > 0 {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusBusy, Text: m.text.Lookup(textHeaderRunning, running), Rank: kit.MarkBeforeBack, Action: openTests})
	}
	if waiting > 0 {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusOK, Text: m.text.Lookup(textHeaderWaiting, waiting), Action: openTests})
	}
	if failed := len(m.dash.Failed); failed > 0 {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusFail, Text: m.text.Lookup(textHeaderFailed, failed),
			Short: []string{strconv.Itoa(failed)}, Rank: kit.MarkAlways, Action: openFailed})
	}
	if m.sourceProblem() {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusWarn, Text: m.text.Lookup(textHeaderProblem), Rank: kit.MarkBeforeBack, Action: openSource})
	}
	for i := range marks {
		if m.atMark(marks[i].Action) {
			marks[i].Action = ""
		}
	}
	return append(marks, m.updateMarks()...)
}

// atMark reports whether the place of a mark is open already, so a click on it would do nothing.
func (m *model) atMark(mark kit.ActionID) bool {
	switch mark {
	case openSource:
		id, _ := m.hosts.list.Selected()
		return m.area == areaHosts && id == m.sourceItem()
	case openTests:
		return m.area == areaTests && m.tests.log == nil
	case openFailed:
		if m.area != areaOverview {
			return false
		}
		m.markedDash(m.dashRows())
		rows := m.failedRows()
		return len(rows) == 0 || m.dash.key == rows[0].key
	}
	return false
}

// openMark goes to the place of a clicked mark: the row of the source in use, the list of the tests or the first
// failure of the overview.
func (m *model) openMark(mark kit.ActionID) tea.Cmd {
	page, row := areaHosts, func() { m.hosts.list.Select(m.sourceItem()) }
	switch mark {
	case openSource:
	case openTests:
		page, row = areaTests, func() { m.tests.log = nil }
	case openFailed:
		page, row = areaOverview, func() {
			if rows := m.failedRows(); len(rows) > 0 {
				m.dash.key = rows[0].key
			}
		}
	default:
		return nil
	}
	return m.goThen(string(page), func() { m.setArea(page) }, func() tea.Cmd { row(); return nil })
}

// sourceItem is the row of the area Hosts that stands for the source in use.
func (m *model) sourceItem() kit.ItemID {
	if m.host == "" {
		return localItem
	}
	return kit.ItemID("host:" + m.host)
}

// runCounts are the running and waiting tests of the source in use. Outside the area Tests a host is counted
// by its last probe, which runs in the background.
func (m *model) runCounts() (running, waiting int) {
	switch {
	case m.area == areaTests:
		return m.tests.running, m.tests.waiting
	case m.host == "":
		return m.hosts.local.running, m.hosts.local.waiting
	}
	st := m.hosts.status[m.host]
	return st.running, st.waiting
}

// sourceProblem reports whether the source in use did not answer its last read.
func (m *model) sourceProblem() bool {
	if m.tests.err != "" {
		return true
	}
	st, probed := m.hosts.status[m.host]
	return m.host != "" && probed && st.checked && !st.reachable
}

// backHint is the back button of the header, where esc leads back out of a view of the open page.
func (m *model) backHint() *kit.Hint {
	if !m.canBack() {
		return nil
	}
	return &kit.Hint{Action: actBack, Label: kit.TextKeyBack}
}

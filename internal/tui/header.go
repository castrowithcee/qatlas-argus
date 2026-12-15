package tui

import (
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// headerMarks are the marks at the right of the header: only what matters now. They read the state the
// interface already holds, so drawing never waits for a host.
func (m *model) headerMarks() []kit.StatusMark {
	var marks []kit.StatusMark
	if m.host != "" {
		marks = append(marks, kit.StatusMark{Text: m.text.Lookup(textHeaderHost, kit.Escape(m.host)), Rank: kit.MarkBeforeBack})
	}
	running, waiting := m.runCounts()
	if running > 0 {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusBusy, Text: m.text.Lookup(textHeaderRunning, running), Rank: kit.MarkBeforeBack})
	}
	if waiting > 0 {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusOK, Text: m.text.Lookup(textHeaderWaiting, waiting)})
	}
	if m.sourceProblem() {
		marks = append(marks, kit.StatusMark{Kind: kit.StatusWarn, Text: m.text.Lookup(textHeaderProblem), Rank: kit.MarkBeforeBack})
	}
	return marks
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
	var back bool
	switch m.area {
	case areaProjects:
		back = m.test != nil
	case areaTests:
		back = m.tests.log != nil
	case areaCode:
		back = m.code.check.on
	}
	if !back {
		return nil
	}
	return &kit.Hint{Action: actBack, Label: kit.TextKeyBack}
}

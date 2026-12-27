package tui

import (
	"context"
	"fmt"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// The tab Flaky of the area Tests lists the flaky tests of this device, and the overview points at the recent ones.

func newFlakyList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColProject},
			{Title: textColRecipe},
			{Title: textColTest},
			{Title: textColCount, Right: true},
			{Title: textColFlakyLast, Optional: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyFlaky,
	}, m.keys, m.text)
}

// testsList is the list the open tab of the area Tests shows; nil while a log stands in its place.
func (m *model) testsList() *kit.List {
	switch {
	case m.tab == tabFlaky:
		return m.tests.flakyList
	case m.tests.log == nil:
		return m.tests.list
	}
	return nil
}

// flakyKey is the identity of a flaky test, so the mark stays on it when it fails again.
func flakyKey(f runs.Flaky) string {
	key := []string{f.ProjectID, f.Runner, f.Recipe}
	if f.Test != nil {
		key = append(key, f.Test.Suite, f.Test.Name)
	}
	// Quoted, as the list refuses control characters in an ID and test names are data of the project.
	return fmt.Sprintf("%q", key)
}

// testName names the test, or says that the recipe as a whole is flaky.
func (m *model) testName(f runs.Flaky) string {
	if f.Test == nil {
		return m.text.Lookup(textFlakyWhole)
	}
	if f.Test.Suite == "" {
		return f.Test.Name
	}
	return f.Test.Suite + " › " + f.Test.Name
}

// reloadFlaky reads the flaky tests; the protocol of a host does not carry them.
func (m *model) reloadFlaky(ctx context.Context) {
	v := m.tests
	v.flaky = nil
	if m.host == "" {
		list, err := runs.FlakyTests(ctx, m.store, runs.FlakyFilter{})
		if err != nil {
			v.err = err.Error()
		}
		v.flaky = list
	}
	m.fillFlaky()
}

// fillFlaky shows the flaky tests in their list.
func (m *model) fillFlaky() {
	items := make([]kit.ListItem, len(m.tests.flaky))
	for i, f := range m.tests.flaky {
		items[i] = kit.ListItem{ID: kit.ItemID(flakyKey(f)), Cells: []string{kit.Escape(f.Project), kit.Escape(f.Recipe),
			kit.Escape(m.testName(f)), m.text.Lookup(textFlakyTimes, f.Count), f.Last.Local().Format("2006-01-02 15:04")}}
	}
	if err := m.tests.flakyList.SetItems(items); err != nil {
		m.fail(err)
	}
}

// markedFlaky is the flaky test the list marks.
func (m *model) markedFlaky() (runs.Flaky, bool) {
	id, ok := m.tests.flakyList.Selected()
	for _, f := range m.tests.flaky {
		if ok && flakyKey(f) == string(id) {
			return f, true
		}
	}
	return runs.Flaky{}, false
}

// flakyAction runs a key of the tab: enter opens the failed run.
func (m *model) flakyAction(action kit.ActionID) {
	switch action {
	case actEnter:
		if f, ok := m.markedFlaky(); ok {
			m.openRun(f.Failed.ID)
		}
	case actBack:
		m.leaveRows()
	default:
		m.codeMove(m.tests.flakyList, action)
	}
}

// leaveRows leads from the rows back to the line of the tabs.
func (m *model) leaveRows() {
	if m.zone == kit.ZoneRows {
		m.zone = kit.ZoneSubtabs
	}
}

func (m *model) flakyWorkspace(room kit.Rect) string {
	v := m.tests
	if m.host != "" {
		return kit.Escape(m.text.Lookup(textFlakyHost, m.host))
	}
	if v.err != "" {
		return kit.Escape(m.text.Lookup(textCodeError, v.err))
	}
	head := m.text.Lookup(textFlakyHead, len(v.flaky))
	if len(v.flaky) == 0 {
		return head + "\n\n" + m.text.Lookup(textEmptyFlaky)
	}
	listRows := max(room.Height-testsDetailRows-4, 3)
	detail := ""
	if f, ok := m.markedFlaky(); ok {
		detail = escapeLines([]string{
			m.text.Lookup(textTestRecipe, f.Project, f.Runner, f.Recipe),
			m.text.Lookup(textFlakyTest, m.testName(f)),
			m.text.Lookup(textFlakyFailed, f.Failed.ID),
			m.text.Lookup(textFlakyPassed, f.Passed),
		})
	}
	return m.drawList(v.flakyList, room, head+"\n\n", listRows) + "\n\n" + detail
}

// repeatLines name the run this one repeats, or the repeat of it.
func (m *model) repeatLines(r runs.Run) []string {
	var lines []string
	if r.RepeatOf != "" {
		lines = append(lines, m.text.Lookup(textTestRepeatOf, r.RepeatOf))
	}
	if r.Repeat != "" {
		lines = append(lines, m.text.Lookup(textTestRepeat, r.Repeat, m.text.Lookup(stateTexts[r.RepeatState])))
	}
	return lines
}

// flakyRows are the flaky tests of the last days, on the overview.
func (m *model) flakyRows() []dashRow {
	var rows []dashRow
	for _, f := range m.dash.Flaky {
		key := flakyKey(f)
		rows = append(rows, dashRow{key: "flaky:" + key, label: m.runLabel(runs.Run{Project: f.Project, Recipe: f.Recipe, Args: []string{}}) + " " +
			m.testName(f), word: m.text.Lookup(textFlakyTimes, f.Count), note: m.ago(m.dash.now.Sub(f.Last)), tone: kit.StyleWarn,
			open: func() { m.openFlaky(key) }})
	}
	return rows
}

// openFlaky shows the test on the tab Flaky of this device and marks it there.
func (m *model) openFlaky(key string) {
	if m.host != "" {
		m.useSource("", m.local)
		m.fillHosts()
	}
	m.setPage(areaTests, tabFlaky)
	m.zone = kit.ZoneRows
	m.tests.flakyList.Select(kit.ItemID(key))
}

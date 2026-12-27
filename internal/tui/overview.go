package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// overviewLists are the rows of the action overview: what the open page offers now, and what acts everywhere.
func (m *model) overviewLists() (screen []kit.ActionOverviewRow, everywhere []kit.ActionID) {
	for _, a := range m.possible() {
		if !m.pageSpecific(a) {
			everywhere = append(everywhere, a.ID)
			continue
		}
		text := m.pageTextOf(a.ID)
		screen = append(screen, kit.ActionOverviewRow{Action: a.ID, Name: text.label, Explain: text.explain})
	}
	return screen, everywhere
}

// overviewActions are the actions the overview itself reads.
func overviewActions() kit.ActionOverviewKeys {
	return kit.ActionOverviewKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst,
		Last: actLast, Enter: actEnter, Search: actSearch, Back: actBack, Overview: actActions}
}

// openActions opens the overview of the actions. It is built anew each time, so it shows the state now. A row hands
// over its action, which runs as its key does.
func (m *model) openActions() {
	spec := kit.ActionOverviewSpec{Keys: overviewActions(), CloseOutside: true}
	spec.Screen, spec.Everywhere = m.overviewLists()
	o, err := kit.NewActionOverview(spec, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.windows.Open(o, func(act kit.ActionID) (tea.Cmd, bool) {
		if !o.Chosen() {
			return nil, true
		}
		return m.act(act), true
	})
}

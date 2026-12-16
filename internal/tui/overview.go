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
		screen = append(screen, kit.ActionOverviewRow{Action: a.ID, Explain: m.pageTextOf(a.ID).explain})
	}
	return screen, everywhere
}

// overviewActions are the actions the overview itself reads.
func overviewActions() kit.ActionOverviewKeys {
	return kit.ActionOverviewKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst,
		Last: actLast, Enter: actEnter, Search: actSearch, Back: actBack, Overview: actActions}
}

// overviewKeys are the keys of the open page for the overview, which names an action as the key table does. Where
// enter opens a last run, it has that name there too.
func (m *model) overviewKeys() (*kit.Keymap, error) {
	if m.pageTextOf(actEnter).label != textHintLastRun {
		return m.pageKeys(), nil
	}
	table := keyTable()
	for i := range table {
		if table[i].ID == actEnter {
			table[i].Help = textHintLastRun
		}
	}
	keys, err := kit.NewKeymap(table, m.charset)
	if err != nil {
		return nil, err
	}
	return keys.Page(m.page()), nil
}

// openActions opens the overview of the actions. It is built anew each time, so it shows the state now.
func (m *model) openActions() {
	spec := kit.ActionOverviewSpec{
		Keys:         overviewActions(),
		CloseOutside: true,
	}
	spec.Screen, spec.Everywhere = m.overviewLists()
	keys, err := m.overviewKeys()
	if err != nil {
		m.fail(err)
		return
	}
	o, err := kit.NewActionOverview(spec, keys, m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.actions = o
}

// actionsKey gives a key to the open overview. A row hands over its action, which runs as its key does. Back
// from the key of back closes; from enter on the row of back it goes back.
func (m *model) actionsKey(msg tea.KeyPressMsg) tea.Cmd {
	act, _ := m.actions.Update(msg)
	return m.actionsDone(act, m.pageKeys().Is(msg, actBack, kit.InputNavigation))
}

// actionsClick gives a click to the open overview. A click on a row hands over its action; one beside the frame or
// on a key of the key line carries no item.
func (m *model) actionsClick(res kit.MouseResult) tea.Cmd {
	act, _ := m.actions.Click(res)
	return m.actionsDone(act, res.Item == "")
}

// actionsDone closes the overview and runs the action it handed over; no action leaves it open.
func (m *model) actionsDone(act kit.ActionID, closing bool) tea.Cmd {
	if act == "" {
		return nil
	}
	m.actions = nil
	if act == actActions || act == actBack && closing {
		return nil
	}
	return m.run(act)
}

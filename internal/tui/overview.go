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
		screen = append(screen, kit.ActionOverviewRow{Action: a.ID, Explain: pageTexts[a.ID][m.page()].explain})
	}
	return screen, everywhere
}

// openActions opens the overview of the actions. It is built anew each time, so it shows the state now.
func (m *model) openActions() {
	spec := kit.ActionOverviewSpec{
		Keys: kit.ActionOverviewKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst,
			Last: actLast, Enter: actEnter, Search: actSearch, Back: actBack, Overview: actActions},
		CloseOutside: true,
	}
	spec.Screen, spec.Everywhere = m.overviewLists()
	o, err := kit.NewActionOverview(spec, m.pageKeys(), m.text)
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
func (m *model) actionsClick(msg tea.MouseClickMsg) tea.Cmd {
	res := m.mouse.Handle(msg)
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

// drawActions draws the overview over the dimmed screen where it fits, else in the workspace with its keys in the
// footer.
func (m *model) drawActions(spec kit.FrameSpec, screen string) (string, []kit.Target) {
	o := m.actions
	if view, targets, ok := o.Overlay(m.styles, screen, m.width, m.height, kit.Rect{Width: m.width, Height: m.height}); ok {
		return view, targets
	}
	spec.Footer, spec.Input, spec.Message = o.Hints(), o.Input(), nil
	room := m.frame.Workspace(spec)
	spec.Workspace, _ = o.View(m.styles, room.Width, room.Height)
	view, _ := m.frame.Render(m.styles, spec)
	return view, nil
}

package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// firstTab is the tab an area opens on; empty for an area without tabs.
func (a area) firstTab() kit.TabID {
	if len(a.Tabs) == 0 {
		return ""
	}
	return a.Tabs[0].ID
}

// hasTabs reports whether the open area shows its tabs as a line of their own, as the frame does from two on.
func (m *model) hasTabs() bool { return len(m.current().Tabs) > 1 }

// zones are the lines that can hold the focus. An area without a tab line has only the tab line of the areas,
// and its keys reach the work area from there, as they always did.
func (m *model) zones() []kit.FocusZone {
	if !m.hasTabs() {
		return []kit.FocusZone{kit.ZoneTabs}
	}
	return []kit.FocusZone{kit.ZoneTabs, kit.ZoneSubtabs, kit.ZoneRows}
}

// setPage opens a tab of an area; a tab the area does not have leaves its first. A form with unsaved changes
// asks first.
func (m *model) setPage(id kit.AreaID, tab kit.TabID) {
	to := pageName(id, m.areaOf(id).firstTab())
	if slices.ContainsFunc(m.areaOf(id).Tabs, func(t kit.Tab) bool { return t.ID == tab }) {
		to = pageName(id, tab)
	}
	if m.holdUnsaved(to, func() { m.setPage(id, tab) }) {
		return
	}
	if id != m.area {
		m.setArea(id)
	}
	if slices.ContainsFunc(m.current().Tabs, func(t kit.Tab) bool { return t.ID == tab }) {
		if tab == m.tab {
			return
		}
		if m.projects.open != "" {
			m.showTab(tab)
			return
		}
		m.dropResult()
		m.tab = tab
	}
}

// dropResult takes the message of a finished action, or why one is not possible, off the screen; it belongs to
// the page it was asked for on.
func (m *model) dropResult() {
	if m.message != nil && m.message.Kind != kit.MessageError {
		m.message = nil
	}
}

// lineKey takes a key that moves along the lines of the frame instead of acting in the work area, and reports
// whether it did. Only an area with a tab line has lines to move between.
func (m *model) lineKey(action kit.ActionID) bool {
	if !m.hasTabs() {
		return false
	}
	switch {
	case m.zone == kit.ZoneTabs && (action == actDown || action == actEnter):
		m.zone = kit.ZoneSubtabs
	case m.zone == kit.ZoneSubtabs && (action == actDown || action == actEnter):
		m.zone = kit.ZoneRows
	case m.zone == kit.ZoneSubtabs && action == actUp:
		m.zone = kit.ZoneTabs
	case m.zone != kit.ZoneRows && (action == actUp || action == actDown || action == actEnter):
		// nothing lies above the tab line, and the work area keeps its keys until the focus is in it
	default:
		return false
	}
	return true
}

// stepKey moves the focus between the lines with tab, or steps the tabs or areas of the line that has it.
func (m *model) stepKey(action kit.ActionID) {
	switch {
	case action == actNext:
		m.zone = kit.CycleZone(m.zones(), m.zone, 1)
	case action == actPrev:
		m.zone = kit.CycleZone(m.zones(), m.zone, -1)
	default:
		step := 1
		if action == actLeft {
			step = -1
		}
		if m.zone == kit.ZoneSubtabs {
			m.setPage(m.area, kit.StepTab(m.current().Area, m.tab, step))
		} else {
			m.setArea(kit.StepArea(kitAreas(m.areas), m.area, step))
		}
	}
}

// mouseClick gives a click to the menu where it is open, else to the frame. The help and a dialog are keyboard
// only, so a click never reaches the screen behind them.
func (m *model) mouseClick(msg tea.MouseClickMsg) tea.Cmd {
	switch {
	case m.menu != nil:
		choice, _ := m.menu.Click(m.mouse.Handle(msg))
		m.menuDone(choice)
	case m.actions != nil:
		return m.actionsClick(msg)
	case m.cmdline != nil:
		return m.commandMouse(msg)
	case m.help == nil && m.projects.dialog == nil:
		if res := m.mouse.Handle(msg); res.Handled {
			return m.click(res)
		}
	}
	return nil
}

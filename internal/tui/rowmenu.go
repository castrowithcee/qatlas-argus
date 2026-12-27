package tui

import (
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// openRowMenu marks the row under the pointer and opens its context menu: the actions of the open page that are
// possible with that row, as the bar and the action overview have them.
func (m *model) openRowMenu(r kit.MouseResult) {
	if !m.markRow(r) {
		return
	}
	var actions []kit.Hint
	for _, a := range m.possible() {
		if m.pageSpecific(a) {
			actions = append(actions, kit.Hint{Action: a.ID, Label: m.label(a)})
		}
	}
	err := m.windows.OpenContextMenu(kit.ContextMenuSpec{X: r.X, Y: r.Y, Actions: actions,
		Keys: kit.ContextMenuKeys{Up: actUp, Down: actDown, Enter: actEnter, Back: actBack},
		Acts: func(id kit.ActionID) bool { return m.markRow(r) && m.can(id) },
	}, m.pageKeys(), m.act)
	if err != nil {
		m.fail(err)
	}
}

// markRow marks the row r asks the menu of; false where the page no longer shows it.
func (m *model) markRow(r kit.MouseResult) bool {
	if m.area == areaOverview {
		rows := m.dashRows()
		i := slices.IndexFunc(rows, func(row dashRow) bool { return row.key == r.Item })
		if i >= 0 {
			m.dash.key, m.dash.idx = r.Item, i
		}
		return i >= 0
	}
	l := m.openList()
	if l == nil {
		return false
	}
	if _, ok := l.MenuEntry(r); !ok {
		return false
	}
	if m.hasTabs() {
		m.zone = kit.ZoneRows
	}
	return true
}

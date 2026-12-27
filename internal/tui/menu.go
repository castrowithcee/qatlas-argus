package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// pathNavKeys are the keys of the menu; they are the keys of the lists.
func pathNavKeys() kit.PathNavKeys {
	return kit.PathNavKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst,
		Last: actLast, Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack, CloseOutside: true}
}

// openMenu opens the list of all pages. It is built anew each time, so it speaks the language in force.
func (m *model) openMenu() {
	nav, err := kit.NewPathNav(pathNavKeys(), m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	// The tree has nothing to show while no area has a tab; the pages are then the areas.
	open := nav.OpenAreas
	if slices.ContainsFunc(m.areas, func(a area) bool { return len(a.Tabs) > 0 }) {
		open = nav.OpenOverview
	}
	// The pages of an open project are no entries, so the menu never leads to a page without its project.
	spec := m.frameSpec()
	spec.Areas = iconAreas(m.areas, m.prefs.Icons)
	if open(spec) {
		m.windows.OpenPathNav(nav, m.menuChoice)
	}
}

// menuChoice goes to the page a choice of the menu names. No choice leaves the screen as it is.
func (m *model) menuChoice(c kit.PathChoice) tea.Cmd {
	switch {
	case c.Tab != "":
		m.setPage(c.Area, c.Tab)
	case c.Area != "":
		m.setArea(c.Area)
	}
	return nil
}

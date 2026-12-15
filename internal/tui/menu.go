package tui

import (
	"slices"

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
		m.menu = nav
	}
}

// menuDone goes to the page a choice of the menu names, and drops the menu once it has closed. No choice
// leaves the screen as it is.
func (m *model) menuDone(c kit.PathChoice) {
	switch {
	case c.Tab != "":
		m.setPage(c.Area, c.Tab)
	case c.Area != "":
		m.setArea(c.Area)
	}
	if !m.menu.Open() {
		m.menu = nil
	}
}

// drawMenu draws the menu over the dimmed screen where it fits, else in the workspace with its keys in the footer.
func (m *model) drawMenu(spec kit.FrameSpec, screen string) (string, []kit.Target) {
	if view, targets, ok := m.menu.Overlay(m.styles, screen, m.width, m.height, kit.Rect{Width: m.width, Height: m.height}); ok {
		return view, targets
	}
	spec.Footer, spec.Input, spec.Message = m.menu.Hints(), kit.InputNavigation, nil
	room := m.frame.Workspace(spec)
	spec.Workspace, _ = m.menu.View(m.styles, room.Width, room.Height)
	view, _ := m.frame.Render(m.styles, spec)
	return view, nil
}

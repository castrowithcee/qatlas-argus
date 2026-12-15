package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// current is the open area.
func (m *model) current() area { return m.areaOf(m.area) }

// areaOf is the area with the ID id; the first one where there is none.
func (m *model) areaOf(id kit.AreaID) area {
	for _, a := range m.areas {
		if a.ID == id {
			return m.shown(a)
		}
	}
	return m.areas[0]
}

func (m *model) openHelp() {
	h, err := kit.NewHelp(kit.HelpSpec{
		Pages: helpPages(), Lang: uiprefs.Language(m.prefs.Language),
		Keys: kit.HelpKeys{Left: actLeft, Right: actRight, Up: actUp, Down: actDown, PageUp: actPageUp,
			PageDown: actPageDown, First: actFirst, Last: actLast, Back: actBack, Help: actHelp,
			Outline: actOutline, Enter: actEnter, Search: actSearch},
	}, m.keys, m.text)
	if err != nil {
		m.message = &kit.Message{Kind: kit.MessageError, Text: err.Error()}
		return
	}
	h.OpenScreen(string(m.area))
	m.help = h
}

func (m *model) frameSpec() kit.FrameSpec {
	return kit.FrameSpec{
		Width: m.width, Height: m.height, FooterRows: m.prefs.FooterRows,
		Product: m.text.Lookup(textProduct), Icon: iconsFor(m.prefs.Icons).logo,
		Status: m.headerMarks(), Back: m.backHint(),
		Areas: iconAreas(m.shownAreas(), m.prefs.Icons), ActiveArea: m.area, ActiveTab: m.tab,
		Focus: m.zone, Input: m.input(),
		Message: m.message, Footer: m.footerHints(),
	}
}

// refresh draws the screen once and keeps its click targets. The mouse map is off where the mouse is
// switched off and where the terminal is too small.
func (m *model) refresh() {
	if m.width < minWidth || m.height < minHeight {
		m.view = m.text.Lookup(textTooSmall)
		m.mouse = kit.NewMouseMap(nil, false)
		return
	}
	// The frame names only the keys that act on the open page.
	m.frame = kit.NewFrame(m.pageKeys(), m.text)
	spec := m.frameSpec()
	m.workTargets = nil
	if work := m.current().work; work != nil {
		spec.Workspace = work(m, m.frame.Workspace(spec))
	} else {
		spec.Workspace = strings.Join([]string{"", m.text.Lookup(m.current().empty)}, "\n")
	}
	view, targets := m.frame.Render(m.styles, spec)
	targets = append(targets, m.workTargets...)
	switch {
	case m.help != nil:
		view, targets = m.drawHelp(spec, view)
	case m.projects.dialog != nil:
		view, targets = m.drawDialog(spec, view)
	case m.menu != nil:
		view, targets = m.drawMenu(spec, view)
	case m.actions != nil:
		view, targets = m.drawActions(spec, view)
	case m.cmdline != nil:
		view, targets = m.drawCommands(spec, view)
	}
	m.view = m.styles.Paint(view, m.width, m.height)
	m.mouse = kit.NewMouseMap(targets, m.prefs.MouseEnabled)
}

// drawHelp draws the help over the dimmed screen where it fits, else in the workspace with its keys in the
// footer.
func (m *model) drawHelp(spec kit.FrameSpec, screen string) (string, []kit.Target) {
	if view, targets, ok := m.help.Overlay(m.styles, screen, m.width, m.height, kit.Rect{Width: m.width, Height: m.height}); ok {
		return view, targets
	}
	spec.Footer, spec.Input, spec.Message = m.help.Hints(), m.help.Input(), nil
	room := m.frame.Workspace(spec)
	spec.Workspace, _ = m.help.View(m.styles, room.Width, room.Height)
	view, _ := m.frame.Render(m.styles, spec)
	return view, nil
}

func (m *model) View() tea.View {
	v := tea.NewView(m.view)
	v.AltScreen = true
	if m.prefs.MouseEnabled {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

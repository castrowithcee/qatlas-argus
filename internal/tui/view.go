package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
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
	// Without a window the stack draws the frame alone.
	view, targets := m.windows.Draw(m.styles, m.frame, spec)
	switch {
	case m.windows.Active():
	case m.help != nil:
		view, targets = m.drawLayer(m.help, m.help.Input(), spec, view)
	case m.menu != nil:
		view, targets = m.drawLayer(m.menu, kit.InputNavigation, spec, view)
	case m.actions != nil:
		view, targets = m.drawLayer(m.actions, m.actions.Input(), spec, view)
	default:
		targets = append(targets, m.workTargets...)
	}
	m.view = m.styles.Paint(view, m.width, m.height)
	m.mouse = kit.NewMouseMap(targets, m.prefs.MouseEnabled)
}

func (m *model) View() tea.View {
	v := tea.NewView(m.view)
	v.AltScreen = true
	if m.prefs.MouseEnabled {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

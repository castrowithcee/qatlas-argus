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
		Width: m.width, Height: m.height,
		Product: m.text.Lookup(textProduct), Icon: iconsFor(m.prefs.Icons).logo,
		Version: m.headerVersion(),
		Status:  m.headerMarks(),
		Areas:   iconAreas(m.shownAreas(), m.prefs.Icons), ActiveArea: m.area, ActiveTab: m.tab,
		Focus: m.zone, Input: m.input(),
		Toast: m.toast, Now: m.now(), ToastClearance: m.saveBarRows(), Footer: m.barHints(),
	}
}

// refresh draws the screen once and keeps its click targets. The mouse map is off where the mouse is
// switched off and where the terminal is too small.
func (m *model) refresh() {
	if m.width < minWidth || m.height < minHeight {
		m.drawn = m.text.Lookup(textTooSmall)
		m.mouse = kit.NewMouseMap(nil, false, &m.clicks)
		m.paint()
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
	if !m.windows.Active() {
		targets = append(targets, m.workTargets...)
	}
	m.drawn = m.styles.Paint(view, m.width, m.height)
	m.mouse = kit.NewMouseMap(m.pageTips(targets), m.prefs.MouseEnabled, &m.clicks)
	m.paint()
}

// paint lays the highlight and the tooltip of the pointer over the drawn screen.
func (m *model) paint() {
	m.view = m.tooltip.Draw(m.styles, m.hover.Draw(m.styles, m.drawn, m.mouse), m.mouse,
		kit.TooltipSpec{Keys: m.pageKeys(), Input: m.input(), Text: m.text, Width: m.width, Height: m.height})
}

// pageTips gives a button the sentence its action has on the open page, where that differs from the one of the key
// table.
func (m *model) pageTips(targets []kit.Target) []kit.Target {
	if m.windows.Active() {
		return targets
	}
	for i, t := range targets {
		if t.Action == "" || t.Item != "" || t.Area != "" {
			continue
		}
		if explain := m.pageTextOf(t.Action).explain; explain != "" {
			targets[i].Tip = m.text.Lookup(explain) + "  [" + m.pageKeys().Label(t.Action) + "]"
		}
	}
	return targets
}

func (m *model) View() tea.View {
	v := tea.NewView(m.view)
	v.AltScreen = true
	if m.prefs.MouseEnabled {
		v.MouseMode = m.hover.MouseMode()
	}
	return v
}

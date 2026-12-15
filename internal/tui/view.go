package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// current is the open area.
func (m *model) current() area {
	for _, a := range m.areas {
		if a.ID == m.area {
			return a
		}
	}
	return m.areas[0]
}

// save keeps the settings of the device; a failure shows as a message and leaves the change in force.
func (m *model) save() {
	if err := uiprefs.Save(uiprefs.Path(m.dir), m.prefs, m.schema); err != nil {
		m.message = &kit.Message{Kind: kit.MessageError, Text: err.Error()}
	}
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

// hostsHints name the keys for the marked row: a host can be removed, this device has a service.
func (m *model) hostsHints() []kit.Hint {
	hints := []kit.Hint{{Action: actEnter, Label: textHintUse}, {Action: actAdd, Label: textHintAddHost}}
	if _, isHost := m.markedHost(); isHost {
		return append(hints, kit.Hint{Action: actRemove, Label: textHintRemoveHost})
	}
	if m.hosts.service.ops != nil {
		hints = append(hints, kit.Hint{Action: actService, Label: textHintService})
	}
	return hints
}

// footerHints name the keys of the screen; help and quit always stay.
func (m *model) footerHints() []kit.Hint {
	hints := []kit.Hint{
		{Action: actLeft, Label: textHintStep, Kind: kit.HintNavigation},
		{Action: actRight, Label: textHintStep, Kind: kit.HintNavigation},
		{Action: actTheme, Label: textKeyTheme, Priority: 2},
		{Action: actLanguage, Label: textKeyLanguage, Priority: 2},
		{Action: actHelp, Label: kit.TextKeyHelp, Kind: kit.HintAlways},
		{Action: actQuit, Label: kit.TextKeyQuit, Kind: kit.HintAlways},
	}
	switch {
	case m.area == areaHosts:
		hints = append(hints, m.hostsHints()...)
	case m.area == areaTests && m.host != "":
		hints = append(hints, kit.Hint{Action: actStart, Label: textKeyStart}, kit.Hint{Action: actCancel, Label: textKeyCancel})
	case m.area == areaTests:
		hints = append(hints, kit.Hint{Action: actBudget, Label: textKeyBudget})
	case m.area != areaProjects:
	case m.test == nil:
		hints = append(hints, kit.Hint{Action: actAdd, Label: textHintAdd}, kit.Hint{Action: actRemove, Label: textHintRemove},
			kit.Hint{Action: actStart, Label: textKeyStart},
			kit.Hint{Action: actJUnit, Label: textKeyJUnit, Priority: 3},
			kit.Hint{Action: actStatus, Label: textKeyStatus, Priority: 4},
			kit.Hint{Action: actWatch, Label: textKeyWatch, Priority: 5})
	case m.test.handle != nil:
		hints = append(hints, kit.Hint{Action: actCancel, Label: textKeyCancel})
	default:
		hints = append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack})
	}
	if m.area == areaTests {
		if m.tests.log != nil {
			hints = append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack})
		} else if len(m.tests.runs) > 0 {
			hints = append(hints, kit.Hint{Action: actEnter, Label: textHintLog})
		}
	}
	if m.area == areaCode && m.code.check.on {
		hints = append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack}, kit.Hint{Action: actLimit, Label: textHintLimit},
			kit.Hint{Action: actException, Label: textHintException}, kit.Hint{Action: actRemove, Label: textHintUnexcept, Priority: 3},
			kit.Hint{Action: actFreeze, Label: textHintFreeze, Priority: 3}, kit.Hint{Action: actLower, Label: textHintLower, Priority: 3})
	} else if m.area == areaCode {
		hints = append(hints, kit.Hint{Action: actCheck, Label: textHintCheck}, kit.Hint{Action: actHistory, Label: textHintHistory})
		if m.code.hist.on {
			hints = append(hints, kit.Hint{Action: actMark, Label: textHintMark})
		} else {
			hints = append(hints, kit.Hint{Action: actSort, Label: textHintSort})
		}
	}
	return hints
}

func (m *model) frameSpec() kit.FrameSpec {
	// A mark is a click target of the switch it names.
	mark := func(id kit.TextID, value string, action kit.ActionID) kit.StatusMark {
		return kit.StatusMark{Text: m.text.Lookup(id, value), Short: []string{value}, Action: action}
	}
	return kit.FrameSpec{
		Width: m.width, Height: m.height, FooterRows: m.prefs.FooterRows,
		Product: m.text.Lookup(textProduct),
		Status: []kit.StatusMark{
			mark(textStatusTheme, m.prefs.Theme, actTheme),
			mark(textStatusLanguage, m.prefs.Language, actLanguage),
		},
		Areas: kitAreas(m.areas), ActiveArea: m.area, ActiveTab: mainTab,
		Focus: kit.ZoneTabs, Input: kit.InputNavigation,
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
	spec := m.frameSpec()
	spec.Workspace = strings.Join([]string{"", m.text.Lookup(m.current().empty)}, "\n")
	switch m.area {
	case areaProjects:
		spec.Workspace = m.projectsWorkspace(m.frame.Workspace(spec))
	case areaCode:
		spec.Workspace = m.codeWorkspace(m.frame.Workspace(spec))
	case areaTests:
		spec.Workspace = m.testsWorkspace(m.frame.Workspace(spec))
	case areaHosts:
		spec.Workspace = m.hostsWorkspace(m.frame.Workspace(spec))
	}
	view, targets := m.frame.Render(m.styles, spec)
	switch {
	case m.help != nil:
		view, targets = m.drawHelp(spec, view)
	case m.projects.dialog != nil:
		view, targets = m.drawDialog(spec, view)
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

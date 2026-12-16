package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// pointer gives a click or a notch of the wheel to what lies on top of the screen: a dialog, the help, the menu,
// the action overview or the command line, else the open page. What lies behind never takes one.
func (m *model) pointer(msg tea.MouseMsg) tea.Cmd {
	res := m.mouse.Handle(msg)
	switch {
	case !res.Handled:
	case res.WheelSteps != 0:
		m.wheel(res)
	case m.projects.dialog != nil:
		answer, _ := m.projects.dialog.Click(res)
		return m.dialogAnswer(answer)
	case m.help != nil:
		act, _ := m.help.Click(res)
		m.helpDone(act)
	case m.menu != nil:
		choice, _ := m.menu.Click(res)
		m.menuDone(choice)
	case m.actions != nil:
		return m.actionsClick(res)
	case m.cmdline != nil:
		return m.commandDone(m.cmdline.Click(res))
	default:
		return m.click(res)
	}
	return nil
}

// click acts on a click on the frame or the open page.
func (m *model) click(res kit.MouseResult) tea.Cmd {
	switch {
	case res.Zone == kit.ZoneForm && m.onFormPage():
		return m.formClick(res)
	case res.Item != "" && m.area == areaOverview:
		m.dashClick(res.Item)
	case res.Zone == kit.ZoneRows && m.area != areaOverview:
		return m.rowsClick(res)
	case res.Action != "":
		return m.run(res.Action)
	case res.Tab != "":
		m.setPage(res.Area, res.Tab)
		m.zone = kit.ZoneSubtabs
	case res.Area != "":
		m.setArea(res.Area)
	}
	return nil
}

// rowsClick gives a click to the list of the open page. The first click marks a row, and one on the marked row
// does what enter does there.
func (m *model) rowsClick(res kit.MouseResult) tea.Cmd {
	if m.area == areaProjects {
		m.projectsClick(res)
		return nil
	}
	if m.hasTabs() {
		m.zone = kit.ZoneRows
	}
	if l := m.openList(); l != nil {
		if id, _ := l.Click(res); id != "" {
			return m.run(actEnter)
		}
	}
	return nil
}

// wheel scrolls what lies on top of the screen. The menu and the action overview move their mark while the
// pointer is over them.
func (m *model) wheel(res kit.MouseResult) {
	switch {
	case m.projects.dialog != nil:
		m.projects.dialog.Wheel(res.WheelSteps)
	case m.help != nil:
		m.help.Wheel(res.WheelSteps)
	case m.cmdline != nil:
		m.cmdline.Wheel(res.WheelSteps)
	case m.menu != nil:
		if overLayer(res) {
			m.menu.Wheel(res.WheelSteps)
		}
	case m.actions != nil:
		if overLayer(res) {
			m.actions.Wheel(res.WheelSteps)
		}
	default:
		m.pageWheel(res)
	}
}

// overLayer reports whether the pointer is over the content of the layer that drawLayer drew.
func overLayer(res kit.MouseResult) bool { return res.Zone != "" && res.Zone != kit.ZoneOutside }

// pageWheel gives the wheel to the open page while the pointer is over its content: it moves the mark or the
// focus, and rolls the overview of a project.
func (m *model) pageWheel(res kit.MouseResult) {
	switch {
	case res.Zone == kit.ZoneForm && m.onFormPage():
		m.formWheel(res.WheelSteps)
	case res.Zone != kit.ZoneRows:
	case m.area == areaOverview:
		m.dashWheel(res.WheelSteps)
	case m.area == areaProjects && m.tab == tabProject:
		// The drawing keeps the offset in range.
		m.projects.offset += res.WheelSteps
	default:
		if l := m.openList(); l != nil {
			l.Wheel(res.WheelSteps)
		}
	}
}

// openList is the list the open page shows; nil where it shows none.
func (m *model) openList() *kit.List {
	switch {
	case m.area == areaProjects && m.projects.open == "":
		return m.projects.list
	case m.area == areaProjects && m.tab == tabRecipes && m.shownTest() == nil:
		return m.projects.recipeList
	case m.area == areaTests && m.tests.log == nil:
		return m.tests.list
	case m.area == areaHosts:
		return m.hosts.list
	case m.area == areaCode && m.tab == tabCheck:
		return m.code.check.list
	case m.area == areaCode && m.tab == tabHistory:
		return m.code.hist.list
	case m.area == areaCode:
		return m.code.list
	}
	return nil
}

// drawList draws a list that has the focus in height rows below the head of its page, and keeps its click targets.
func (m *model) drawList(l *kit.List, room kit.Rect, head string, height int) string {
	l.SetFocused(true)
	top := strings.Count(head, "\n")
	rows, targets := l.View(m.styles, room.Width, height)
	m.workTargets = kit.OffsetTargets(clipTargets(kit.OffsetTargets(targets, 0, top), room.Height), room.X, room.Y)
	return head + rows
}

// clipTargets keeps of targets what lies in the rows from 0 up to height.
func clipTargets(targets []kit.Target, height int) []kit.Target {
	var kept []kit.Target
	for _, t := range targets {
		end := min(t.Rect.Y+t.Rect.Height, height)
		t.Rect.Y = max(t.Rect.Y, 0)
		if t.Rect.Height = end - t.Rect.Y; t.Rect.Height > 0 {
			kept = append(kept, t)
		}
	}
	return kept
}

// layer is a part of the kit that lies over the page.
type layer interface {
	Overlay(styles kit.Styles, screen string, width, height int, room kit.Rect) (string, []kit.Target, bool)
	View(styles kit.Styles, width, height int) (string, []kit.Target)
	Hints() []kit.Hint
}

// drawLayer draws l over the dimmed screen where it fits, else in the workspace with its keys in the footer. Only
// l and its keys take clicks then, not the tabs and the header. A bare zone lies below the targets of l, as not
// every layer has one that tells the wheel it is over the layer.
func (m *model) drawLayer(l layer, input kit.InputFocus, spec kit.FrameSpec, screen string) (string, []kit.Target) {
	if view, targets, ok := l.Overlay(m.styles, screen, m.width, m.height, kit.Rect{Width: m.width, Height: m.height}); ok {
		screenZone := kit.Target{Rect: kit.Rect{Width: m.width, Height: m.height}, Zone: kit.ZoneDetail}
		return view, append([]kit.Target{screenZone}, targets...)
	}
	spec.Footer, spec.Input, spec.Message = l.Hints(), input, nil
	room := m.frame.Workspace(spec)
	body, targets := l.View(m.styles, room.Width, room.Height)
	spec.Workspace = body
	view, frame := m.frame.Render(m.styles, spec)
	frame = slices.DeleteFunc(frame, func(t kit.Target) bool { return t.Rect.Y < room.Y+room.Height })
	targets = append([]kit.Target{{Rect: room, Zone: kit.ZoneDetail}}, kit.OffsetTargets(targets, room.X, room.Y)...)
	return view, append(targets, frame...)
}

package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// pointer gives a mouse event to the open page. The map takes every one, as it drags scroll bars and selects in text
// fields by itself; a click and a notch of the wheel come back for the page to act on.
func (m *model) pointer(msg tea.MouseMsg) tea.Cmd {
	res := m.mouse.Handle(msg)
	if release, ok := msg.(tea.MouseReleaseMsg); ok && !res.Menu {
		m.dashRelease(release)
	}
	switch f := m.focusedForm(); {
	case res.Menu:
		m.openRowMenu(res)
	case f != nil && f.Unfolded() && res.WheelSteps == 0 && (res.Handled || res.Missed):
		return m.formClick(res) // an open list of values closes on a click beside it
	case !res.Handled:
	case res.WheelSteps != 0:
		m.pageWheel(res)
	default:
		return m.click(res)
	}
	return nil
}

// bareMotion reports whether msg is the pointer moving with no button held, which is for hover and tooltip alone.
func bareMotion(msg tea.Msg) bool {
	motion, ok := msg.(tea.MouseMotionMsg)
	return ok && motion.Button == tea.MouseNone
}

// pointerMoved tells the highlight where the mouse events of msg leave the pointer. only reports that msg holds
// nothing to act on, and changed that the screen then needs another highlight.
func (m *model) pointerMoved(msg tea.Msg) (only, changed bool) {
	switch msg := msg.(type) {
	case kit.TooltipTick:
		return true, false
	case kit.InputBatch:
		only = true
		for _, one := range msg {
			o, c := m.pointerMoved(one)
			only, changed = only && o, changed || c
		}
		return only, changed
	case tea.MouseMsg:
		return m.hover.Move(m.mouse, msg)
	}
	return false, false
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
		return m.act(res.Action)
	case res.Tab != "":
		m.setPage(res.Area, res.Tab)
		m.zone = kit.ZoneSubtabs
	case res.Area != "":
		m.setArea(res.Area)
	}
	return nil
}

// rowsClick gives a click to the list of the open page. A click marks a row, and a double click does
// what enter does there.
func (m *model) rowsClick(res kit.MouseResult) tea.Cmd {
	if m.area == areaProjects {
		m.projectsClick(res)
		return nil
	}
	if v := m.shownDoctor(); v != nil {
		cmd, _ := v.Click(res)
		return cmd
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

// pageWheel gives the wheel to the open page while the pointer is over its content: it moves the mark or the
// focus, and rolls the overview of a project.
func (m *model) pageWheel(res kit.MouseResult) {
	switch {
	case res.Zone == kit.ZoneForm && m.onFormPage():
		m.formWheel(res.WheelSteps)
	case res.Zone != kit.ZoneRows:
	case m.doctorShown():
		m.hosts.doctor.Wheel(res.WheelSteps)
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

// codeList is the list of the open tab of the area Code.
func (m *model) codeList() *kit.List {
	switch m.tab {
	case tabCheck:
		return m.code.check.list
	case tabHistory:
		return m.code.hist.list
	}
	return m.code.list
}

// openList is the list the open page shows; nil where it shows none.
func (m *model) openList() *kit.List {
	if m.page() == onVault && m.vault.info.exists() {
		return m.vault.list
	}
	switch {
	case m.area == areaProjects && m.projects.open == "":
		return m.projects.list
	case m.area == areaProjects && m.tab == tabRecipes && m.shownTest() == nil:
		return m.projects.recipeList
	case m.area == areaTests && m.tests.log == nil:
		return m.tests.list
	case m.area == areaHosts && m.hosts.doctor == nil:
		return m.hosts.list
	case m.onAccessList():
		return m.access.list
	case m.area == areaCode:
		return m.codeList()
	}
	return nil
}

// drawList draws a list that has the focus in height rows below the head of its page, and keeps its click targets.
func (m *model) drawList(l *kit.List, room kit.Rect, head string, height int) string {
	l.SetFocused(true)
	top := strings.Count(head, "\n")
	rows, targets := l.View(m.styles, room.Width, height)
	if !m.can(actEnter) {
		for i := range targets {
			targets[i].Action = "" // a row that opens nothing does not offer enter
		}
	}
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

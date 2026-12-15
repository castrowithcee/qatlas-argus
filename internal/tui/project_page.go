package tui

import (
	"context"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// A project opened from the list has three pages: its overview here, its recipes in recipes.go and its settings
// in project_settings.go. They are tabs of the area Projects only while the project is open. Leaving the area
// closes the project, and the list keeps it marked, so the other areas follow it either way.

// titleMinRows is the height from which a page gives a line to the name of the project.
const titleMinRows = 12

// shown is the area as it is now: with the tabs of its open entry.
func (m *model) shown(a area) area {
	if a.ID == areaProjects && m.projects.open != "" {
		a.Tabs = a.entry
	}
	return a
}

// shownAreas are the areas for the frame.
func (m *model) shownAreas() []area {
	out := make([]area, len(m.areas))
	for i, a := range m.areas {
		out[i] = m.shown(a)
	}
	return out
}

// opened is the overview of the open project.
func (m *model) opened() (core.Overview, bool) { return m.overviewOf(m.projects.open) }

// openProject opens the page of the project with its tabs in focus.
func (m *model) openProject(id string) {
	m.projects.open, m.form = id, nil
	m.zone = kit.ZoneSubtabs
	m.showTab(tabProject)
}

// showTab shows a page of the open project as it is now. The caller has asked about unsaved changes.
func (m *model) showTab(tab kit.TabID) {
	m.message = nil
	m.tab, m.form, m.projects.offset = tab, nil, 0
	m.reloadLast()
}

// closeProject goes back to the list, where the project is still marked.
func (m *model) closeProject() {
	if m.projects.open == "" {
		return
	}
	m.message = nil
	m.projects.open, m.projects.last, m.projects.failed, m.form = "", nil, nil, nil
	m.tab, m.zone = "", kit.ZoneTabs
}

// projectBack leaves an ended test for the recipes, and the page for the list. A test that runs goes on.
func (m *model) projectBack() {
	if t := m.shownTest(); t != nil && t.handle == nil {
		m.test = nil
		m.reloadLast()
		return
	}
	m.closeProject()
}

// reloadLast reads the last run of each recipe of the open project and the open failures.
func (m *model) reloadLast() {
	v := m.projects
	last, err := runs.LatestByRecipe(context.Background(), m.store, v.open)
	if err != nil {
		m.fail(err)
		return
	}
	failed, err := runs.LatestFailed(context.Background(), m.store)
	if err != nil {
		m.fail(err)
		return
	}
	v.last, v.failed, v.now = last, failed, time.Now()
	m.fillRecipes()
}

// lastOfProject is the last run of the open project, also of a recipe it no longer has.
func (m *model) lastOfProject() (runs.Run, bool) {
	if len(m.projects.last) == 0 {
		return runs.Run{}, false
	}
	return m.projects.last[0], true
}

// lastText is the state of a run with its time so far, or with how long ago it ended.
func (m *model) lastText(r runs.Run) string {
	if r.Ended.IsZero() {
		return m.stateText(r) + " · " + clock(r.Duration(m.projects.now))
	}
	return m.stateText(r) + " · " + m.ago(m.projects.now.Sub(r.Ended))
}

// projectTitle is the line with the name of the open project over a page, and the room below it.
func (m *model) projectTitle(o core.Overview, room kit.Rect) (string, kit.Rect) {
	if room.Height < titleMinRows {
		return "", room
	}
	room.Y, room.Height = room.Y+1, room.Height-1
	return m.titleLine(kit.Escape(o.Name), room.Width) + "\n", room
}

// projectPage draws the open page of the project.
func (m *model) projectPage(o core.Overview, room kit.Rect) string {
	switch m.tab {
	case tabRecipes:
		return m.recipesWorkspace(o, room)
	case tabOptions:
		title, rest := m.projectTitle(o, room)
		return title + m.formWorkspace(rest)
	}
	return m.projectOverview(o, room)
}

// projectOverview draws what the project is, its last run, which opens, and what the automatic runs complain
// about. Where it does not fit, up, down and the wheel roll it.
func (m *model) projectOverview(o core.Overview, room kit.Rect) string {
	v := m.projects
	var lines []string
	for _, l := range m.projectLines(o) {
		for _, part := range kit.Wrap(kit.Escape(l), max(room.Width-2, 1)) {
			lines = append(lines, "  "+part)
		}
	}
	at, text := len(lines), m.text.Lookup(textLastNone)
	last, ran := m.lastOfProject()
	if ran {
		text = m.recipeText(last) + " · " + m.lastText(last)
	}
	lines = append(lines, m.styles.Row(kit.Escape(m.text.Lookup(textDetailLast, text)), room.Width, ran && m.zone == kit.ZoneRows))
	if o.Watch.Error != "" {
		for _, l := range kit.Wrap(kit.Escape(m.text.Lookup(textDetailWatchError, o.Watch.Error)), max(room.Width-2, 1)) {
			lines = append(lines, "  "+m.styles.Render(kit.StyleFail, l))
		}
	}
	body := room.Height
	if len(lines) > body {
		body = max(body-1, 1)
	}
	v.offset = max(min(v.offset, len(lines)-body), 0)
	v.more = v.offset+body < len(lines)
	shown := lines[v.offset:min(v.offset+body, len(lines))]
	targets := []kit.Target{{Rect: kit.Rect{Width: room.Width, Height: room.Height}, Zone: kit.ZoneRows}}
	if y := at - v.offset; ran && y >= 0 && y < len(shown) {
		targets = append(targets, kit.Target{Rect: kit.Rect{Y: y, Width: lipgloss.Width(lines[at]), Height: 1},
			Zone: kit.ZoneRows, Item: last.ID})
	}
	m.workTargets = kit.OffsetTargets(targets, room.X, room.Y)
	if hidden := len(lines) - len(shown); hidden > 0 {
		shown = append(shown[:len(shown):len(shown)], "  "+m.styles.Render(kit.StyleHint,
			m.styles.Truncate(m.text.Lookup(textDashMore, v.offset, hidden-v.offset), max(room.Width-2, 1))))
	}
	return strings.Join(shown, "\n")
}

// pageMove runs a key inside a page of the open project. Up from the top of the page leaves for its tabs.
func (m *model) pageMove(action kit.ActionID) {
	v, stays := m.projects, false
	switch {
	case m.tab == tabRecipes && m.shownTest() == nil:
		var id kit.ItemID
		id, stays = v.recipeList.Act(action)
		m.openLastOf(id)
	case m.tab == tabProject && action == actEnter:
		if last, ok := m.lastOfProject(); ok {
			m.openRun(last.ID)
		}
	case m.tab == tabProject && action == actDown && v.more:
		v.offset++
	case m.tab == tabProject && v.offset > 0 && action == actUp:
		v.offset--
		stays = true
	}
	if action == actUp && !stays {
		m.zone = kit.ZoneSubtabs
	}
}

// openLastOf opens the last run of the recipe of a row, if there is one.
func (m *model) openLastOf(row kit.ItemID) {
	if row == "" {
		return
	}
	if rec, ok := m.markedRecipe(); ok {
		if last, ran := m.lastOf(rec); ran {
			m.openRun(last.ID)
		}
	}
}

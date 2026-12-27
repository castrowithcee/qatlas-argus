package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The tabs of the areas: the pages of an open project in Projects, and those of Code and Settings.
const (
	tabRuns      kit.TabID  = "runs"
	tabFlaky     kit.TabID  = "flaky"
	areaProjects kit.AreaID = "projects"
	tabProject   kit.TabID  = "overview"
	tabRecipes   kit.TabID  = "recipes"
	tabOptions   kit.TabID  = "settings"
	areaCode     kit.AreaID = "code"
	tabFiles     kit.TabID  = "files"
	tabHistory   kit.TabID  = "history"
	tabCheck     kit.TabID  = "check"
	areaSettings kit.AreaID = "settings"
	tabGeneral   kit.TabID  = "general"
	tabBudget    kit.TabID  = "budget"
	tabData      kit.TabID  = "data"
	tabOffload   kit.TabID  = "offload"
	tabAccess    kit.TabID  = "git"
)

// area is an area of the interface. An area without tabs is one page; with tabs, each tab is a page of its own.
type area struct {
	kit.Area
	// entry are the tabs the area has only while one of its entries is open, as a project is; its page without
	// them is the list of the entries.
	entry []kit.Tab
	// empty is the text the page shows where it draws nothing.
	empty kit.TextID
	// work draws the open page into room, reading m.tab for the tab of an area with tabs; nil shows empty.
	work func(m *model, room kit.Rect) string
}

// areas are the areas of the interface in the order of the tab line. A new page is a new entry here, with its
// actions in keypages.go.
func areas() []area {
	return []area{
		{Area: kit.Area{ID: areaOverview, Title: textAreaOverview}, work: (*model).dashWorkspace},
		{Area: kit.Area{ID: areaProjects, Title: textAreaProjects}, entry: []kit.Tab{
			{ID: tabProject, Title: textAreaOverview}, {ID: tabRecipes, Title: textTabRecipes}, {ID: tabOptions, Title: textAreaSettings}},
			empty: textEmptyProjects, work: (*model).projectsWorkspace},
		{Area: kit.Area{ID: areaTests, Title: textAreaTests, Tabs: []kit.Tab{
			{ID: tabRuns, Title: textTabRuns}, {ID: tabFlaky, Title: textTabFlaky}}}, empty: textEmptyTests, work: (*model).testsWorkspace},
		{Area: kit.Area{ID: areaCode, Title: textAreaCode, Tabs: []kit.Tab{
			{ID: tabFiles, Title: textTabFiles}, {ID: tabHistory, Title: textTabHistory}, {ID: tabCheck, Title: textTabCheck}}}, work: (*model).codeWorkspace},
		{Area: kit.Area{ID: areaHosts, Title: textAreaHosts}, empty: textEmptyHosts, work: (*model).hostsWorkspace},
		{Area: kit.Area{ID: areaSettings, Title: textAreaSettings, Tabs: []kit.Tab{
			{ID: tabGeneral, Title: textTabGeneral}, {ID: tabBudget, Title: textTabBudget}, {ID: tabOffload, Title: textTabOffload},
			{ID: tabData, Title: textTabData},
			{ID: tabAccess, Title: textTabAccess}, {ID: tabVault, Title: textTabVault}}}, work: (*model).settingsWorkspace},
	}
}

func kitAreas(as []area) []kit.Area {
	out := make([]kit.Area, len(as))
	for i, a := range as {
		out[i] = a.Area
	}
	return out
}

// pageName names a page for the key table: the area, and the tab of an area with tabs.
func pageName(a kit.AreaID, t kit.TabID) string {
	if t == "" {
		return string(a)
	}
	return string(a) + "/" + string(t)
}

// pages names every page of as.
func pages(as []area) []string {
	var out []string
	for _, a := range as {
		if len(a.Tabs) == 0 {
			out = append(out, pageName(a.ID, ""))
		}
		for _, t := range slices.Concat(a.Tabs, a.entry) {
			out = append(out, pageName(a.ID, t.ID))
		}
	}
	return out
}

// page is the open page.
func (m *model) page() string { return pageName(m.area, m.tab) }

// pageKeys is the key table as the open page sees it.
func (m *model) pageKeys() *kit.Keymap { return m.keys.Page(m.page()) }

// areaKey hands a key of one area to that area; each ignores it elsewhere.
func (m *model) areaKey(action kit.ActionID) tea.Cmd {
	if m.area == areaHosts {
		return m.checksKey(action)
	}
	switch action {
	case actSort, actMark, actException, actFreeze, actLower:
		m.codeAction(action)
	case actPrune:
		return m.pruneKey()
	case actCheckAccess:
		return m.checkAccess()
	case actBack:
		switch m.area {
		case areaCode:
			m.codeAction(action)
		case areaSettings:
			return m.settingsAction(action)
		default:
			return m.testAction(action)
		}
	default:
		return m.testAction(action)
	}
	return nil
}

// testAction runs the keys of a test run in the areas Projects and Tests.
func (m *model) testAction(action kit.ActionID) tea.Cmd {
	if m.area == areaTests {
		switch action {
		case actBack:
			m.testsAction(action)
		case actStart:
			return m.startOrRepeat()
		case actCancel:
			m.openHostCancel()
		case actFetch:
			return m.fetchRunFiles()
		}
		return nil
	}
	if m.area != areaProjects {
		return nil
	}
	switch action {
	case actStart:
		return m.openStart()
	case actCancel:
		m.openCancel()
	case actBack:
		m.projectBack()
	}
	return nil
}

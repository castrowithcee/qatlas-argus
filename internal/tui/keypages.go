package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// The pages of the key table, as pageName names them. An action with pages acts there only and its key is free
// on every other page; an action without pages acts on every page. The moves, the answers of a dialog and the
// other standard actions of the kit stay without pages.
const (
	onOverview = string(areaOverview)
	onProjects = string(areaProjects)
	onSettings = string(areaSettings)
	onTests    = string(areaTests)
	onCode     = string(areaCode)
	onHosts    = string(areaHosts)
	// The pages of the area Settings, one per tab.
	onGeneral = onSettings + "/" + string(tabGeneral)
	onBudget  = onSettings + "/" + string(tabBudget)
)

// actionPages are the pages of the actions that do not act on every page.
var actionPages = map[kit.ActionID][]string{
	actAdd:    {onOverview, onProjects, onHosts},
	actRemove: {onProjects, onHosts, onCode},
	// Hosts is in the pages of both for the service dialog, which answers with them.
	actStart:     {onProjects, onTests, onHosts},
	actCancel:    {onProjects, onTests, onHosts},
	actJUnit:     {onProjects},
	actStatus:    {onProjects},
	actWatch:     {onProjects},
	actSave:      {onGeneral, onBudget},
	actSort:      {onCode},
	actHistory:   {onCode},
	actMark:      {onCode},
	actCheck:     {onCode},
	actLimit:     {onCode},
	actException: {onCode},
	actFreeze:    {onCode},
	actLower:     {onCode},
	actService:   {onHosts},
	actRestart:   {onHosts},
}

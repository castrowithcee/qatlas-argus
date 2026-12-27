package tui

import (
	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The pages of the key table, as pageName names them. An action with pages acts there only and its key is free
// on every other page; an action without pages acts on every page. The moves, the answers of a dialog and the
// other standard actions of the kit stay without pages. messagesScreen is the window of the messages, which has keys of
// its own like a page.
const (
	onOverview = string(areaOverview)
	onProjects = string(areaProjects)
	onSettings = string(areaSettings)
	onHosts    = string(areaHosts)
	// The pages of the area Tests, one per tab.
	onTests = string(areaTests) + "/" + string(tabRuns)
	onFlaky = string(areaTests) + "/" + string(tabFlaky)
	// The pages of an open project.
	onProject = onProjects + "/" + string(tabProject)
	onRecipes = onProjects + "/" + string(tabRecipes)
	onOptions = onProjects + "/" + string(tabOptions)
	// The pages of the area Code, one per tab.
	onFiles   = string(areaCode) + "/" + string(tabFiles)
	onHistory = string(areaCode) + "/" + string(tabHistory)
	onCheck   = string(areaCode) + "/" + string(tabCheck)
	// The pages of the area Settings, one per tab.
	onGeneral = onSettings + "/" + string(tabGeneral)
	onBudget  = onSettings + "/" + string(tabBudget)
	onData    = onSettings + "/" + string(tabData)
	onOffload = onSettings + "/" + string(tabOffload)
	onAccess  = onSettings + "/" + string(tabAccess)
)

// actionPages are the pages of the actions that do not act on every page.
var actionPages = map[kit.ActionID][]string{
	actAdd:            {onOverview, onProjects, onHosts, onAccess, onVault},
	actRemove:         {onProjects, onHosts, onCheck, onAccess, onVault, messagesScreen},
	actRemoveAll:      {messagesScreen},
	actStart:          {onRecipes, onTests},
	actCancel:         {onRecipes, onTests},
	actSave:           {onBudget, onData, onOffload, onAccess, onOptions, onVault},
	actPrune:          {onData},
	actCheckAccess:    {onAccess, onOptions},
	actSort:           {onFiles},
	actFetch:          {onTests},
	actMark:           {onHistory},
	actException:      {onCheck},
	actFreeze:         {onCheck},
	actLower:          {onCheck},
	actServiceStart:   {onHosts},
	actServiceStop:    {onHosts},
	actServiceRestart: {onHosts},
	actServiceSetup:   {onHosts},
	actReload:         {onHosts},

	doctorview.ActionRepair: {onHosts},
}

package tui

import (
	"slices"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// This file is the one place that says whether an action is possible now. The action overview and the bar
// both read it, so a new action needs an entry in the key table (keys.go), its pages (keypages.go), a case
// in can, and its texts.

// explains are the sentences of the actions where the kit has none or says something else.
var explains = map[kit.ActionID]kit.TextID{
	actMenu:  textExplainMenu,
	actStart: textExplainStart, actCancel: textExplainCancel, actSort: textExplainSort,
	actMark: textExplainMark, actPrune: textExplainPrune, actRemoveAll: textExplainRemoveAll,
	actCheckAccess: textExplainCheckAccess,
	actFetch:       textExplainFetch,
	actException:   textExplainException, actFreeze: textExplainFreeze, actLower: textExplainLower,
	actServiceStart: textExplainServiceStart, actServiceStop: textExplainServiceStop,
	actServiceRestart: textExplainServiceRestart, actServiceSetup: textExplainServiceSetup,
	actReload: textExplainDevice,

	doctorview.ActionRepair: textExplainRepair,
}

// pageText is what an action says on one page where its short name or sentence in the table is too general.
// An empty text keeps the one of the table.
type pageText struct{ label, explain kit.TextID }

// pageTexts are the texts of an action on the pages that name it differently. An action with such a text on a
// page counts as an action of that page, as the key of enter does, which has no page of its own.
var pageTexts = map[kit.ActionID]map[string]pageText{
	actAdd: {onAccess: {textHintAddAccess, textExplainAddAccess}, onOverview: {textHintAdd, textExplainAddProject}, onProjects: {textHintAdd, textExplainAddProject}, onHosts: {textHintAddHost, textExplainAddHost},
		onVault: {textHintAddValue, textExplainAddValue}},
	actRemove: {onAccess: {textHintRemoveAccess, textExplainRemoveAccess}, onProjects: {textHintRemove, textExplainRemoveProject}, onHosts: {textHintRemoveHost, textExplainRemoveHost}, onCheck: {textKeyUnexcept, textExplainUnexcept},
		onVault: {textHintRemoveValue, textExplainRemoveValue}},
	actEnter: {onAccess: {textHintChangeAccess, textExplainChangeAccess}, onOverview: {"", textExplainOpenRow}, onTests: {textHintLog, textExplainLog}, onFlaky: {textHintLog, textExplainFlakyRun}, onHosts: {textHintUse, textExplainUse},
		onProjects: {textHintProject, textExplainProject}, onProject: {textHintLastRun, textExplainProjectRun},
		onRecipes: {textHintLastRun, textExplainRecipeRun},
		onFiles:   {"", textExplainStepDown}, onHistory: {"", textExplainStepDown}, onCheck: {"", textExplainStepDown},
		onOptions: {"", textExplainForm}, onGeneral: {"", textExplainForm}, onBudget: {"", textExplainForm}, onData: {"", textExplainForm}, onOffload: {"", textExplainForm}},
	actCheckAccess: {onOptions: {"", textExplainCheckProject}},
	actStart:       {onTests: {"", textExplainStartHost}},
	actCancel:      {onTests: {"", textExplainCancelHost}},
}

// pageTextOf is the text of an action on the open page in its current state: enter opens a last run only from
// inside the page of a project, and from the lines above it leads down to the page.
// In Hosts the row of this device stands for its service.
func (m *model) pageTextOf(id kit.ActionID) pageText {
	if id == actRemove && m.area == areaHosts && m.onLocalRow() {
		return pageText{textKeyServiceRemove, textExplainServiceRemove}
	}
	page := m.page()
	if id == actEnter && page == onVault {
		return m.vaultEnterText()
	}
	if id == actEnter && page == onAccess && m.access.editing {
		return pageText{explain: textExplainForm}
	}
	if id == actEnter && m.zone != kit.ZoneRows && (page == onProject || page == onRecipes || page == onTests || page == onFlaky) {
		return pageText{explain: textExplainStepDown}
	}
	return pageTexts[id][page]
}

// onPage reports whether the key of a is free on the open page.
func (m *model) onPage(a kit.Action) bool {
	return len(a.Pages) == 0 || slices.Contains(a.Pages, m.page())
}

// explain is the sentence of a on the open page.
func (m *model) explain(a kit.Action) kit.TextID {
	if t := m.pageTextOf(a.ID).explain; t != "" {
		return t
	}
	return a.Explain
}

// pageSpecific reports whether a is an action of the open page, not one that acts everywhere.
func (m *model) pageSpecific(a kit.Action) bool {
	return len(a.Pages) > 0 || m.pageTextOf(a.ID) != pageText{}
}

// possible are the actions of the open page that do something in its current state and have a sentence, in
// the order of the key table. The moves and the answers of a dialog have no case in can and are not among them.
func (m *model) possible() []kit.Action {
	var out []kit.Action
	for _, a := range m.keys.Actions() {
		if a.SecondWayOf == "" && m.onPage(a) && m.explain(a) != "" && m.can(a.ID) {
			out = append(out, a)
		}
	}
	return out
}

// can reports whether the action does something on the open page in its current state. Whatever is not named
// here is not possible, so a key that only answers a dialog stays out of the bar and the overview.
func (m *model) can(id kit.ActionID) bool {
	switch id {
	case actQuit, actHelp, actMenu, actCommand, actInbox:
		return true
	case actUpdate:
		return m.updateReason() == ""
	case actBack:
		return m.canBack()
	}
	switch m.area {
	case areaOverview:
		return id == actEnter && len(m.dashRows()) > 0 || id == actAdd && m.dashEmpty()
	case areaProjects:
		return m.canInProjects(id)
	case areaTests:
		return m.canInTests(id)
	case areaCode:
		return m.canInCode(id)
	case areaHosts:
		return m.canInHosts(id)
	case areaSettings:
		return m.canInSettings(id)
	}
	return false
}

// canBack reports whether esc leads back out of a view of the open page.
func (m *model) canBack() bool {
	switch m.area {
	case areaProjects:
		return m.projects.open != ""
	case areaTests:
		return m.tests.log != nil || m.zone == kit.ZoneRows
	case areaHosts:
		return m.doctorShown()
	case areaCode:
		return m.zone == kit.ZoneRows
	case areaSettings:
		// esc asks before it drops changes, and leaves the form for the line above otherwise
		return m.formDirty() || m.zone == kit.ZoneRows || m.access.editing
	}
	return false
}

func (m *model) canInProjects(id kit.ActionID) bool {
	switch m.tab {
	case tabProject:
		_, ran := m.lastOfProject()
		return id == actEnter && (m.zone != kit.ZoneRows || ran)
	case tabRecipes:
		return m.canInRecipes(id)
	case tabOptions:
		return m.canInSettings(id)
	}
	o, marked := m.marked()
	switch id {
	case actAdd:
		return true
	case actEnter:
		return marked
	case actRemove:
		return marked && !m.testRuns(o.ID)
	}
	return false
}

// canInRecipes: enter steps down to the recipes, and there it and start act on the marked one. While a test
// stands in their place, only cancel does something.
func (m *model) canInRecipes(id kit.ActionID) bool {
	rec, marked := m.markedRecipe()
	marked = marked && m.zone == kit.ZoneRows && m.shownTest() == nil
	switch id {
	case actEnter:
		_, ran := m.lastOf(rec)
		return m.zone != kit.ZoneRows || marked && ran
	case actStart:
		return marked && m.startBlocked(rec) == ""
	case actCancel:
		return m.shownTest() != nil && m.test.handle != nil
	}
	return false
}

func (m *model) canInTests(id kit.ActionID) bool {
	if m.tab == tabFlaky {
		_, marked := m.markedFlaky()
		return id == actEnter && (m.zone != kit.ZoneRows || marked)
	}
	r, marked := m.markedRun()
	switch id {
	case actEnter:
		return m.zone != kit.ZoneRows || m.tests.log == nil && marked
	case actStart:
		return m.host != "" || marked && m.hostedRepeatable(r)
	case actCancel:
		return marked && m.cancellable(r)
	case actFetch:
		r, shown := m.shownRun()
		return shown && m.canFetch(r)
	}
	return false
}

// canInCode: enter steps down to the list of the tab, where it does nothing more.
func (m *model) canInCode(id kit.ActionID) bool {
	if id == actEnter {
		return m.zone != kit.ZoneRows
	}
	if m.code.project == "" {
		return false
	}
	frozen, violations := len(m.code.check.limits.Frozen), len(m.code.check.result.Violations)
	switch id {
	case actSort:
		return m.tab == tabFiles
	case actMark:
		_, _, ok := m.markedCommit()
		return m.tab == tabHistory && ok
	case actException:
		return m.tab == tabCheck
	case actRemove:
		return m.tab == tabCheck && len(m.code.check.limits.Exceptions) > 0
	case actFreeze:
		return m.tab == tabCheck && frozen == 0 && violations > 0
	case actLower:
		return m.tab == tabCheck && frozen > 0
	}
	return false
}

func (m *model) canInHosts(id kit.ActionID) bool {
	if v := m.hosts.doctor; v != nil {
		f, marked := v.Selected()
		return !v.Busy() && (id == actReload || id == doctorview.ActionRepair && marked && f.Repair != nil)
	}
	switch id {
	case actEnter, actAdd:
		return true
	case actReload:
		return m.onLocalRow()
	case actRemove:
		return !m.onLocalRow() || m.serviceReason(actServiceRemove) == ""
	case actServiceStart, actServiceStop, actServiceRestart, actServiceSetup:
		return m.onLocalRow() && m.serviceReason(id) == ""
	}
	return false
}

// canInSettings: enter steps the focus or acts in the focused field, save writes what the form holds changed.
func (m *model) canInSettings(id kit.ActionID) bool {
	if m.page() == onVault {
		return m.canInVault(id)
	}
	switch id {
	case actCheckAccess:
		return m.canCheck()
	case actAdd:
		return m.onAccessList()
	case actRemove:
		_, marked := m.markedAccess()
		return m.onAccessList() && marked
	case actEnter:
		_, marked := m.markedAccess()
		return !m.onAccessList() || m.zone != kit.ZoneRows || marked
	case actSave:
		return m.formDirty()
	case actPrune:
		return m.page() == onData && !m.cleaning
	}
	return false
}

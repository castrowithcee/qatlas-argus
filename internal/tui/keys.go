package tui

import (
	"slices"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The actions of the key table. A click on a target runs the same action as its key.
const (
	actQuit      = kit.ActionQuit
	actForceQuit = kit.ActionForceQuit
	actMenu      = kit.ActionMenu
	actActions   = kit.ActionActions
	actActionsF4 = kit.ActionActionsF4
	actHelp      = kit.ActionHelp
	actHelpF9    = kit.ActionHelpF9
	actCommand   = kit.ActionCommand
	actBack      = kit.ActionBack
	actSearch    = kit.ActionSearch
	actAdd       = kit.ActionNew
	actRemove    = kit.ActionDelete
	actSave      = kit.ActionSave
	actUpdate    = kit.ActionUpdate
	actInbox     = kit.ActionInbox
	// actReload opens the checks of this device and runs them again.
	actReload = kit.ActionReload

	actLeft        kit.ActionID = "left"
	actRight       kit.ActionID = "right"
	actUp          kit.ActionID = "up"
	actDown        kit.ActionID = "down"
	actPageUp      kit.ActionID = "page.up"
	actPageDown    kit.ActionID = "page.down"
	actFirst       kit.ActionID = "first"
	actLast        kit.ActionID = "last"
	actEnter       kit.ActionID = "enter"
	actOutline     kit.ActionID = "help.outline"
	actSuggestUp   kit.ActionID = "suggest.up"
	actSuggestDown kit.ActionID = "suggest.down"
	actConfirm     kit.ActionID = "confirm"
	actNo          kit.ActionID = "no"
	actNext        kit.ActionID = "next"
	actPrev        kit.ActionID = "prev"
	actToggle      kit.ActionID = "toggle"
	actStart       kit.ActionID = "test.start"
	actCancel      kit.ActionID = "test.cancel"
	actSort        kit.ActionID = "sort"
	actFetch       kit.ActionID = "test.fetch"
	actMark        kit.ActionID = "mark"
	actException   kit.ActionID = "check.except"
	actFreeze      kit.ActionID = "check.freeze"
	actLower       kit.ActionID = "check.lower"
	actPrune       kit.ActionID = "prune"
	// actCheckAccess asks Git servers whether the accesses work; it shares the key of starting a test.
	actCheckAccess kit.ActionID = "access.check"
	// actRemoveAll acts in the window of the messages only.
	actRemoveAll kit.ActionID = "messages.clear"

	// The steps of the service of this device. Removing has no key of its own: d removes what the marked row stands for.
	actServiceStart   kit.ActionID = "service.start"
	actServiceStop    kit.ActionID = "service.stop"
	actServiceRestart kit.ActionID = "service.restart"
	actServiceSetup   kit.ActionID = "service.setup"
	actServiceRemove  kit.ActionID = "service.remove"
)

// keyTable is the key table of the program, with the pages of its actions.
func keyTable() []kit.Action {
	act := func(id kit.ActionID, level kit.KeyLevel, help kit.TextID, keys ...string) kit.Action {
		return kit.Action{ID: id, Level: level, DefaultKeys: keys, Help: help}
	}
	shared := []kit.ActionID{actQuit, actForceQuit, actHelp, actHelpF9, actActions, actActionsF4, actMenu, actCommand, actBack, actSearch, actSave, actUpdate}
	var table []kit.Action
	std := map[kit.ActionID]kit.Action{}
	for _, a := range kit.StandardActions() {
		std[a.ID] = a
		if slices.Contains(shared, a.ID) {
			table = append(table, a)
		}
	}
	named := func(a kit.Action, help kit.TextID) kit.Action { a.Help = help; return a }
	second := func(a kit.Action, of kit.ActionID) kit.Action { a.SecondWayOf = of; return a }
	table = append(table,
		act(actLeft, kit.LevelMove, kit.TextKeyLeft, "left"),
		act(actRight, kit.LevelMove, kit.TextKeyRight, "right"),
		act(actUp, kit.LevelMove, kit.TextKeyUp, "up"),
		act(actDown, kit.LevelMove, kit.TextKeyDown, "down"),
		act(actPageUp, kit.LevelMove, kit.TextKeyPageUp, "pgup"),
		act(actPageDown, kit.LevelMove, kit.TextKeyPageDown, "pgdown"),
		act(actFirst, kit.LevelMove, kit.TextKeyFirst, "home"),
		act(actLast, kit.LevelMove, kit.TextKeyLast, "end"),
		act(actEnter, kit.LevelMove, textKeyOpen, "enter"),
		act(actToggle, kit.LevelMove, kit.TextKeyToggle, "space"),
		act(actNext, kit.LevelMove, textKeyZone, "tab"),
		act(actPrev, kit.LevelMove, textKeyZoneBack, "shift+tab"),
		second(act(actSuggestUp, kit.LevelCtrl, kit.TextKeyUp, "ctrl+p"), actUp),
		second(act(actSuggestDown, kit.LevelCtrl, kit.TextKeyDown, "ctrl+n"), actDown),
		act(actConfirm, kit.LevelConfirm, kit.TextKeyYes, "y"),
		act(actNo, kit.LevelConfirm, kit.TextKeyNo, "n"),
		named(std[actAdd], textKeyAdd),
		act(actStart, kit.LevelLetter, textKeyStart, "s"),
		act(actCancel, kit.LevelLetter, textKeyCancel, "x"),
		act(actSort, kit.LevelLetter, textKeySort, "s"),
		act(actFetch, kit.LevelLetter, textKeyFetch, "F"),
		act(actMark, kit.LevelLetter, textKeyMark, "b"),
		act(actException, kit.LevelLetter, textKeyException, "E"),
		act(actFreeze, kit.LevelLetter, textKeyFreeze, "F"),
		act(actLower, kit.LevelLetter, textKeyLower, "L"),
		act(actPrune, kit.LevelLetter, textKeyPrune, "p"),
		act(actCheckAccess, kit.LevelLetter, textKeyCheckAccess, "s"),
		act(actServiceStart, kit.LevelLetter, textKeyServiceStart, "s"),
		act(actServiceStop, kit.LevelLetter, textKeyServiceStop, "S"),
		act(actServiceRestart, kit.LevelCtrl, textKeyServiceRestart, "ctrl+r"),
		act(actServiceSetup, kit.LevelLetter, textKeyServiceSetup, "u"),
		named(std[actRemove], textKeyRemove),
		named(std[actReload], textKeyCheck),
		act(actOutline, kit.LevelHelp, kit.TextHelpOutline, "o"),
		doctorview.Actions()[0],
		kit.InboxAction(kit.LevelLetter, "M"),
		act(actRemoveAll, kit.LevelLetter, kit.TextInboxRemoveAll, "X"),
	)
	describe(table)
	return table
}

// describe gives the actions their pages and the sentences that explain them.
func describe(table []kit.Action) {
	for i := range table {
		table[i].Pages = actionPages[table[i].ID]
		for _, sentences := range []map[kit.ActionID]kit.TextID{explains, moveExplains} {
			if e, ok := sentences[table[i].ID]; ok {
				table[i].Explain = e
			}
		}
	}
}

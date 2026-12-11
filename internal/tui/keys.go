package tui

import (
	"slices"
	"strconv"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The actions of the key table. A click on a target runs the same action as its key.
const (
	actQuit      = kit.ActionQuit
	actForceQuit = kit.ActionForceQuit
	actHelp      = kit.ActionHelp
	actHelpF9    = kit.ActionHelpF9
	actBack      = kit.ActionBack
	actSearch    = kit.ActionSearch

	actArea     kit.ActionID = "area"
	actLeft     kit.ActionID = "left"
	actRight    kit.ActionID = "right"
	actUp       kit.ActionID = "up"
	actDown     kit.ActionID = "down"
	actPageUp   kit.ActionID = "page.up"
	actPageDown kit.ActionID = "page.down"
	actFirst    kit.ActionID = "first"
	actLast     kit.ActionID = "last"
	actEnter    kit.ActionID = "enter"
	actOutline  kit.ActionID = "help.outline"
	actTheme    kit.ActionID = "set.theme"
	actLanguage kit.ActionID = "set.language"
)

// keyTable is the key table of the program; the digits of actArea follow the number of areas.
func keyTable(areas int) []kit.Action {
	digits := make([]string, areas)
	for i := range digits {
		digits[i] = strconv.Itoa(i + 1)
	}
	act := func(id kit.ActionID, level kit.KeyLevel, help kit.TextID, keys ...string) kit.Action {
		return kit.Action{ID: id, Level: level, DefaultKeys: keys, Help: help}
	}
	shared := []kit.ActionID{actQuit, actForceQuit, actHelp, actHelpF9, actBack, actSearch}
	var table []kit.Action
	for _, a := range kit.StandardActions() {
		if slices.Contains(shared, a.ID) {
			table = append(table, a)
		}
	}
	return append(table,
		act(actArea, kit.LevelGlobal, textKeyArea, digits...),
		act(actLeft, kit.LevelMove, kit.TextKeyLeft, "left"),
		act(actRight, kit.LevelMove, kit.TextKeyRight, "right"),
		act(actUp, kit.LevelMove, kit.TextKeyUp, "up"),
		act(actDown, kit.LevelMove, kit.TextKeyDown, "down"),
		act(actPageUp, kit.LevelMove, kit.TextKeyPageUp, "pgup"),
		act(actPageDown, kit.LevelMove, kit.TextKeyPageDown, "pgdown"),
		act(actFirst, kit.LevelMove, kit.TextKeyFirst, "home"),
		act(actLast, kit.LevelMove, kit.TextKeyLast, "end"),
		act(actEnter, kit.LevelMove, kit.TextKeyEnter, "enter"),
		act(actTheme, kit.LevelLetter, textKeyTheme, "t"),
		act(actLanguage, kit.LevelLetter, textKeyLanguage, "l"),
		act(actOutline, kit.LevelHelp, kit.TextHelpOutline, "o"),
	)
}

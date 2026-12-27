package tui

import (
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// barHints name what the action bar offers: the actions of the open page that are possible now, the most important
// first, and the way back, which stays longest. What does not fit is in the action overview, as is what acts on every
// page. The form with the focus names what its field does and has its own bar to save.
func (m *model) barHints() []kit.Hint {
	var hints []kit.Hint
	f := m.focusedForm()
	if v := m.shownDoctor(); v != nil {
		// Back stays in the narrowest bar, as on every page; the list names it too.
		hints := slices.DeleteFunc(v.Hints(), func(h kit.Hint) bool { return h.Action == actBack })
		return append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack, Kind: kit.HintAlways})
	}
	if f != nil {
		if hints = f.Hints(); f.Unfolded() {
			return hints // back closes the open list
		}
	}
	for _, a := range m.possible() {
		if !m.pageSpecific(a) || f != nil && slices.Contains([]kit.ActionID{actEnter, actSave}, a.ID) {
			continue
		}
		hints = append(hints, kit.Hint{Action: a.ID, Label: m.label(a), Priority: m.barPlace(a.ID)})
	}
	if m.canBack() {
		hints = append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack, Kind: kit.HintAlways})
	}
	return hints
}

// label is the short name of a on the open page.
func (m *model) label(a kit.Action) kit.TextID {
	if l := m.pageTextOf(a.ID).label; l != "" {
		return l
	}
	return a.Help
}

// barPlace orders the actions of a page in the bar, the lowest first; those of one place keep the order of the key
// table. Removing stands last, so it is the first to leave a narrow bar.
func (m *model) barPlace(id kit.ActionID) int {
	switch id {
	case actSave:
		return 0
	case actStart:
		if m.area == areaProjects {
			return 0 // recipes are there to be started
		}
	case actEnter:
		if m.hasTabs() && m.zone != kit.ZoneRows {
			return 2 // it only steps down into the page
		}
	case actAdd:
		switch {
		case m.area == areaOverview:
			return 0 // offered while there is no project yet
		case m.area == areaHosts && m.onLocalRow():
			return 2 // the row of this device is about its service
		}
	case actRemove:
		return 3
	}
	return 1
}

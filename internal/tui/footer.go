package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// footerHints name the actions of the open page that are possible now and the fixed keys. Where the line runs
// short the commands go first, then the actions of the page, then menu and back, and help, the overview and quit
// stay: what does not fit is in the overview.
func (m *model) footerHints() []kit.Hint {
	var hints []kit.Hint
	if f := m.focusedForm(); f != nil {
		// the form names its own keys, save and back among them
		hints = f.Hints()
		return append(hints, m.fixedHints()...)
	}
	for _, a := range m.possible() {
		if !m.pageSpecific(a) {
			continue
		}
		label := a.Help
		if l := m.pageTextOf(a.ID).label; l != "" {
			label = l
		}
		priority := 1
		if a.ID == actAdd && m.area == areaHosts && m.onLocalRow() {
			priority = 2 // the steps of the service stay longer on its row
		}
		hints = append(hints, kit.Hint{Action: a.ID, Label: label, Priority: priority})
	}
	return append(hints, m.fixedHints()...)
}

// fixedHints are the keys every page shows: help, the overview, the menu, the commands, back where it leads back,
// and quit. The commands drop out before the actions of the page, as they are in the overview.
func (m *model) fixedHints() []kit.Hint {
	hints := []kit.Hint{
		{Action: actHelp, Label: kit.TextKeyHelp, Kind: kit.HintAlways},
		{Action: actActions, Label: kit.TextKeyActions, Kind: kit.HintAlways},
		{Action: actMenu, Label: kit.TextKeyMenu},
		{Action: actCommand, Label: kit.TextKeyCommands, Priority: 2}}
	if m.canBack() && m.focusedForm() == nil {
		hints = append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack})
	}
	return append(hints, kit.Hint{Action: actQuit, Label: kit.TextKeyQuit, Kind: kit.HintAlways})
}

package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// footerHints name the actions of the open page that are possible now and the fixed keys. Where the line runs
// short the actions of the page go first, then menu and back, and help, the overview and quit stay: what does
// not fit is in the overview.
func (m *model) footerHints() []kit.Hint {
	var hints []kit.Hint
	for _, a := range m.possible() {
		if !m.pageSpecific(a) {
			continue
		}
		label := a.Help
		if l := pageTexts[a.ID][m.page()].label; l != "" {
			label = l
		}
		hints = append(hints, kit.Hint{Action: a.ID, Label: label, Priority: 1})
	}
	hints = append(hints,
		kit.Hint{Action: actHelp, Label: kit.TextKeyHelp, Kind: kit.HintAlways},
		kit.Hint{Action: actActions, Label: kit.TextKeyActions, Kind: kit.HintAlways},
		kit.Hint{Action: actMenu, Label: kit.TextKeyMenu})
	if m.canBack() {
		hints = append(hints, kit.Hint{Action: actBack, Label: kit.TextKeyBack})
	}
	return append(hints, kit.Hint{Action: actQuit, Label: kit.TextKeyQuit, Kind: kit.HintAlways})
}

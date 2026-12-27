package tui

import (
	"embed"
	"io/fs"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

//go:embed help
var helpFiles embed.FS

// helpPages is the Markdown help of the interface, one folder per topic. A page names the screens it answers for.
func helpPages() fs.FS {
	pages, err := fs.Sub(helpFiles, "help")
	if err != nil {
		panic(err) // the folder is embedded above, so it exists
	}
	return newHelpTree(pages)
}

// commandsScreen is the screen ID of the command line.
const commandsScreen = "commands"

// helpStates are the states of a page that look or act differently, so each has a help page of its own. The first
// one that holds counts.
var helpStates = []struct {
	page, id string
	open     func(*model) bool
}{
	{onOverview, onOverview + "/empty", (*model).dashEmpty},
	{onRecipes, onRecipes + "/run", func(m *model) bool { return m.shownTest() != nil }},
	{onTests, onTests + "/log", func(m *model) bool { return m.tests.log != nil }},
	{onTests, onTests + "/host", func(m *model) bool { return m.host != "" }},
	{onHosts, doctorview.ScreenID, (*model).doctorShown},
}

// formScreen is the screen ID of the form of a page.
func formScreen(page string) string { return "form/" + page }

// screenIDs are the IDs of all screens, taken from the tables the interface draws from.
func screenIDs() []string {
	ids := []string{commandsScreen, messagesScreen}
	for _, a := range areas() {
		ids = append(ids, string(a.ID))
	}
	for _, p := range pages(areas()) {
		if !slices.Contains(ids, p) {
			ids = append(ids, p)
		}
		if _, ok := formPageOf(p); ok {
			ids = append(ids, formScreen(p))
		}
	}
	for _, s := range helpStates {
		ids = append(ids, s.id)
	}
	for _, d := range dialogs {
		ids = append(ids, d.screen())
	}
	return ids
}

// screens are the IDs of the open page, the most specific first: the form with the focus, the state, the tab, the area.
func (m *model) screens() []string {
	var ids []string
	if m.focusedForm() != nil {
		ids = append(ids, formScreen(m.page()))
	}
	for _, s := range helpStates {
		if s.page == m.page() && s.open(m) {
			ids = append(ids, s.id)
		}
	}
	return append(ids, m.page(), string(m.area))
}

// openHelp opens the help over the page. It closes on back and on its own key, and the line of its text that points to
// the action overview opens that.
func (m *model) openHelp() {
	h := m.newHelp()
	if h == nil {
		return
	}
	m.windows.Open(h, func(act kit.ActionID) (tea.Cmd, bool) {
		if act == actActions {
			m.openActions()
		}
		return nil, true
	})
}

// newHelp is the help on the open windows, the uppermost first, and the page below them; nil where it cannot open,
// and the toast then says why.
func (m *model) newHelp(windows ...string) *kit.Help {
	h, err := kit.NewHelp(kit.HelpSpec{
		Pages: helpPages(), Lang: uiprefs.Language(m.prefs.Language),
		Keys: kit.HelpKeys{Left: actLeft, Right: actRight, Up: actUp, Down: actDown, PageUp: actPageUp,
			PageDown: actPageDown, First: actFirst, Last: actLast, Back: actBack, Help: actHelp,
			Outline: actOutline, Enter: actEnter, Search: actSearch},
	}, m.keys, m.text)
	if err != nil {
		m.fail(err)
		return nil
	}
	h.OpenScreen(append(windows, m.screens()...)...)
	return h
}

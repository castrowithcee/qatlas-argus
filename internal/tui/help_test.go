package tui

import (
	"slices"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/helppages"
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tuitest"
)

func TestTheHelpCoversEveryScreen(t *testing.T) {
	err := helppages.CheckCoverage(helppages.Coverage{
		Pages: helpPages(), Screens: screenIDs(), Languages: []i18n.Lang{i18n.English, i18n.German},
		Placeholder: func(name string) bool {
			return slices.ContainsFunc(keyTable(), func(a kit.Action) bool { return string(a.ID) == name })
		},
	})
	if err != nil {
		t.Fatal(err)
	}
}

// openedHelp is the help on top of the screen, nil without one.
func (m *model) openedHelp() *kit.Help {
	if h, ok := m.windows.Top().(*kit.Help); ok {
		return h
	}
	return m.help
}

// TestTheHelpOpensOnEveryScreen opens the help on every page, state, form and dialog with the key that works there
// and closes it again, after which the screen is as it was, with what was typed.
func TestTheHelpOpensOnEveryScreen(t *testing.T) {
	set, err := helppages.Load(helpPages(), helppages.Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(t)
	seen := map[string]bool{}
	for _, s := range screens() {
		p := w.open(t, tuitest.Env{Width: 100, Height: 30, Language: i18n.English}, s)
		m := p.Model().(*model)
		key := "?"
		if m.shownInput() != kit.InputNavigation {
			p.Press("x")
			key = "f9"
		}
		for _, key := range slices.Compact([]string{key, "f9"}) {
			before, typed := m.view, m.typed()
			p.Press(key)
			h := m.openedHelp()
			if h == nil {
				t.Errorf("%s: %s opened no help:\n%s", s.id, key, ansi.Strip(m.view))
				continue
			}
			topic, page, ok := set.Screen(s.help())
			if gotTopic, got := h.Page(); !ok || gotTopic != topic.ID || got != page.Name {
				t.Errorf("%s: %s opened %s/%s, want the page of %q", s.id, key, gotTopic, got, s.help())
			}
			p.Press("esc")
			if m.openedHelp() != nil || m.view != before || m.typed() != typed {
				t.Errorf("%s: closing the help left another screen:\n%s", s.id, ansi.Strip(m.view))
			}
		}
		seen[s.help()] = true
	}
	for _, id := range neverShown(seen) {
		t.Errorf("no screen of the tests opens the help of %q", id)
	}
}

// neverShown are the screen IDs outside seen. An area with tabs is none: it always shows a tab, which has its own page.
func neverShown(seen map[string]bool) []string {
	return slices.DeleteFunc(screenIDs(), func(id string) bool {
		return seen[id] || slices.ContainsFunc(areas(), func(a area) bool { return string(a.ID) == id && len(a.Tabs) > 0 })
	})
}

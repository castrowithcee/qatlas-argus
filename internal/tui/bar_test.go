package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// clickHit clicks the first cell whose target match takes, and returns the command; false where there is none.
func clickHit(m *model, match func(kit.MouseResult) bool) (tea.Cmd, bool) {
	for y := range m.height {
		for x := range m.width {
			if match(m.mouse.Hit(x, y)) {
				return upd(m, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}), true
			}
		}
	}
	return nil, false
}

// clickButton clicks the button of id in the action bar.
func clickButton(m *model, id kit.ActionID) (tea.Cmd, bool) {
	return clickHit(m, func(r kit.MouseResult) bool { return r.Action == id && r.Item == "" && r.Zone == "" })
}

// clickRow opens the action overview and clicks the row of id.
func clickRow(m *model, id kit.ActionID) (tea.Cmd, bool) {
	pressKey(m, tea.KeyF4)
	return clickHit(m, func(r kit.MouseResult) bool { return r.Action == "" && strings.HasSuffix(r.Item, "K"+string(id)) })
}

// Each action of a page does the same by its key, by its button in the bar and by its row in the overview. A form
// with the focus shows its button to save itself.
func TestEveryActionOfAPageIsReachedByKeyAndByClick(t *testing.T) {
	// In a text field the letters are typed, so the actions without another key are not offered there.
	typing := pageState{"settings budget in a text field", func(t *testing.T) *model {
		m := newTestModel(t)
		openSettings(m, tabBudget, kit.ZoneRows)
		return m
	}}
	for _, st := range append(pageStates(), typing) {
		t.Run(st.name, func(t *testing.T) {
			build := func() *model {
				m := st.build(t)
				m.Update(tea.WindowSizeMsg{Width: 200, Height: 60})
				return m
			}
			first := build()
			for _, a := range first.possible() {
				if !first.pageSpecific(a) && a.ID != actBack {
					continue
				}
				m := build()
				want := outcome(m, upd(m, keyOf(a)))
				m = build()
				if cmd, ok := clickRow(m, a.ID); !ok || outcome(m, cmd) != want {
					t.Errorf("%q: the row of the overview (found %v) leads to\n%s, the key to\n%s", a.ID, ok, outcome(m, cmd), want)
				}
				m = build()
				cmd, ok := clickButton(m, a.ID)
				if ok && outcome(m, cmd) != want {
					t.Errorf("%q: the button leads to\n%s, the key to\n%s", a.ID, outcome(m, cmd), want)
				}
				if !ok && first.focusedForm() == nil {
					t.Errorf("%q has no button in the bar:\n%s", a.ID, screen(first))
				}
			}
		})
	}
}

// In the smallest terminal the bar keeps the way back, and what it leaves out is in the overview it keeps too.
func TestWhatLeavesTheBarIsInTheOverview(t *testing.T) {
	for _, st := range pageStates() {
		m := st.build(t)
		m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
		bar := barButtons(m)
		if !slices.Contains(bar, "actions") || slices.Contains(bar, "back") != m.canBack() {
			t.Errorf("%s: the bar %q, back %v", st.name, bar, m.canBack())
		}
		hints := m.barHints()
		pressKey(m, tea.KeyF4)
		for _, h := range hints {
			if h.Kind != kit.HintNavigation && !slices.Contains(actionsOf(m).Actions(), h.Action) {
				t.Errorf("%s: %q is not in the overview", st.name, h.Action)
			}
		}
	}
}

func TestTheBarOrdersTheActionsByTheirWeight(t *testing.T) {
	want := map[string][]string{
		"overview empty":                       {"add project", "open"},
		"overview filled":                      {"open"},
		"projects marked":                      {"open project", "add project", "remove project"},
		"recipes, one that ran":                {"start test", "last run", "back"},
		"recipes with the running test":        {"cancel test", "back"},
		"project settings changed":             {"save", "open", "back"},
		"tests on a host":                      {"show log", "start test", "cancel test", "back"},
		"code files":                           {"sort", "back"},
		"hosts service running":                {"use host", "stop", "restart", "set up", "add host", "remove"},
		"hosts service stopped":                {"use host", "start", "set up", "add host", "remove"},
		"hosts marked host":                    {"use host", "add host", "remove host"},
		"settings general changed in the form": {"choose", "back"},
	}
	for _, st := range pageStates() {
		order, ok := want[st.name]
		if !ok {
			continue
		}
		delete(want, st.name)
		m := st.build(t)
		m.Update(tea.WindowSizeMsg{Width: 200, Height: 60})
		if got := barButtons(m); !slices.Equal(got, append(order, "actions", "help")) {
			t.Errorf("%s: the bar holds %q, want %q", st.name, got, order)
		}
	}
	if len(want) != 0 {
		t.Errorf("no such pages: %v", want)
	}
}

package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// outside is the screen without the rows and columns a toast covers.
func outside(m *model, toast kit.Rect) string {
	var out []string
	for y, line := range strings.Split(screen(m), "\n") {
		if cells := []rune(line); y >= toast.Y && y < toast.Y+toast.Height {
			line = string(cells[:toast.X])
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// toastAt is the place of the toast on the screen.
func toastAt(t *testing.T, m *model) kit.Rect {
	t.Helper()
	var r kit.Rect
	for y := range m.height {
		for x := range m.width {
			if m.mouse.Hit(x, y).Item != kit.ItemToast {
				continue
			}
			if r.Width == 0 {
				r = kit.Rect{X: x, Y: y}
			}
			r.Width, r.Height = max(r.Width, x-r.X+1), y-r.Y+1
		}
	}
	if r.Width == 0 {
		t.Fatalf("no toast on:\n%s", screen(m))
	}
	return r
}

func TestAToastMovesNothingAndGoesByItself(t *testing.T) {
	m := shopModel(t)
	before := screen(m)
	m.say(kit.MessageResult, "The budget is saved.")
	m.refresh()
	at := toastAt(t, m)
	shown := outside(m, at)
	if !contains(screen(m), "✓ The budget is saved.") {
		t.Fatalf("no sentence on:\n%s", screen(m))
	}
	pass(m, kit.ToastDuration-time.Millisecond)
	m.refresh()
	toastAt(t, m)
	pass(m, time.Millisecond)
	m.refresh()
	if screen(m) != before || shown != outside(m, at) {
		t.Fatalf("the toast moved the page or stayed:\n%s", screen(m))
	}
}

func TestAnErrorStandsLongerThanAResult(t *testing.T) {
	m := shopModel(t)
	m.say(kit.MessageError, "no way")
	pass(m, kit.ToastDuration)
	m.refresh()
	toastAt(t, m)
	pass(m, toastLong)
	if m.toast.Active(m.now()) {
		t.Fatal("the error never goes")
	}
}

func TestAClickOnAToastClosesItAndReachesNothingBelow(t *testing.T) {
	for _, dialog := range []bool{false, true} {
		m := shopModel(t)
		if dialog {
			press(m, "d")
		}
		m.say(kit.MessageResult, "done")
		m.refresh()
		at, before := toastAt(t, m), standing(m)
		m.Update(tea.MouseClickMsg{X: at.X + 1, Y: at.Y + 1, Button: tea.MouseLeft})
		if m.toast.Text != "" || standing(m) != before {
			t.Fatalf("dialog %v: toast %q, %s, before: %s", dialog, m.toast.Text, standing(m), before)
		}
	}
}

func TestOneTickAtATimeMovesTheToast(t *testing.T) {
	m := shopModel(t)
	m.toasting = false
	if cmd := upd(m, tea.KeyPressMsg{Code: tea.KeyDown}); cmd != nil {
		t.Fatal("a tick without a toast")
	}
	m.say(kit.MessageResult, "done")
	if cmd := upd(m, tea.KeyPressMsg{Code: tea.KeyDown}); cmd == nil {
		t.Fatal("no tick with a toast")
	}
	if cmd := upd(m, tea.KeyPressMsg{Code: tea.KeyDown}); cmd != nil {
		t.Fatal("a second tick while one is on its way")
	}
	if cmd := upd(m, toastTickMsg{}); cmd == nil {
		t.Fatal("no next tick")
	}
	pass(m, kit.ToastDuration)
	if cmd := upd(m, toastTickMsg{}); cmd != nil {
		t.Fatal("the ticks go on without a toast")
	}
}

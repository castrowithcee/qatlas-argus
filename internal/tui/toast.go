package tui

import (
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	// toastTickEvery moves the bar of a toast and takes the toast off at its end.
	toastTickEvery = 200 * time.Millisecond
	// toastLong is how long a warning, an error and a result of more than toastShort characters stand.
	toastLong  = 10 * time.Second
	toastShort = 80
)

type toastTickMsg struct{}

// say shows a sentence about what just happened over the page, in place of the one that stands. A failure is also
// kept among the messages; a warning is only where warn reports it, since most of them are refusals that belong to
// the page.
func (m *model) say(kind kit.MessageKind, text string) {
	m.flash(kind, text)
	if kind == kit.MessageError {
		m.keep(kind, text)
	}
}

// warn is say for a warning that belongs to no page, which the messages keep.
func (m *model) warn(text string) {
	m.flash(kit.MessageWarning, text)
	m.keep(kit.MessageWarning, text)
}

// flash shows the toast alone, for what stays at its place on the page.
func (m *model) flash(kind kit.MessageKind, text string) {
	m.toast = kit.Toast{Kind: kind, Text: text, Shown: m.now()}
	if kind == kit.MessageWarning || kind == kit.MessageError || utf8.RuneCountInString(text) > toastShort {
		m.toast.Duration = toastLong
	}
}

func (m *model) fail(err error) { m.say(kit.MessageError, err.Error()) }

// hush takes the toast off.
func (m *model) hush() { m.toast = kit.Toast{} }

// toastCmd asks for the next tick while a toast stands and none is on its way.
func (m *model) toastCmd() tea.Cmd {
	if m.toasting || !m.toast.Active(m.now()) {
		return nil
	}
	m.toasting = true
	return tea.Tick(toastTickEvery, func(time.Time) tea.Msg { return toastTickMsg{} })
}

// closesToast reports whether msg is a click on the toast, which closes it and reaches nothing below.
func (m *model) closesToast(msg tea.Msg) bool {
	click, ok := msg.(tea.MouseClickMsg)
	return ok && click.Button == tea.MouseLeft && m.toast.Click(m.mouse.Hit(click.X, click.Y))
}

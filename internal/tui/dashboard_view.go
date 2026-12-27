package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	// dashLabelMin is what the first column keeps in a narrow terminal, and dashNoteMax the room it leaves for
	// the note; a longer note is cut.
	dashLabelMin = 12
	dashNoteMax  = 14
)

// dashLine is a drawn line; item is the key of its row or action what a click does, over the first width cells.
type dashLine struct {
	text   string
	item   string
	action kit.ActionID
	width  int
}

// markedDash keeps the mark on its row, or on the place the row had when it is gone.
func (m *model) markedDash(rows []dashRow) int {
	v := m.dash
	if len(rows) == 0 {
		return -1
	}
	i := slices.IndexFunc(rows, func(r dashRow) bool { return r.key == v.key })
	if i < 0 {
		i = min(v.idx, len(rows)-1)
	}
	v.key, v.idx = rows[i].key, i
	return i
}

// dashAction runs a key of the area Overview.
func (m *model) dashAction(action kit.ActionID) tea.Cmd {
	rows := m.dashRows()
	i := m.markedDash(rows)
	to := map[kit.ActionID]int{actUp: i - 1, actDown: i + 1, actPageUp: i - m.dash.page, actPageDown: i + m.dash.page,
		actFirst: 0, actLast: len(rows) - 1}
	switch n, moves := to[action]; {
	case action == actAdd && m.dashEmpty():
		m.openAdd()
	case i < 0:
	case action == actEnter:
		rows[i].open()
	case moves:
		i = min(max(n, 0), len(rows)-1)
		m.dash.key, m.dash.idx = rows[i].key, i
	}
	return nil
}

// dashWheel moves the mark and stops at the first and the last row.
func (m *model) dashWheel(steps int) {
	rows := m.dashRows()
	if i := m.markedDash(rows); i >= 0 {
		i = kit.WheelStep(i, len(rows), steps)
		m.dash.key, m.dash.idx = rows[i].key, i
	}
}

// dashClick marks the pressed row, which dashRelease opens.
func (m *model) dashClick(item string) {
	rows := m.dashRows()
	if i := slices.IndexFunc(rows, func(r dashRow) bool { return r.key == item }); i >= 0 {
		m.dash.key, m.dash.idx, m.dash.pressed = item, i, item
	}
}

// dashRelease opens the row the button was pressed on, unless the pointer left it. A row opens only then, so that a
// long press can ask for its menu.
func (m *model) dashRelease(at tea.MouseReleaseMsg) {
	item := m.dash.pressed
	m.dash.pressed = ""
	if item == "" || m.area != areaOverview || m.windows.Active() || m.mouse.Hit(at.X, at.Y).Item != item {
		return
	}
	rows := m.dashRows()
	if i := slices.IndexFunc(rows, func(r dashRow) bool { return r.key == item }); i >= 0 {
		rows[i].open()
	}
}

// dashWorkspace draws the sections one below the other. Where they do not fit, the page rolls with the marked row
// and its last line says how much is out of sight.
func (m *model) dashWorkspace(room kit.Rect) string {
	v := m.dash
	m.markedDash(m.dashRows())
	lines := m.dashLines(room.Width, true)
	if len(lines) > room.Height {
		lines = m.dashLines(room.Width, false)
	}
	body := room.Height
	if len(lines) > body {
		body = max(body-1, 1)
	}
	v.page = max(body-1, 1)
	v.scroll(lines, body)
	shown := lines[v.offset:min(v.offset+body, len(lines))]
	out := make([]string, len(shown))
	targets := []kit.Target{{Rect: kit.Rect{Width: room.Width, Height: room.Height}, Zone: kit.ZoneRows}}
	for i, l := range shown {
		out[i] = l.text
		if l.item != "" || l.action != "" {
			targets = append(targets, kit.Target{Rect: kit.Rect{Y: i, Width: l.width, Height: 1}, Zone: kit.ZoneRows, Item: l.item, Action: l.action, Menu: l.item != "", MenuHold: l.item != ""})
		}
	}
	if hidden := len(lines) - len(shown); hidden > 0 {
		out = append(out, "  "+m.styles.Render(kit.StyleHint, m.styles.Truncate(
			m.text.Lookup(textDashMore, v.offset, hidden-v.offset), max(room.Width-2, 1))))
	}
	m.workTargets = kit.OffsetTargets(targets, room.X, room.Y)
	return strings.Join(out, "\n")
}

// scroll moves the first drawn line only as far as the marked row needs to show, with the title above it.
func (v *dashView) scroll(lines []dashLine, body int) {
	at := max(slices.IndexFunc(lines, func(l dashLine) bool { return l.item != "" && l.item == v.key }), 0)
	top := at
	for top > 0 && lines[top-1].item == "" {
		top--
	}
	v.offset = max(min(v.offset, top), at-body+1)
	v.offset = max(min(v.offset, len(lines)-body), 0)
}

// dashLines are all lines of the page, with a blank line between the sections when spaced.
func (m *model) dashLines(width int, spaced bool) []dashLine {
	var lines []dashLine
	add := func(text string) { lines = append(lines, dashLine{text: text}) }
	if m.dash.err != "" {
		add("  " + m.styles.Render(kit.StyleFail, m.styles.Truncate(kit.Escape(m.text.Lookup(textDashError, m.dash.err)), max(width-2, 1))))
	}
	if m.dashEmpty() {
		for _, l := range kit.Wrap(m.text.Lookup(textDashEmpty), max(width-2, 1)) {
			add("  " + l)
		}
		button := "  " + m.styles.Button(kit.ButtonPrimary, m.text.Lookup(textDashAdd), false)
		lines = append(lines, dashLine{text: button, action: actAdd, width: lipgloss.Width(button)})
	}
	sections := m.dashSections()
	var all []dashRow
	for _, s := range sections {
		all = append(all, s.rows...)
	}
	label, word := dashColumns(all, width)
	for _, s := range sections {
		if spaced && len(lines) > 0 {
			add("")
		}
		add(m.titleLine(m.text.Lookup(s.title), width))
		if len(s.rows) == 0 {
			add("  " + m.styles.Render(kit.StyleHint, m.styles.Truncate(m.text.Lookup(s.empty), max(width-2, 1))))
		}
		for _, r := range s.rows {
			lines = append(lines, dashLine{text: m.dashRow(r, label, word, width), item: r.key, width: width})
		}
	}
	return lines
}

// titleLine is a title with a rule up to the right edge; the caller escapes data in it.
func (m *model) titleLine(title string, width int) string {
	title = m.styles.Truncate(title, max(width-2, 1))
	rule := strings.Repeat(m.styles.Glyph(kit.GlyphRule), max(width-cells(title)-3, 0))
	return "  " + m.styles.Render(kit.StyleTitle, title) + " " + m.styles.Render(kit.StyleHint, rule)
}

// dashColumns are the widths of the label and the state, the same in all sections. In a narrow terminal the label
// gives way, down to dashLabelMin, and the state takes no more than it needs, so the note behind it still shows.
func dashColumns(rows []dashRow, width int) (label, word int) {
	note := 0
	for _, r := range rows {
		label, word = max(label, cells(r.label)), max(word, cells(r.word))
		note = max(note, min(cells(r.note), dashNoteMax))
	}
	if room := width - 6 - word - note; room < label {
		return min(label, max(room, dashLabelMin)), 0
	}
	return label, word
}

func cells(text string) int { return lipgloss.Width(kit.Escape(text)) }

// dashRow draws one row; names, paths and errors are data, so they are escaped.
func (m *model) dashRow(r dashRow, label, word, width int) string {
	text := kit.Pad(m.styles.Truncate(kit.Escape(r.label), label), label) + "  " +
		kit.Pad(m.styles.Render(r.tone, kit.Escape(r.word)), word)
	if r.note != "" {
		text += "  " + m.styles.Render(kit.StyleHint, kit.Escape(r.note))
	}
	return m.styles.Row(text, width, r.key == m.dash.key)
}

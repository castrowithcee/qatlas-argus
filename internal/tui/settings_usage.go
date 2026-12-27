package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The rows the space used takes below the form of the page Data, and the least rows the form keeps above it.
const (
	usageLineCount = 2
	minFormRows    = 6
)

// usageMsg ends a measurement of the space that ran in the background.
type usageMsg struct {
	usage core.Usage
	err   error
}

// usageLines are the space the data takes, in total and by kind, in MB; a placeholder while nothing is measured.
func (m *model) usageLines(width int) []string {
	lines := make([]string, usageLineCount)
	if u := m.usage; u == nil {
		lines[0] = m.text.Lookup(textUsedMeasuring)
	} else {
		mb := func(n int64) string { return fmt.Sprintf("%.1f", float64(n)/(1<<20)) }
		lines[0] = m.text.Lookup(textUsedFirst, mb(u.Total()), mb(u.Logs), mb(u.Files))
		lines[1] = m.text.Lookup(textUsedRest, mb(u.Caches), mb(u.Repos), mb(u.Database))
	}
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, "…")
	}
	return lines
}

// usageRows are the rows below the form that the space used takes in a room of the height; a room too low for
// both holds the form only.
func usageRows(height int) int {
	if height < usageLineCount+minFormRows {
		return 0
	}
	return usageLineCount
}

// dataWorkspace is the page Data: the form of the settings, below it the space used.
func (m *model) dataWorkspace(room kit.Rect) string {
	rows := usageRows(room.Height)
	room.Height -= rows
	view := m.formWorkspace(room)
	if rows == 0 {
		return view
	}
	return view + "\n" + strings.Join(m.usageLines(room.Width), "\n")
}

// measureUsage starts a measurement when the page Data opened or a clean-up ended and none is running. It walks
// whole trees, so it runs in the background.
func (m *model) measureUsage() tea.Cmd {
	shown := m.page() == onData
	if shown && !m.onUsage {
		m.usageWanted = true
	}
	m.onUsage = shown
	if !shown || !m.usageWanted || m.measuring {
		return nil
	}
	m.usageWanted, m.measuring, m.usage = false, true, nil
	store := m.store
	return func() tea.Msg {
		u, err := store.Usage(context.Background())
		return usageMsg{u, err}
	}
}

// measured takes the outcome. A clean-up that ended meanwhile starts the next measurement.
func (m *model) measured(msg usageMsg) {
	m.measuring = false
	if msg.err != nil {
		m.fail(msg.err)
		return
	}
	m.usage = &msg.usage
}

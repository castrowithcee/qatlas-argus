package tui

import (
	"errors"
	"strings"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/overview"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/service"
)

// dashRow is a row of the overview: what it is about, its state in a word with a tone, a dimmed note, and open,
// which goes to where the row belongs. key is its identity, so the mark follows the row and not its place.
type dashRow struct {
	key               string
	label, word, note string
	tone              kit.TextStyle
	open              func()
}

// dashSection is a titled part of the overview; empty is its one line while it has no rows.
type dashSection struct {
	title, empty kit.TextID
	rows         []dashRow
}

// dashEmpty reports whether there is no project yet, so the page says what projects are for.
func (m *model) dashEmpty() bool { return len(m.dash.Projects) == 0 && m.dash.err == "" }

// dashSections are the sections in the order that matters most. The automatic runs stand only while one of their
// queries fails, as most projects have none. Without a project only those stand that have
// something to show.
func (m *model) dashSections() []dashSection {
	active := dashSection{textDashRunning, textDashNoRuns, m.runRows()}
	failed := dashSection{textDashFailed, textDashNoFailed, m.failedRows()}
	overLimit := dashSection{textDashCode, textDashCodeOK, m.codeRows()}
	hosts := dashSection{textAreaHosts, textEmptyHosts, m.hostRows()}
	if !m.dashEmpty() {
		sections := []dashSection{active, failed}
		if rows := m.flakyRows(); len(rows) > 0 {
			sections = append(sections, dashSection{title: textDashFlaky, rows: rows})
		}
		if rows := m.watchRows(); len(rows) > 0 {
			sections = append(sections, dashSection{title: textDashWatch, rows: rows})
		}
		return m.withAccessRows(append(sections, overLimit, hosts))
	}
	if len(active.rows) > 0 {
		return m.withAccessRows([]dashSection{active, hosts})
	}
	return m.withAccessRows([]dashSection{hosts})
}

// withAccessRows adds the Git accesses that need a look; without one there is no section.
func (m *model) withAccessRows(sections []dashSection) []dashSection {
	var rows []dashRow
	for _, a := range m.dash.Expiring {
		tone := kit.StyleWarn
		if days, _ := a.DaysLeft(m.dash.now); days < 0 {
			tone = kit.StyleFail
		}
		rows = append(rows, dashRow{key: "access:" + a.ID, label: a.Name, word: m.expiryWord(a, m.dash.now), note: a.Expires,
			tone: tone, open: func() { m.openAccessRow(a.ID) }})
	}
	if len(rows) == 0 {
		return sections
	}
	return append(sections, dashSection{title: textDashAccess, rows: rows})
}

// dashRows are the rows of all sections, which the keys move over.
func (m *model) dashRows() []dashRow {
	var rows []dashRow
	for _, s := range m.dashSections() {
		rows = append(rows, s.rows...)
	}
	return rows
}

func (m *model) runLabel(r runs.Run) string {
	if r.Project == "" {
		return m.recipeText(r) + m.onHostText(r) // the project was removed since
	}
	return r.Project + " " + m.styles.Glyph(kit.GlyphPathSeparator) + " " + m.recipeText(r) + m.onHostText(r)
}

func (m *model) runRows() []dashRow {
	v := m.dash
	var rows []dashRow
	for i, r := range append(v.Running[:len(v.Running):len(v.Running)], v.Waiting...) {
		tone := kit.StyleActive
		if i >= len(v.Running) {
			tone = kit.StyleText
		}
		rows = append(rows, dashRow{key: "run:" + r.ID, label: m.runLabel(r), word: m.stateText(r), note: clock(r.Duration(v.now)),
			tone: tone, open: func() { m.openRun(r.ID) }})
	}
	return rows
}

// failedRows names each recipe with its arguments, not its run, so the mark stays on it when it fails again.
func (m *model) failedRows() []dashRow {
	var rows []dashRow
	for _, f := range m.dash.Failed {
		word := m.stateText(f.Run)
		if res := f.Result; res != nil && res.Failed > 0 {
			word = m.text.Lookup(textDashFailedTests, res.Failed, res.Passed+res.Failed+res.Skipped)
		}
		rows = append(rows, dashRow{key: m.failedKey(f.Run), label: m.runLabel(f.Run), word: word,
			note: m.ago(m.dash.now.Sub(f.Run.Ended)), tone: kit.StyleFail, open: func() { m.openRun(f.Run.ID) }})
	}
	return rows
}

// failedKey is the identity of a failure: its project, recipe and host. A project that only the host knows has no
// ID here, so its name stands for it.
func (m *model) failedKey(r runs.Run) string {
	key := "failed:" + r.ProjectID + ":" + m.recipeText(r)
	if r.Host == "" {
		return key
	}
	if r.ProjectID == "" {
		key = "failed:" + r.Project + ":" + m.recipeText(r)
	}
	return strings.Join([]string{key, r.Host, r.HostInstance}, "@")
}

// watchRows are the projects whose last query of the remote failed, with the message.
func (m *model) watchRows() []dashRow {
	var rows []dashRow
	for _, p := range m.dash.WatchFailed() {
		rows = append(rows, dashRow{key: "watch:" + p.ID, label: p.Name, word: m.text.Lookup(stateTexts[runs.Failed]),
			note: p.Watch.Error, tone: kit.StyleFail, open: func() { m.openProjectRow(p.ID) }})
	}
	return rows
}

// codeRows are the projects that need a look: over a limit, gone, not readable, or not read yet.
func (m *model) codeRows() []dashRow {
	var rows []dashRow
	for _, p := range m.dash.Projects {
		row := dashRow{key: "code:" + p.ID, label: p.Name, open: func() { m.openCheck(p.ID) }}
		switch st := m.dash.code[p.ID]; {
		case st.State == "":
			row.word, row.tone = m.text.Lookup(textDashReading), kit.StyleHint
		case st.State == overview.CodeMissing:
			row.word, row.tone = m.text.Lookup(textDashMissing), kit.StyleWarn
		case st.State == overview.CodeFailed:
			row.word, row.note, row.tone = m.text.Lookup(textDashUnreadable), st.Err, kit.StyleFail
		case st.Violations > 0:
			row.word, row.tone = m.text.Lookup(textDashOver, st.Violations), kit.StyleWarn
		default:
			continue
		}
		rows = append(rows, row)
	}
	return rows
}

// hostRows are the service of this device and the registered hosts.
func (m *model) hostRows() []dashRow {
	rows := []dashRow{m.serviceRow()}
	for _, h := range m.hosts.hosts {
		st := m.hosts.status[h.Name]
		row := dashRow{key: "host:" + h.Name, label: h.Name, word: m.hostState(st), tone: kit.StyleWarn,
			open: func() { m.openHostRow("host:" + h.Name) }}
		switch {
		case st.reachable:
			row.tone, row.note = kit.StyleOK, m.versionNote(st.version)
		case !st.checked:
			row.tone = kit.StyleHint
		}
		rows = append(rows, row)
	}
	return rows
}

func (m *model) versionNote(version string) string {
	if version == "" {
		return ""
	}
	return m.text.Lookup(textServiceVersion, version)
}

// hostState is the state of a host in a word.
func (m *model) hostState(st hostStatus) string {
	switch {
	case st.reachable:
		return m.text.Lookup(textHostReachable)
	case st.incompatible:
		return m.text.Lookup(textHostIncompatible)
	case st.checked:
		return m.text.Lookup(textHostUnreachable)
	}
	return m.text.Lookup(textHostChecking)
}

// serviceRow is the service of this device, with the states the command line knows.
func (m *model) serviceRow() dashRow {
	v := &m.hosts.service
	row := dashRow{key: localItem, label: m.text.Lookup(textDashService), note: m.versionNote(v.status.Version), tone: kit.StyleHint,
		open: func() { m.openHostRow(localItem) }}
	var word kit.TextID
	switch {
	case v.ops == nil || errors.Is(v.err, service.ErrUnsupported):
		word = textDashUnsupported
	case v.err != nil:
		word, row.note, row.tone = textDashUnreadable, v.err.Error(), kit.StyleFail
	case !v.checked:
		word = textHostChecking
	case v.status.Running:
		word, row.tone = textServiceRunning, kit.StyleOK
	case v.status.ByHand:
		word, row.tone = textDashByHand, kit.StyleOK
	case v.status.Installed:
		word, row.tone = textServiceStopped, kit.StyleWarn
	default:
		word = textServiceNotInstalled
	}
	row.word = m.text.Lookup(word)
	return row
}

// ago is how long something is over, in its largest whole unit.
func (m *model) ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return m.text.Lookup(textAgoNow)
	case d < time.Hour:
		return m.text.Lookup(textAgoMinutes, int(d.Minutes()))
	case d < 24*time.Hour:
		return m.text.Lookup(textAgoHours, int(d.Hours()))
	}
	return m.text.Lookup(textAgoDays, int(d.Hours()/24))
}

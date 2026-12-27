package tui

import (
	"context"
	"strconv"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

const (
	// detailChanges is how many changed files the comparison names.
	detailChanges = 4
	// historyHeadRows and historyDetailRows are the rows above the list and below it.
	historyHeadRows   = 3
	historyDetailRows = 2 + detailChanges
)

// historyView is the state of the tab History: the recorded commits and the comparison of two of them.
type historyView struct {
	list    *kit.List
	commits []code.Commit
	// base is the commit that was marked as the older side; empty compares with the next older commit.
	base string
	// cmp is the comparison of the marked commit, read again when the pair changes.
	cmp    code.Comparison
	cmpKey string
	// err is why the comparison or the history could not be read.
	err string
}

func newHistoryList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColCommit},
			{Title: textColDate, Optional: true},
			{Title: textColLines, Right: true},
			{Title: textColCode, Right: true, Optional: true},
			{Title: textColComment, Right: true, Optional: true},
			{Title: textColShare, Right: true},
			{Title: textColSubject},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyHistory,
	}, m.keys, m.text)
}

// reloadHistory reads the recorded commits of the marked project.
func (m *model) reloadHistory() {
	h := m.code.hist
	h.commits, h.err, h.cmpKey, h.base = nil, "", "", ""
	if o, ok := m.marked(); ok {
		c, err := code.History(context.Background(), m.store, o.Project, 0)
		if err != nil {
			h.err = err.Error()
		}
		h.commits = c
	}
	items := make([]kit.ListItem, len(h.commits))
	for i, c := range h.commits {
		t := c.Total
		items[i] = kit.ListItem{ID: kit.ItemID(strconv.Itoa(i)), Cells: []string{shortID(c.ID), c.CommittedAt.Format("2006-01-02"),
			strconv.Itoa(t.Lines), strconv.Itoa(t.Code), strconv.Itoa(t.Comment), share(t.Ratio()), kit.Escape(c.Subject)}}
	}
	if err := h.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

func shortID(id string) string { return id[:min(len(id), 8)] }

// markedCommit is the commit the history list marks and the one before it in the list.
func (m *model) markedCommit() (cur code.Commit, older *code.Commit, ok bool) {
	h := m.code.hist
	id, sel := h.list.Selected()
	i, err := strconv.Atoi(string(id))
	if !sel || err != nil || i < 0 || i >= len(h.commits) {
		return code.Commit{}, nil, false
	}
	if i+1 < len(h.commits) {
		older = &h.commits[i+1]
	}
	return h.commits[i], older, true
}

// historyAction runs a key of the tab History.
func (m *model) historyAction(action kit.ActionID) {
	h := m.code.hist
	if action != actMark {
		m.codeMove(h.list, action)
		return
	}
	if cur, _, ok := m.markedCommit(); ok {
		if h.base == cur.ID {
			h.base = ""
		} else {
			h.base = cur.ID
		}
	}
}

// historyHead names the project and the base of the comparison.
func (m *model) historyHead() string {
	h := m.code.hist
	base := m.text.Lookup(textHistoryAuto)
	if h.base != "" {
		base = shortID(h.base)
	}
	return escapeLines([]string{
		m.text.Lookup(textCodeProject, m.code.project),
		m.text.Lookup(textHistoryCount, len(h.commits)),
		m.text.Lookup(textHistoryBase, base),
	})
}

// historyDetail compares the marked commit with the base or, without one, with the next older commit.
func (m *model) historyDetail() string {
	h := m.code.hist
	cur, older, ok := m.markedCommit()
	if !ok {
		return ""
	}
	from := h.base
	if from == "" && older != nil {
		from = older.ID
	}
	if from == "" || from == cur.ID {
		return escapeLines([]string{m.text.Lookup(textHistoryNothing, shortID(cur.ID))})
	}
	if key := from + ">" + cur.ID; key != h.cmpKey {
		h.cmpKey, h.err = key, ""
		o, _ := m.marked()
		c, err := code.Diff(context.Background(), m.store, o.Project, from, cur.ID)
		if err != nil {
			h.err = err.Error()
		}
		h.cmp = c
	}
	if h.err != "" {
		return escapeLines([]string{m.text.Lookup(textCodeError, h.err)})
	}
	f, t := h.cmp.From.Total, h.cmp.To.Total
	lines := []string{
		m.text.Lookup(textHistoryCompare, shortID(h.cmp.From.ID), shortID(h.cmp.To.ID), len(h.cmp.Changes)),
		m.text.Lookup(textHistoryDelta, t.Lines-f.Lines, t.Code-f.Code, t.Comment-f.Comment, t.Blank-f.Blank),
	}
	for i, ch := range h.cmp.Changes {
		if i == detailChanges {
			break
		}
		d := ch.Delta()
		lines = append(lines, m.text.Lookup(textHistoryChange, m.text.Lookup(statusTexts[ch.Status]), ch.Path, d.Lines, d.Code, d.Comment))
	}
	return escapeLines(lines)
}

// historyWorkspace is the content of the tab History: head, list and the comparison.
func (m *model) historyWorkspace(room kit.Rect) string {
	h := m.code.hist
	if h.err != "" && len(h.commits) == 0 {
		return m.historyHead() + "\n\n" + kit.Escape(m.text.Lookup(textCodeError, h.err))
	}
	listRows := max(room.Height-historyHeadRows-historyDetailRows-2, 3)
	return m.drawList(h.list, room, m.historyHead()+"\n\n", listRows) + "\n\n" + m.historyDetail()
}

// statusTexts names the states of a changed file.
var statusTexts = map[string]kit.TextID{code.StatusNew: textStatusNew, code.StatusRemoved: textStatusRemoved,
	code.StatusChanged: textStatusChanged}

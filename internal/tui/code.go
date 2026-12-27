package tui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// The area Code shows the files of the project that is marked in the area Projects.
const (
	// codeHeadRows and codeDetailRows are the rows above the list and below it.
	codeHeadRows   = 4
	codeDetailRows = 9
	// detailBlocks and detailFuncs are how many of the longest comments and functions the detail of a file names.
	detailBlocks = 3
	detailFuncs  = 2
)

// codeView is the state of the area Code.
type codeView struct {
	list *kit.List
	// project is the name of the project the report belongs to; empty before one was read.
	project string
	report  code.Report
	// err is why the project could not be read, as text of the system.
	err string
	// sortBy is the index of the sort key in code.SortKeys; the files start ordered by lines.
	sortBy int
	hist   *historyView
	check  *checkView
}

func newCodeList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColFile},
			{Title: textColTest},
			{Title: textColLines, Right: true},
			{Title: textColCode, Right: true, Optional: true},
			{Title: textColComment, Right: true, Optional: true},
			{Title: textColBlank, Right: true, Optional: true},
			{Title: textColShare, Right: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyCodeFiles,
	}, m.keys, m.text)
}

// reloadCode reads the files of the marked project. It runs when the area opens, as the files change without
// qargus. shortcut: the read blocks the interface, so a very large project stalls it; move it into a command
// when that hurts.
func (m *model) reloadCode() {
	v := m.code
	v.project, v.err, v.report = "", "", code.Report{}
	if o, ok := m.marked(); ok {
		v.project = o.Name
		r, err := code.Analyze(context.Background(), o.Path, "")
		if err != nil {
			v.err = err.Error()
		}
		v.report = r
	}
	m.fillCode()
	m.reloadHistory()
	m.reloadCheck()
}

// fillCode orders the files and shows them in the list.
func (m *model) fillCode() {
	v := m.code
	_ = code.SortFiles(v.report.Files, code.SortKeys[v.sortBy])
	items := make([]kit.ListItem, len(v.report.Files))
	for i, f := range v.report.Files {
		mark := ""
		if f.Test {
			mark = "x"
		}
		items[i] = kit.ListItem{ID: kit.ItemID(strconv.Itoa(i)), Cells: []string{f.Path, mark, strconv.Itoa(f.Lines),
			strconv.Itoa(f.Code), strconv.Itoa(f.Comment), strconv.Itoa(f.Blank), share(f.Ratio())}}
	}
	if err := v.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

// share is the comment share as percent; "-" where the file has no comment detection.
func share(ratio float64, ok bool) string {
	if !ok {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", ratio*100)
}

// codeAction runs a key of the area Code.
func (m *model) codeAction(action kit.ActionID) {
	if m.area != areaCode {
		return
	}
	own := []kit.ActionID{actSort, actMark, actException, actRemove, actFreeze, actLower}
	if slices.Contains(own, action) && !m.can(action) {
		return
	}
	switch {
	case action == actBack:
		if m.zone == kit.ZoneRows {
			m.zone = kit.ZoneSubtabs
		}
		return
	case m.tab == tabCheck:
		m.checkAction(action)
		return
	case m.tab == tabHistory:
		m.historyAction(action)
		return
	case action != actSort:
		m.codeMove(m.code.list, action)
		return
	}
	marked, had := m.markedFile()
	m.code.sortBy = (m.code.sortBy + 1) % len(code.SortKeys)
	m.fillCode()
	for i, f := range m.code.report.Files {
		if had && f.Path == marked.Path {
			m.code.list.Select(kit.ItemID(strconv.Itoa(i)))
		}
	}
}

// codeMove moves in the list of a tab; up at its top leads back to the line of the tabs.
func (m *model) codeMove(l *kit.List, action kit.ActionID) {
	if _, stays := l.Act(action); action == actUp && !stays {
		m.zone = kit.ZoneSubtabs
	}
}

// markedFile is the file the list marks.
func (m *model) markedFile() (code.File, bool) {
	id, ok := m.code.list.Selected()
	i, err := strconv.Atoi(string(id))
	if !ok || err != nil || i < 0 || i >= len(m.code.report.Files) {
		return code.File{}, false
	}
	return m.code.report.Files[i], true
}

// codeHead names the project, its sums and the order of the files.
func (m *model) codeHead() string {
	v, t := m.code, m.code.report.Total
	lines := []string{
		m.text.Lookup(textCodeProject, v.project),
		m.text.Lookup(textCodeTotals, t.Files, t.Lines, t.Code, t.Comment, t.Blank, share(t.Ratio())),
		m.text.Lookup(textCodeSorted, m.text.Lookup(sortTexts[code.SortKeys[v.sortBy]])),
		m.longestFunc(),
	}
	return escapeLines(lines)
}

// codeDetail describes the marked file and its longest comments; paths and comment texts are file content, so
// they are escaped.
func (m *model) codeDetail() string {
	f, ok := m.markedFile()
	if !ok {
		return ""
	}
	lang := f.Language
	if lang == code.Other {
		lang = m.text.Lookup(textLangOther)
	}
	if f.Test {
		lang += ", " + m.text.Lookup(textCodeTestFile)
	}
	lines := []string{
		m.text.Lookup(textCodeFile, f.Path, lang),
		m.text.Lookup(textCodeCounts, f.Lines, f.Code, f.Comment, f.Blank),
	}
	if len(f.Blocks) == 0 {
		lines = append(lines, m.text.Lookup(textCodeNoComments))
	} else {
		lines = append(lines, m.text.Lookup(textCodeLongest))
	}
	for i, b := range f.Blocks {
		if i == detailBlocks {
			break
		}
		lines = append(lines, m.text.Lookup(textCodeBlock, b.Start, b.End, b.Lines(), b.Preview))
	}
	return escapeLines(append(lines, m.funcLines(f)...))
}

// longestFunc names the longest function of the project, if the project has functions.
func (m *model) longestFunc() string {
	fs := m.code.report.LongestFuncs
	if len(fs) == 0 {
		return m.text.Lookup(textCodeFuncNone)
	}
	return m.text.Lookup(textCodeFuncHead, fs[0].Key(), fs[0].Lines(), fs[0].Complexity)
}

// funcLines lists the longest functions of a file, or says why it has none.
func (m *model) funcLines(f code.File) []string {
	if f.FuncErr != "" {
		return []string{m.text.Lookup(textCodeFuncErr, f.FuncErr)}
	}
	if len(f.Funcs) == 0 {
		return nil
	}
	fs := slices.Clone(f.Funcs)
	slices.SortStableFunc(fs, func(a, b code.Func) int { return b.Lines() - a.Lines() })
	lines := []string{m.text.Lookup(textCodeFuncs)}
	for _, fn := range fs[:min(len(fs), detailFuncs)] {
		lines = append(lines, m.text.Lookup(textCodeFunc, fn.Name, fn.Start, fn.End, fn.Lines(), fn.Complexity))
	}
	return lines
}

func escapeLines(lines []string) string {
	for i, l := range lines {
		lines[i] = kit.Escape(l)
	}
	return strings.Join(lines, "\n")
}

// codeWorkspace is the content of the open tab; on Files the head, the list and the detail of the marked file.
func (m *model) codeWorkspace(room kit.Rect) string {
	v := m.code
	if v.project == "" {
		return strings.Join([]string{"", m.text.Lookup(textEmptyCode)}, "\n")
	}
	if v.err != "" {
		return m.codeHead() + "\n\n" + kit.Escape(m.text.Lookup(textCodeError, v.err))
	}
	switch m.tab {
	case tabCheck:
		return m.checkWorkspace(room)
	case tabHistory:
		return m.historyWorkspace(room)
	}
	listRows := max(room.Height-codeHeadRows-codeDetailRows-2, 3)
	return m.drawList(v.list, room, m.codeHead()+"\n\n", listRows) + "\n\n" + m.codeDetail()
}

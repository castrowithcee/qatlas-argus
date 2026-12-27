package tui

import (
	"context"
	"slices"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// checkHeadRows are the rows above the list.
const checkHeadRows = 3

// detailNotices is how many notices the tab Check names.
const detailNotices = 3

// limitsPerLine is how many rules a line of the limits in force names.
const limitsPerLine = 3

// checkView is the state of the tab Check: the violations of the limits of the project.
type checkView struct {
	list   *kit.List
	limits code.Limits
	result code.Result
	// err is why the limits could not be read.
	err string
}

func newCheckList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColFile},
			{Title: textColRule},
			{Title: textColValue, Right: true},
			{Title: textColLimit, Right: true},
			{Title: textColOrigin, Optional: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyCheck,
	}, m.keys, m.text)
}

// reloadCheck checks the files of the report against the limits of the marked project. The files are already
// read by reloadCode, so the check does not read them twice.
func (m *model) reloadCheck() {
	v := m.code.check
	v.limits, v.result, v.err = code.Limits{}, code.Result{}, ""
	if o, ok := m.marked(); ok {
		l, err := code.ReadLimits(context.Background(), m.store, o.Project)
		if err != nil {
			v.err = err.Error()
		}
		v.limits = l
		v.result = code.Evaluate(m.code.report.Files, l)
	}
	m.fillCheck()
}

func (m *model) fillCheck() {
	v := m.code.check
	items := make([]kit.ListItem, len(v.result.Violations))
	for i, x := range v.result.Violations {
		items[i] = kit.ListItem{ID: kit.ItemID(strconv.Itoa(i)), Cells: []string{x.Path, x.Rule, strconv.Itoa(x.Value),
			x.Limit.String(), m.text.Lookup(originTexts[x.Origin])}}
	}
	if err := v.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

// markedViolation is the violation the list marks.
func (m *model) markedViolation() (code.Violation, bool) {
	id, ok := m.code.check.list.Selected()
	i, err := strconv.Atoi(string(id))
	vs := m.code.check.result.Violations
	if !ok || err != nil || i < 0 || i >= len(vs) {
		return code.Violation{}, false
	}
	return vs[i], true
}

// checkHead names the project, the outcome of the check and the size of the lists.
func (m *model) checkHead() string {
	v := m.code.check
	return escapeLines([]string{
		m.text.Lookup(textCodeProject, m.code.project),
		m.text.Lookup(textCheckSummary, len(v.result.Violations), len(v.result.Notices)),
		m.text.Lookup(textCheckFrozen, len(v.limits.Frozen), len(v.limits.Exceptions)),
	})
}

// checkDetail shows the limits in force and the notices; paths and reasons are file content or free text, so
// they are escaped.
func (m *model) checkDetail() string {
	v := m.code.check
	var parts []string
	for _, s := range v.limits.Settings {
		p := s.Rule + " " + s.Limit.String()
		if s.Origin == code.OriginProject {
			p += "*"
		}
		parts = append(parts, p)
	}
	var lines []string
	for i := 0; i < len(parts); i += limitsPerLine {
		id := textCheckLimitsMore
		if i == 0 {
			id = textCheckLimits
		}
		lines = append(lines, m.text.Lookup(id, strings.Join(parts[i:min(i+limitsPerLine, len(parts))], ", ")))
	}
	if slices.ContainsFunc(v.limits.Settings, func(s code.Setting) bool { return s.Origin == code.OriginProject }) {
		lines = append(lines, m.text.Lookup(textCheckNote))
	}
	lines = append(lines, m.text.Lookup(textCheckWhere))
	for i, n := range v.result.Notices {
		if i == detailNotices {
			lines = append(lines, m.text.Lookup(textCheckMore, len(v.result.Notices)-i))
			break
		}
		lines = append(lines, m.text.Lookup(textCheckNotice, n.Path, n.Rule, v.reasonOf(n.Path, n.Rule)))
	}
	return escapeLines(lines)
}

// reasonOf is the reason of the exception of a path and rule.
func (v *checkView) reasonOf(path, rule string) string {
	for _, e := range v.limits.Exceptions {
		if e.Path == path && e.Rule == rule {
			return e.Reason
		}
	}
	return ""
}

// checkWorkspace is the content of the area on the tab Check.
func (m *model) checkWorkspace(room kit.Rect) string {
	v := m.code.check
	if v.err != "" {
		return m.checkHead() + "\n\n" + kit.Escape(m.text.Lookup(textCodeError, v.err))
	}
	listRows := max(room.Height-checkHeadRows-codeDetailRows-2, 3)
	return m.drawList(v.list, room, m.checkHead()+"\n\n", listRows) + "\n\n" + m.checkDetail()
}

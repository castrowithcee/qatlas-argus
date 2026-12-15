package tui

import (
	"context"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/projectpath"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// detailRows is the room of the detail below the list of projects.
const detailRows = 10

// projectsView is the area Projects: the list, the detail of the marked project and the open dialog.
type projectsView struct {
	list     *kit.List
	overview []core.Overview
	dialog   *kit.Dialog
	// removing is the project the open dialog asks about; empty for the dialog that adds one.
	removing string
	// testDialog says which dialog of a test run is open, if any.
	testDialog int
	// hostDialog says which dialog of the hosts is open, if any; it comes before testDialog.
	hostDialog int
	// recipes caches the recipes read for each project id until the projects are read again.
	recipes map[string]core.Recipes
}

func newProjectList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColName},
			{Title: textColPath, Flex: true},
			{Title: textColGit, Optional: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Empty: textEmptyProjects,
	}, m.keys, m.text)
}

// reloadProjects reads the projects and what their directories show now.
func (m *model) reloadProjects() {
	all, err := m.store.Projects(context.Background())
	if err != nil {
		m.fail(err)
		return
	}
	m.projects.overview = m.projects.overview[:0]
	clear(m.projects.recipes)
	for _, p := range all {
		m.projects.overview = append(m.projects.overview, p.Overview())
	}
	m.fillList()
}

// fillList shows the overviews in the list.
func (m *model) fillList() {
	items := make([]kit.ListItem, len(m.projects.overview))
	for i, o := range m.projects.overview {
		items[i] = kit.ListItem{ID: kit.ItemID(o.ID), Cells: []string{o.Name, o.Path, m.gitText(o)}}
	}
	if err := m.projects.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

func (m *model) fail(err error) {
	m.message = &kit.Message{Kind: kit.MessageError, Text: err.Error()}
}

// gitText is the short state of the working tree; "" when the project is no Git working tree or is gone.
func (m *model) gitText(o core.Overview) string {
	g := o.Git
	switch {
	case g == nil:
		return ""
	case g.Branch == "":
		return strings.TrimSpace(m.text.Lookup(textGitDetached) + " " + g.Commit)
	}
	return strings.TrimSpace(g.Branch + " " + g.Commit)
}

// marked is the overview of the marked project.
func (m *model) marked() (core.Overview, bool) {
	id, ok := m.projects.list.Selected()
	if !ok {
		return core.Overview{}, false
	}
	for _, o := range m.projects.overview {
		if o.ID == string(id) {
			return o, true
		}
	}
	return core.Overview{}, false
}

// detail describes the marked project; folder and branch names are data, so they are escaped.
func (m *model) detail() string {
	o, ok := m.marked()
	if !ok {
		return ""
	}
	git := m.text.Lookup(textGitNone)
	if o.Git != nil {
		git = m.gitText(o)
		if o.Git.Commit == "" {
			git = strings.TrimSpace(git + " (" + m.text.Lookup(textGitNoCommit) + ")")
		}
	}
	runners := m.text.Lookup(textRunnersNone)
	if len(o.Runners) > 0 {
		runners = strings.Join(o.Runners, ", ")
	}
	lines := []string{
		m.text.Lookup(textDetailName, o.Name),
		m.text.Lookup(textDetailPath, o.Path),
		m.text.Lookup(textDetailGit, git),
		m.text.Lookup(textDetailRunners, runners),
	}
	junit := o.JUnit
	if junit == "" {
		junit = m.text.Lookup(textJUnitNone)
	}
	lines = append(lines, m.text.Lookup(textDetailJUnit, junit))
	if o.StatusCommand != "" {
		lines = append(lines, m.text.Lookup(textDetailStatus, o.StatusCommand))
	}
	lines = append(lines, m.watchLines(o.Watch)...)
	if !o.Exists {
		lines = append(lines, m.text.Lookup(textDetailMissing))
	}
	lines = append(lines, m.recipeLines(o, detailRows-len(lines))...)
	for i, l := range lines {
		lines[i] = kit.Escape(l)
	}
	return strings.Join(lines, "\n")
}

// projectsWorkspace is the content of the area: the list over the detail of the marked project.
func (m *model) projectsWorkspace(room kit.Rect) string {
	if m.test != nil {
		return m.testWorkspace(room)
	}
	listRows := max(room.Height-detailRows-1, 3)
	m.projects.list.SetFocused(true)
	rows, _ := m.projects.list.View(m.styles, room.Width, listRows)
	return rows + "\n\n" + m.detail()
}

// openAdd asks for the path of a directory, with the paths the file system offers.
func (m *model) openAdd() {
	paths := projectpath.NewSuggester(projectpath.Directories, "~/", "")
	suggest := func(typed string) []kit.Suggestion {
		var out []kit.Suggestion
		for _, p := range paths.Suggest(typed) {
			out = append(out, kit.Suggestion{Text: p, Continues: strings.HasSuffix(p, string(os.PathSeparator))})
		}
		return out
	}
	m.openDialog(kit.DialogSpec{
		Title: textAddTitle, Question: m.text.Lookup(textAddQuestion), Input: &kit.DialogInput{Suggest: suggest},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerAdd}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown, Complete: actNext, SuggestUp: actSuggestUp,
			SuggestDown: actSuggestDown},
	}, "")
}

func (m *model) openRemove() {
	o, ok := m.marked()
	if !ok {
		return
	}
	m.openDialog(kit.DialogSpec{
		Title: textRemoveTitle, Question: m.text.Lookup(textRemoveQuestion, o.Name),
		Consequence: m.text.Lookup(textRemoveConsequence),
		Answers:     []kit.Answer{{Action: actConfirm, Label: textAnswerRemove}, {Action: actBack, Label: textAnswerCancel}},
		Default:     actBack, Danger: actConfirm, CloseOutside: actBack,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, o.Name)
}

func (m *model) openDialog(spec kit.DialogSpec, removing string) {
	d, err := kit.NewDialog(spec, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.projects.dialog, m.projects.removing = d, removing
}

// dialogKey gives a key to the open dialog and acts on its answer.
func (m *model) dialogKey(msg tea.KeyPressMsg) tea.Cmd {
	pv := m.projects
	answer, _ := pv.dialog.Update(msg)
	if m.leaving != nil {
		return m.leaveAnswer(answer)
	}
	if pv.hostDialog == serviceDialog || pv.hostDialog == serviceCancelDialog {
		return m.serviceAnswer(answer)
	}
	if pv.hostDialog != noHostDialog {
		return m.hostDialogAnswer(answer)
	}
	if pv.testDialog != noTestDialog {
		return m.testDialogAnswer(answer)
	}
	switch answer {
	case actBack:
		pv.dialog = nil
	case actEnter:
		if _, err := m.store.AddProject(context.Background(), pv.dialog.Value(), ""); err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		pv.dialog = nil
		m.reloadProjects()
		if m.area == areaOverview {
			m.reloadDash()
		}
	case actConfirm:
		if _, err := m.store.RemoveProject(context.Background(), pv.removing); err != nil {
			m.fail(err)
		}
		pv.dialog = nil
		m.reloadProjects()
	}
	return nil
}

// drawDialog draws the dialog over the screen where it fits, else in the workspace with its keys in the footer.
func (m *model) drawDialog(spec kit.FrameSpec, screen string) (string, []kit.Target) {
	d := m.projects.dialog
	if view, targets, ok := d.Overlay(m.styles, screen, m.width, m.height, kit.Rect{Width: m.width, Height: m.height}); ok {
		return view, targets
	}
	spec.Footer, spec.Input, spec.Message = d.Hints(), d.Input(), nil
	room := m.frame.Workspace(spec)
	spec.Workspace, _ = d.View(m.styles, room.Width, room.Height)
	view, _ := m.frame.Render(m.styles, spec)
	return view, nil
}

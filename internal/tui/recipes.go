package tui

import (
	"context"
	"slices"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// recipeDetailRows is the room of the detail below the list of recipes.
const recipeDetailRows = 3

func newRecipeList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColRecipe},
			{Title: textColRunner},
			{Title: textColLast},
			{Title: textColAbout, Flex: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyRecipes,
	}, m.keys, m.text)
}

// recipesOf reads the recipes of a project once until the projects are read again; reading calls just, which
// should not run at every draw.
func (m *model) recipesOf(o core.Overview) core.Recipes {
	if r, ok := m.projects.recipes[o.ID]; ok {
		return r
	}
	var r core.Recipes
	if o.Exists && len(o.Runners) > 0 {
		r = o.Project.Recipes(context.Background())
	}
	m.projects.recipes[o.ID] = r
	return r
}

// fillRecipes shows the recipes of the open project in the list, with a note on a task runner that could not be
// read. It does nothing while another page is open, so just runs only for a person who looks at the recipes.
func (m *model) fillRecipes() {
	o, ok := m.opened()
	if !ok || m.tab != tabRecipes {
		return
	}
	r := m.recipesOf(o)
	items := make([]kit.ListItem, len(r.Recipes))
	for i, rec := range r.Recipes {
		last := m.text.Lookup(textLastNone)
		if run, ran := m.lastOf(rec); ran {
			last = m.recipeLast(rec, run)
		}
		items[i] = kit.ListItem{ID: kit.ItemID(strconv.Itoa(i)), Cells: []string{rec.Name, rec.Source, last, rec.Description}}
	}
	if err := m.projects.recipeList.SetItems(items); err != nil {
		m.fail(err)
	}
	var notes []string
	for _, n := range r.Notes {
		id := textNoteUnreadable
		if n.Reason == core.NoteMissing {
			id = textNoteMissing
		}
		notes = append(notes, m.text.Lookup(id, n.Source))
	}
	m.projects.recipeList.SetNote(strings.Join(notes, ". "), true)
}

// markedRecipe is the recipe the list marks.
func (m *model) markedRecipe() (core.Recipe, bool) {
	o, open := m.opened()
	id, ok := m.projects.recipeList.Selected()
	i, err := strconv.Atoi(string(id))
	if !open || m.tab != tabRecipes || !ok || err != nil || i < 0 || i >= len(m.recipesOf(o).Recipes) {
		return core.Recipe{}, false
	}
	return m.recipesOf(o).Recipes[i], true
}

// lastOf is the last run of a recipe of the open project.
func (m *model) lastOf(rec core.Recipe) (runs.Run, bool) {
	return runs.OfRecipe(m.projects.last, rec.Source, rec.Name)
}

// recipeLast is the last run of a recipe for its row: how many other failures of the recipe are still open, and
// the arguments of the run. recipeDetail has the whole.
func (m *model) recipeLast(rec core.Recipe, last runs.Run) string {
	text := m.lastText(last)
	if n := len(m.openFailures(rec, last)); n > 0 {
		text += " · " + m.text.Lookup(textRecipeOpen, n)
	}
	if args := m.argsCell(last); args != "" {
		text += " · " + args
	}
	return text
}

// openFailures are the open failures of a recipe of the open project other than its last run.
func (m *model) openFailures(rec core.Recipe, last runs.Run) []runs.Run {
	failed := runs.FailedOf(m.projects.failed, m.projects.open, rec.Source, rec.Name)
	return slices.DeleteFunc(failed, func(r runs.Run) bool { return r.ID == last.ID })
}

// hidden reports whether a recipe of just has the name of rec, so that a start by name never reaches rec.
func (m *model) hidden(rec core.Recipe) bool {
	o, _ := m.opened()
	for _, r := range m.recipesOf(o).Recipes {
		if r.Name == rec.Name {
			return r.Source != rec.Source
		}
	}
	return false
}

// recipesWorkspace is the page of the recipes: the test the interface started in the project, else the list over
// the detail of the marked recipe.
func (m *model) recipesWorkspace(o core.Overview, room kit.Rect) string {
	if t := m.shownTest(); t != nil {
		return m.runScreen(room, t.run, t.elapsed, t.files, t.lines)
	}
	title, rest := m.projectTitle(o, room)
	detail := m.recipeDetail(rest)
	l := m.projects.recipeList
	l.SetFocused(m.zone == kit.ZoneRows)
	list, targets := l.View(m.styles, rest.Width, rest.Height-len(detail))
	m.workTargets = kit.OffsetTargets(targets, rest.X, rest.Y)
	return title + strings.Join(append([]string{list}, detail...), "\n")
}

// recipeDetail says whole what the list may have cut, in at most half of the room: the arguments, the
// description, the last run where it had arguments or the room is low, where the list is narrow too, and the
// failures that are still open. All of it is data of the project, so it is escaped.
func (m *model) recipeDetail(room kit.Rect) []string {
	rec, ok := m.markedRecipe()
	if !ok {
		return nil
	}
	params := rec.Params
	if params == "" {
		params = m.text.Lookup(textParamsNone)
	}
	texts := []string{m.text.Lookup(textRecipeParams, params)}
	if rec.Description != "" {
		texts = append(texts, m.text.Lookup(textRecipeAbout, rec.Description))
	}
	if m.hidden(rec) {
		texts = append(texts, m.text.Lookup(textRecipeHidden))
	}
	low := room.Height < titleMinRows
	if last, ran := m.lastOf(rec); ran {
		var runTexts []string
		if low || len(last.Args) > 0 {
			runTexts = append(runTexts, m.text.Lookup(textDetailLast, m.recipeText(last)+" · "+m.lastText(last)))
		}
		for _, r := range m.openFailures(rec, last) {
			runTexts = append(runTexts, m.text.Lookup(textRecipeFailed, m.recipeText(r)+" · "+m.lastText(r)))
		}
		texts = append(runTexts, texts...)
	}
	var lines []string
	if !low {
		lines = append(lines, "")
	}
	for _, t := range texts {
		lines = append(lines, kit.Wrap(kit.Escape(t), max(room.Width, 1))...)
	}
	if !low {
		// The list keeps its height from one recipe to the next, unless a text is long.
		for len(lines) < recipeDetailRows+1 {
			lines = append(lines, "")
		}
	}
	return lines[:min(len(lines), room.Height/2)]
}

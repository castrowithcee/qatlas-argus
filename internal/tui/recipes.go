package tui

import (
	"context"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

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

// recipeLines describes the recipes and the runners that could not be read, at most room lines. The caller
// escapes them, as their content is data of the project.
func (m *model) recipeLines(o core.Overview, room int) []string {
	if !o.Exists || len(o.Runners) == 0 || room < 2 {
		return nil
	}
	r := m.recipesOf(o)
	lines := []string{m.text.Lookup(textDetailRecipes)}
	for _, n := range r.Notes {
		id := textNoteUnreadable
		if n.Reason == core.NoteMissing {
			id = textNoteMissing
		}
		lines = append(lines, "  "+m.text.Lookup(id, n.Source))
	}
	for _, rec := range r.Recipes {
		line := "  " + rec.Source + "  " + rec.Name
		if rec.Params != "" {
			line += " " + rec.Params
		}
		if rec.Description != "" {
			line += "  " + rec.Description
		}
		lines = append(lines, line)
	}
	if len(lines) == 1 {
		lines = append(lines, "  "+m.text.Lookup(textRecipesNone))
	}
	if len(lines) > room {
		more := len(lines) - room + 1
		lines = append(lines[:room-1], "  "+m.text.Lookup(textRecipesMore, more))
	}
	return lines
}

package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func newProjectShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show a project with its Git state, settings and the last run of each recipe",
		Long: "Show a project: its path, the branch and short commit when it is a Git working tree, the task runners\n" +
			"(just, make) found in its root, its settings, and its recipes with their last run. No recipe runs, no\n" +
			"Makefile is evaluated and nothing is fetched; just is only asked to list the recipes of a justfile.\n\n" +
			"The last run of a recipe is the newest one in whatever state, also running or waiting; show its output with\n" +
			"`qargus test log <id>`. JSON and TOON have a list recipes with source and name for each recipe and, where it\n" +
			"has run, last_run with id, state and started. The other formats have one line recipe for each with the same\n" +
			"values. A task runner whose recipes cannot be read has a note instead.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				last, err := runs.LatestByRecipe(c.Context(), s, p.ID)
				if err != nil {
					return err
				}
				f := program.Format()
				fields := append(projectFields(p), recipeFields(p.Recipes(c.Context()), last, f == output.FormatJSON || f == output.FormatTOON)...)
				return output.Encode(c.OutOrStdout(), f, output.Object{Fields: fields})
			})
		},
	}
}

func projectFields(p core.Project) []output.Field {
	o := p.Overview()
	fields := []output.Field{
		{Name: "name", Value: o.Name}, {Name: "path", Value: o.Path}, {Name: "created", Value: stamp(o.CreatedAt)},
		{Name: "exists", Value: o.Exists}, {Name: "git", Value: o.Git != nil},
	}
	if o.Git != nil {
		fields = append(fields, output.Field{Name: "branch", Value: o.Git.Branch}, output.Field{Name: "commit", Value: o.Git.Commit})
	}
	fields = append(fields, output.Field{Name: "runners", Value: strings.Join(o.Runners, ",")},
		output.Field{Name: "junit", Value: o.JUnit},
		output.Field{Name: "remote", Value: p.RemoteName()},
		output.Field{Name: "status_command", Value: p.StatusCommand})
	return append(fields, showWatch(p)...)
}

// recipeFields are the recipes with their last run: nested in one field where the format can nest, else one field
// with a scalar per recipe.
func recipeFields(r core.Recipes, last []runs.Run, nested bool) []output.Field {
	var list []any
	var lines []output.Field
	line := func(parts ...string) {
		lines = append(lines, output.Field{Name: "recipe", Value: strings.Join(parts, " ")})
	}
	for _, n := range r.Notes {
		list = append(list, map[string]any{"source": n.Source, "note": noteText(n)})
		line(noteText(n))
	}
	for _, rec := range r.Recipes {
		item := map[string]any{"source": rec.Source, "name": rec.Name}
		if run, ok := runs.OfRecipe(last, rec.Source, rec.Name); ok {
			item["last_run"] = map[string]any{"id": run.ID, "state": string(run.State), "started": stamp(run.Started)}
			line(rec.Source, rec.Name, string(run.State), stamp(run.Started), run.ID)
		} else {
			line(rec.Source, rec.Name, "never run")
		}
		list = append(list, item)
	}
	if nested {
		return []output.Field{{Name: "recipes", Value: list}}
	}
	return lines
}

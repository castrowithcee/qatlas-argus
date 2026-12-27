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
			"git_access_state, git_access_id, git_access_name and git_access_reason say which Git access the project\n" +
			"uses and why: none, assigned, matched, ambiguous or unusable. See `qargus help private-repositories`.\n\n" +
			"The last run of a recipe is the newest one in whatever state, also running or waiting; show its output with\n" +
			"`qargus test log <id>`. It may have tested only a part, so it comes with its arguments, and the open failures\n" +
			"of the recipe stay beside it: a failure is gone once the recipe has passed with the same arguments or without\n" +
			"any, see `qargus overview --help`.\n\n" +
			"JSON and TOON have a list recipes with source and name for each recipe and, where it has run, last_run and\n" +
			"the list open_failures, each run with id, args, state and started, and repeat_of, repeat and repeat_state\n" +
			"where it is a repeat or was repeated. The other formats have one line recipe for\n" +
			"each with the same values, the arguments after --, and one line open_failure for each failure that is not the\n" +
			"last run. Unknown arguments are left out of JSON and read " + runs.UnknownArgs + " in the other formats. A task\n" +
			"runner whose recipes cannot be read has a note instead.",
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
				failed, err := runs.LatestFailed(c.Context(), s)
				if err != nil {
					return err
				}
				access, err := s.GitAccessFor(c.Context(), p)
				if err != nil {
					return err
				}
				f := program.Format()
				fields := append(projectFields(p, f), selectionFields(access)...)
				fields = append(fields, recipeFields(p.ID, p.Recipes(c.Context()), last, failed, f)...)
				return output.Encode(c.OutOrStdout(), f, output.Object{Fields: fields})
			})
		},
	}
}

func projectFields(p core.Project, format output.Format) []output.Field {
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
		output.Field{Name: "status_command", Value: p.StatusCommand},
		output.Field{Name: "status_queued", Value: p.StatusQueued},
		output.Field{Name: "ports", Value: int64(p.Ports)},
		output.Field{Name: "repeat_failed", Value: p.RepeatFailed},
		output.Field{Name: "cleanup_recipe", Value: p.CleanupRecipe})
	fields = append(fields, offloadFields(p, format)...)
	return append(fields, showWatch(p, format)...)
}

// recipeFields are the recipes with their last run and open failures: nested in one field where the format can
// nest, else one field with a scalar per recipe and per open failure that is not the last run.
func recipeFields(projectID string, r core.Recipes, last, failed []runs.Run, f output.Format) []output.Field {
	var list []any
	var lines []output.Field
	line := func(name string, parts ...string) {
		lines = append(lines, output.Field{Name: name, Value: strings.Join(parts, " ")})
	}
	for _, n := range r.Notes {
		list = append(list, map[string]any{"source": n.Source, "note": noteText(n)})
		line("recipe", noteText(n))
	}
	for _, rec := range r.Recipes {
		item := map[string]any{"source": rec.Source, "name": rec.Name}
		run, ran := runs.OfRecipe(last, rec.Source, rec.Name)
		if ran {
			item["last_run"] = runItem(run, f != output.FormatJSON)
			line("recipe", runLine(run)...)
		} else {
			line("recipe", rec.Source, rec.Name, "never run")
		}
		var open []any
		for _, fail := range runs.FailedOf(failed, projectID, rec.Source, rec.Name) {
			open = append(open, runItem(fail, f != output.FormatJSON))
			if fail.ID != run.ID {
				line("open_failure", runLine(fail)...)
			}
		}
		item["open_failures"] = open
		list = append(list, item)
	}
	if f == output.FormatJSON || f == output.FormatTOON {
		return []output.Field{{Name: "recipes", Value: list}}
	}
	return lines
}

func runItem(r runs.Run, text bool) map[string]any {
	item := map[string]any{"id": r.ID, "args": runs.ArgsValue(r, text), "state": string(r.State), "started": stamp(r.Started)}
	for _, f := range runs.RepeatFields(r) {
		if f.Value != "" {
			item[f.Name] = f.Value
		}
	}
	return item
}

// runLine is a run in one line, with its arguments last, as the command line takes them.
func runLine(r runs.Run) []string {
	parts := []string{r.Runner, r.Recipe, string(r.State), stamp(r.Started), r.ID}
	if r.RepeatOf != "" {
		parts = append(parts, "repeat of", r.RepeatOf)
	}
	if r.Repeat != "" {
		parts = append(parts, "repeated as", r.Repeat, string(r.RepeatState))
	}
	if args, _ := runs.ArgsValue(r, true).(string); args != "" {
		parts = append(parts, "--", args)
	}
	return parts
}

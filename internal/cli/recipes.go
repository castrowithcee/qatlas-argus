package cli

import (
	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func newRecipesCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "recipes <project>",
		Short: "List the recipes of a project from its justfile and Makefile",
		Long: "List the recipes of a project: the public recipes of its justfile with their parameters and\n" +
			"description, and the explicit targets of its Makefile with the comment above them. A task runner that\n" +
			"cannot be read gets a row with a note instead. Reading runs no recipe and evaluates no Makefile.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				r := p.Recipes(c.Context())
				rows := make([]output.Row, 0, len(r.Recipes)+len(r.Notes))
				for _, n := range r.Notes {
					rows = append(rows, output.Row{"source": n.Source, "note": noteText(n)})
				}
				for _, rec := range r.Recipes {
					rows = append(rows, output.Row{"source": rec.Source, "name": rec.Name, "params": rec.Params, "description": rec.Description})
				}
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Collection{Columns: []string{"source", "name", "params", "description", "note"}, Rows: rows})
			})
		},
	}
}

func noteText(n core.Note) string {
	if n.Reason == core.NoteMissing {
		return n.Source + " is not installed or not on the search path; its recipes are not listed"
	}
	return n.Source + " could not read the file of the project; its recipes are not listed"
}

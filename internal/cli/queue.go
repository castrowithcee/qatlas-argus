package cli

import (
	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func newQueueCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "queue",
		Short: "Show the running and the waiting test runs",
		Long: "Show the test runs that run now and the ones that wait for a free place under the budget of this machine,\n" +
			"see `qargus test budget show`. The waiting runs come in the order they get their places; position 1 is next.\n" +
			"The position is 0 for a run that is running.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				list, err := runs.Queue(c.Context(), s)
				if err != nil {
					return err
				}
				rows := make([]output.Row, len(list))
				for i, r := range list {
					rows[i] = output.Row{"position": int64(r.Position), "id": r.ID, "project": r.Project, "recipe": r.Recipe,
						"state": string(r.State), "since": stamp(r.Started)}
				}
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Collection{Columns: []string{"position", "id", "project", "recipe", "state", "since"}, Rows: rows})
			})
		},
	}
}

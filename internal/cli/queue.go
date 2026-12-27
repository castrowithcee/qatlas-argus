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
			"The position is 0 for a run that is running. An automatic run that waits for the vault takes no place: it has\n" +
			"the reason vault-locked, no position in tables and position 0 in JSON (see `qargus help test-values`).\n" +
			"--host <name> shows the queue of a host (see `qargus host`).",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if host, ok := hostName(c); ok {
				return remoteList(c, program, host, true)
			}
			return withStore(func(s *core.Store) error {
				list, err := runs.Queue(c.Context(), s)
				if err != nil {
					return err
				}
				return output.Encode(c.OutOrStdout(), program.Format(), runs.QueueList(list, program.Format() != output.FormatJSON))
			})
		},
	}
}

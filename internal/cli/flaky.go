package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// flakyLimit is how many flaky tests the list shows without --limit.
const flakyLimit = 20

func newFlakyCommand(program *cobracli.Program) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "flaky [project]",
		Short: "Show the tests that failed and passed on the same commit",
		Long: "List the flaky tests of one project or of all, the latest failure first, at most --limit of them (default\n" +
			fmt.Sprint(flakyLimit) + "). A test is flaky when a run failed on it and another run of the same commit, the same state of the\n" +
			"target branch, the same recipe and the same arguments passed as a whole, also a run you started again\n" +
			"yourself. Where the failed run names no test, the recipe as a whole counts. count is the number of failed\n" +
			"runs, last the end of the latest one, failed_run that run and passed_run a run that passed. The list is\n" +
			"made of the stored runs, so entries disappear with them (see `qargus retention`). Runs in the project\n" +
			"directory are left out. Turn the repeat of failed runs on with `qargus project set --repeat-failed`.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if limit < 1 {
				return testFailure(fmt.Errorf("%w: --limit must be at least 1", core.ErrInvalid))
			}
			var f runs.FlakyFilter
			if len(args) == 1 {
				f.Project = args[0]
			}
			return withStore(func(s *core.Store) error {
				list, err := runs.FlakyTests(c.Context(), s, f)
				if err != nil {
					return testFailure(err)
				}
				total := len(list)
				list = list[:min(total, limit)]
				if err := output.Encode(c.OutOrStdout(), program.Format(), runs.FlakyList(list, program.Format() != output.FormatJSON)); err != nil {
					return err
				}
				if total > len(list) {
					_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: %d of %d flaky tests shown; --limit shows more\n", len(list), total)
				}
				return nil
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", flakyLimit, "show at most n tests")
	return cmd
}

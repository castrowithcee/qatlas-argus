package cli

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// resultFields are the fields of a result in the summary of a run; they are null where the run has none.
func resultFields(res *results.Result) []output.Field {
	f := []output.Field{{Name: "passed"}, {Name: "failed"}, {Name: "skipped"}, {Name: "format"}}
	if res != nil {
		f[0].Value, f[1].Value, f[2].Value, f[3].Value = res.Passed, res.Failed, res.Skipped, res.Format
	}
	return f
}

func newResultCommand(program *cobracli.Program) *cobra.Command {
	var failures bool
	cmd := &cobra.Command{
		Use:   "result <run>",
		Short: "Show how many tests of a run passed, failed or were skipped",
		Long: "Show the result qargus read at the end of a run: the number of tests that passed, failed or were\n" +
			"skipped. qargus reads JUnit XML files that match the pattern set with `qargus project set <name> --junit\n" +
			"<pattern>` and were written during the run, and `go test -json` events in the log. Where both are found\n" +
			"the JUnit files count. A run without either shows no numbers; its state still follows the exit code.\n" +
			"--failures lists the failed tests with their package or class instead, at most " + strconv.Itoa(results.MaxFailures) + " of them.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				r, err := runs.Get(c.Context(), s, args[0])
				if err != nil {
					return testFailure(err)
				}
				res, err := runs.Result(c.Context(), s, r.ID)
				if err != nil {
					return testFailure(err)
				}
				if failures {
					return encodeFailures(c, program, res)
				}
				fields := append([]output.Field{{Name: "id", Value: r.ID}, {Name: "project", Value: r.Project},
					{Name: "recipe", Value: r.Recipe}, {Name: "state", Value: string(r.State)}}, resultFields(res)...)
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: fields})
			})
		},
	}
	cmd.Flags().BoolVar(&failures, "failures", false, "list the failed tests instead of the counts")
	return cmd
}

func encodeFailures(c *cobra.Command, program *cobracli.Program, res *results.Result) error {
	var rows []output.Row
	if res != nil {
		for _, f := range res.Failures {
			rows = append(rows, output.Row{"suite": f.Suite, "name": f.Name})
		}
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: []string{"suite", "name"}, Rows: rows})
}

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

func newResultCommand(program *cobracli.Program) *cobra.Command {
	var failures bool
	cmd := &cobra.Command{
		Use:   "result <run>",
		Short: "Show how many tests of a run passed, failed or were skipped",
		Long: "Show the result qargus read at the end of a run: the number of tests that passed, failed or were\n" +
			"skipped. qargus reads JUnit XML files that match the pattern set with `qargus project set <name> --junit\n" +
			"<pattern>` and were written during the run, and `go test -json` events in the log. Where both are found\n" +
			"the JUnit files count. A run without either shows no numbers; its state still follows the exit code.\n" +
			"The fields files_* name the folder of the files the run kept (see `qargus help recipe-environment`).\n" +
			"The variables of the vault the run got are listed by name, never with a value.\n" +
			"A run this machine started on a host has the fields host and host_run, its id there; repeat is an id of the\n" +
			"host too. The files of such a run stay on the host until `qargus test fetch <run>` brings them: the fields\n" +
			"host_files* say what the host has, files_* what is on this machine. If its result is still due (state pending), the host is\n" +
			"asked for it first. A host before protocol 5 sends no names of failed tests.\n" +
			"--failures lists the failed tests with their package or class instead, at most " + strconv.Itoa(results.MaxFailures) + " of them.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				r, err := runs.Get(c.Context(), s, args[0])
				if err != nil {
					return testFailure(err)
				}
				r = settle(c, s, r, settleResultLimit)
				res, err := runs.Result(c.Context(), s, r.ID)
				if err != nil {
					return testFailure(err)
				}
				if failures {
					return encodeFailures(c, program, res)
				}
				text := program.Format() != output.FormatJSON
				fields := append([]output.Field{{Name: "id", Value: r.ID}, {Name: "project", Value: r.Project},
					{Name: "recipe", Value: r.Recipe}, {Name: "args", Value: runs.ArgsValue(r, text)},
					{Name: "state", Value: string(r.State)},
					{Name: "commit", Value: runs.CommitValue(r, text)}}, runs.TargetFields(r, text)...)
				fields = append(append(fields, runs.OriginField(r), runs.VariablesField(r, text)), runs.RepeatFields(r)...)
				fields = append(fields, runs.HostFields(r)...)
				fields = append(fields, runs.ResultFields(res)...)
				files, err := runs.Files(c.Context(), s, r.ID)
				if err != nil {
					return testFailure(err)
				}
				fields = append(append(fields, runs.FileFields(r, files, text)...), runs.HostFileFields(r, text)...)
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

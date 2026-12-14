package cli

import (
	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// exitViolation is the exit code of `code check` when a file breaks a limit.
const exitViolation = 3

func newCodeCheck(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "check <project>",
		Short: "Check the files of a project against its limits",
		Long: "Check every file of a project against the limits of its rules, see `code limits show`, and list each file\n" +
			"that is over its limit: path, rule, value, limit and where the limit comes from (default, project,\n" +
			"exception or frozen). The rules func-lines and func-complexity check each function of Go, Python and Ruby, and name it\n" +
			"<path>:<function> in the path column; a Go file that does not parse has no functions to check. The values\n" +
			"of Python and Ruby functions are approximations from indentation and keywords. An\n" +
			"exception for a path or function that no longer exists is listed as a notice and is no violation.\n" +
			"The rows have a kind column, violation or notice.\n\n" +
			"The report is complete on stdout, in the table and with --output json. qargus exits with 0 without a\n" +
			"violation and with 3 with one; 1 and 2 stay errors and usage errors. The check only reads: it needs no\n" +
			"clean working tree and changes nothing in the project.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			var res code.Result
			err := withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				res, err = code.Check(c.Context(), s, p)
				return failure(err)
			})
			if err != nil {
				return err
			}
			if err := output.Encode(c.OutOrStdout(), program.Format(), checkResult(res)); err != nil {
				return err
			}
			if len(res.Violations) == 0 {
				return nil
			}
			exit, err := cobracli.NewExit(exitViolation, nil)
			if err != nil {
				return err
			}
			return exit
		},
	}
}

// checkResult lists the violations, then the notices.
func checkResult(r code.Result) output.Collection {
	rows := make([]output.Row, 0, len(r.Violations)+len(r.Notices))
	for _, v := range r.Violations {
		rows = append(rows, output.Row{"kind": "violation", "path": v.Path, "rule": v.Rule, "value": v.Value,
			"limit": int(v.Limit), "origin": string(v.Origin)})
	}
	for _, n := range r.Notices {
		rows = append(rows, output.Row{"kind": "notice", "path": n.Path, "rule": n.Rule, "note": n.Message})
	}
	return output.Collection{Columns: []string{"kind", "path", "rule", "value", "limit", "origin", "note"}, Rows: rows}
}

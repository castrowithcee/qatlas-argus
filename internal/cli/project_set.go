package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func newProjectSet(program *cobracli.Program) *cobra.Command {
	var junit string
	cmd := &cobra.Command{
		Use:   "set <name> --junit <pattern>",
		Short: "Set where the JUnit XML files of a project are written",
		Long: "Set the pattern of the JUnit XML files a test run of the project writes, so qargus can count the tests\n" +
			"that passed, failed or were skipped. The pattern is relative to the project directory and uses / as\n" +
			"separator on every system; * ? and [...] match within one part, as in `reports/*.xml`. A pattern that\n" +
			"leaves the project is refused. An empty pattern (--junit \"\") clears it. Only files written during a\n" +
			"run are read.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if !c.Flags().Changed("junit") {
				return failure(fmt.Errorf("%w: nothing to set; give --junit", core.ErrInvalid))
			}
			return withStore(func(s *core.Store) error {
				p, err := s.SetJUnit(c.Context(), args[0], junit)
				if err != nil {
					return failure(err)
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
					{Name: "name", Value: p.Name}, {Name: "junit", Value: p.JUnit},
				}})
			})
		},
	}
	cmd.Flags().StringVar(&junit, "junit", "", "pattern of the JUnit XML files, relative to the project (empty clears it)")
	return cmd
}

package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func newProjectSet(program *cobracli.Program) *cobra.Command {
	var junit, remote string
	cmd := &cobra.Command{
		Use:   "set <name> [--junit <pattern>] [--remote <name>]",
		Short: "Set the JUnit pattern or the remote of a project",
		Long: "--junit sets the pattern of the JUnit XML files a test run of the project writes, so qargus can count the\n" +
			"tests that passed, failed or were skipped. The pattern is relative to the project directory and uses / as\n" +
			"separator on every system; * ? and [...] match within one part, as in `reports/*.xml`. A pattern that\n" +
			"leaves the project is refused. An empty pattern (--junit \"\") clears it. Only files written during a\n" +
			"run are read.\n\n" +
			"--remote sets the Git remote of the project whose branches and tags `qargus test run --commit` accepts\n" +
			"commits from (default origin). qargus reads the URL of the remote from the project and never writes into\n" +
			"the project. An empty name (--remote \"\") restores the default.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			setJUnit, setRemote := c.Flags().Changed("junit"), c.Flags().Changed("remote")
			if !setJUnit && !setRemote {
				return failure(fmt.Errorf("%w: nothing to set; give --junit or --remote", core.ErrInvalid))
			}
			return withStore(func(s *core.Store) error {
				p := core.Project{Name: args[0]}
				var err error
				if setJUnit {
					if p, err = s.SetJUnit(c.Context(), args[0], junit); err != nil {
						return failure(err)
					}
				}
				if setRemote {
					if p, err = s.SetRemote(c.Context(), args[0], remote); err != nil {
						return failure(err)
					}
				}
				fields := []output.Field{{Name: "name", Value: p.Name}}
				if setJUnit {
					fields = append(fields, output.Field{Name: "junit", Value: p.JUnit})
				}
				if setRemote {
					fields = append(fields, output.Field{Name: "remote", Value: p.RemoteName()})
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: fields})
			})
		},
	}
	cmd.Flags().StringVar(&junit, "junit", "", "pattern of the JUnit XML files, relative to the project (empty clears it)")
	cmd.Flags().StringVar(&remote, "remote", "", "Git remote that commits are tested from (empty restores origin)")
	return cmd
}

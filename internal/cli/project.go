package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

func newProjectCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Add, remove, list and show projects",
		Long: "A project is a directory on this machine that qargus works on. qargus keeps its records outside the\n" +
			"project and never changes the project.",
	}
	cmd.AddCommand(newProjectAdd(program), newProjectRemove(program), newProjectList(program), newProjectShow(program),
		newProjectSet(program))
	return cmd
}

// withStore opens the store for one command run.
func withStore(run func(s *core.Store) error) error {
	s, err := core.OpenStore()
	if err != nil {
		return err
	}
	defer s.Close()
	s.UseGitTokens(vault.New(s.Dir()))
	return run(s)
}

// failure turns an error of the core into a diagnostic with a next step.
func failure(err error) error {
	var setting *core.SettingError
	switch {
	case errors.As(err, &setting) && setting.Setting == core.SettingGitAccess && errors.Is(err, core.ErrNotFound):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), NextStep: "Run `qargus git-access list` to see the Git accesses."}
	case errors.As(err, &setting) && setting.Setting == core.SettingOffloadOrder && errors.Is(err, core.ErrNotFound):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), NextStep: "Run `qargus host list` to see the hosts."}
	case errors.Is(err, core.ErrNotFound):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), NextStep: "Run `qargus project list` to see the projects."}
	case errors.Is(err, core.ErrExists):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), NextStep: "Run `qargus project list` to see the projects.", Usage: true}
	case errors.Is(err, core.ErrInvalid):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), NextStep: "Correct the request and repeat it.", Usage: true}
	}
	return err
}

func stamp(t time.Time) string { return t.Format(time.RFC3339) }

func newProjectAdd(program *cobracli.Program) *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "add <path>",
		Short: "Add the directory at <path> as a project",
		Long: "Add an existing directory as a project. The name is the name of the directory unless --name is given.\n" +
			"The path is stored with symbolic links resolved.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				p, err := s.AddProject(c.Context(), args[0], name)
				if err != nil {
					return failure(err)
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
					{Name: "name", Value: p.Name}, {Name: "path", Value: p.Path}, {Name: "created", Value: stamp(p.CreatedAt)},
				}})
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "name of the project (default: the name of the directory)")
	return cmd
}

func newProjectRemove(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a project from qargus",
		Long:  "Remove the project from qargus. Only the entry goes: no file of the project is touched.",
		Args:  cobra.ExactArgs(1),
	}
	gate := program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.RunE = func(c *cobra.Command, args []string) error {
		return withStore(func(s *core.Store) error {
			p, err := s.FindProject(c.Context(), args[0])
			if err != nil {
				return failure(err)
			}
			q := fmt.Sprintf("Remove the project %q from qargus? Its files stay.", p.Name)
			return gate.Run(cobracli.Request{Question: q}, func() error {
				if _, err := s.RemoveProject(c.Context(), p.Name); err != nil {
					return failure(err)
				}
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Object{Fields: []output.Field{{Name: "removed", Value: p.Name}}})
			})
		})
	}
	return cmd
}

func newProjectList(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the projects",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				all, err := s.Projects(c.Context())
				if err != nil {
					return err
				}
				// The column shows only once a project has a status command, so other output stays as it was.
				columns, withStatus, withWatch := []string{"name", "path", "created"}, false, false
				for _, p := range all {
					withStatus = withStatus || p.StatusCommand != ""
					withWatch = withWatch || p.Watch.On() || p.Watch.Error != ""
				}
				if withStatus {
					columns = append(columns, "status_command")
				}
				if withWatch {
					columns = append(columns, "watch", "watch_error")
				}
				rows := make([]output.Row, len(all))
				for i, p := range all {
					rows[i] = output.Row{"name": p.Name, "path": p.Path, "created": stamp(p.CreatedAt), "status_command": p.StatusCommand,
						"watch": watchSummary(p.Watch), "watch_error": p.Watch.Error}
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: columns, Rows: rows})
			})
		},
	}
}

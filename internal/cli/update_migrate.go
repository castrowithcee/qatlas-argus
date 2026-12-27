package cli

import (
	"context"
	"errors"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"
	"github.com/castrowithcee/qatlas-kit/selfupdate"
	"github.com/castrowithcee/qatlas-kit/transition"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// updateCheckLimit bounds the self-check of the newly installed program. The update waits for it without a limit
// of its own, and an open vault waits 30 seconds for the handover.
var updateCheckLimit = 10 * time.Second

func newMigrateCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:    migrateCommand + " [previous-version]",
		Short:  "Run the transitions of this release for state that an earlier one wrote",
		Hidden: true,
		Long: "migrate is run by the self-update in the newly installed program after the files are replaced; the update\n" +
			"passes the version that was installed before as the optional argument. It runs every transition the log in\n" +
			"the data directory does not name yet, in order, and reports each on standard error. If one fails, every\n" +
			"transition of the run is taken back and the command ends with exit code 79, so that the update puts the\n" +
			"previous program back. A repeated run changes nothing more. After the transitions it checks what\n" +
			"`qargus doctor` checks and names errors and warnings on standard error; they never change the exit code.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, _ []string) error {
			err := core.RunTransitions(c.Context(), version, c.ErrOrStderr())
			if err == nil {
				ctx, cancel := context.WithTimeout(c.Context(), updateCheckLimit)
				defer cancel()
				// The checks only read; a database they cannot read yet would be the one problem they name. If this
				// fails, they name it.
				if dir, dirErr := core.DataDir(); dirErr == nil {
					_ = core.MigrateStore(ctx, dir)
				}
				reportProblems(ctx, c.ErrOrStderr())
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Object{Fields: []output.Field{{Name: "transitions", Value: len(core.Transitions)}}})
			}
			f := &cli.Failure{Code: output.CodeRuntime, Message: "update " + migrateCommand + ": " + err.Error(), Cause: err,
				NextStep: "Fix the cause named in the message, then run 'qargus update " + migrateCommand + "' again."}
			// Taken back, or failed before the first step began: the host is as before, so the previous program returns.
			var run *transition.RunError
			if !errors.Is(err, transition.ErrBackupsKept) && (!errors.As(err, &run) || run.RolledBack) {
				return &cobracli.Exit{Code: selfupdate.ExitTransitionReverted, Err: f}
			}
			return f
		},
	}
}

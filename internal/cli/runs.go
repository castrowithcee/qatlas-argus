package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func encodeRuns(c *cobra.Command, program *cobracli.Program, list []runs.Run) error {
	return output.Encode(c.OutOrStdout(), program.Format(), runs.List(list, time.Now(), program.Format() != output.FormatJSON))
}

func newStatusCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show which projects are testing now and for how long",
		Long: "List the runs that are running now, in all projects, the oldest first, with the time each has run so\n" +
			"far. A run whose qargus has ended without recording a result is shown as lost, not as running. A project's\n" +
			"failed query of its remote (see `qargus project set --help`) is told on standard error. --host <name>\n" +
			"shows the runs of a host (see `qargus host`).",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if host, ok := hostName(c); ok {
				return remoteList(c, program, host, false)
			}
			return withStore(func(s *core.Store) error {
				list, err := runs.Active(c.Context(), s)
				if err != nil {
					return testFailure(err)
				}
				if err := encodeRuns(c, program, list); err != nil {
					return err
				}
				return reportWatchErrors(c, s)
			})
		},
	}
}

// reportWatchErrors tells on standard error which projects have a failed query of their remote, so the table
// or JSON on standard output stays as it was.
func reportWatchErrors(c *cobra.Command, s *core.Store) error {
	all, err := s.Projects(c.Context())
	for _, p := range all {
		if p.Watch.Error != "" {
			fmt.Fprintf(c.ErrOrStderr(), "project %s: automatic runs: %s\n", p.Name, p.Watch.Error)
		}
	}
	return err
}

func newHistoryCommand(program *cobracli.Program) *cobra.Command {
	var recipe string
	var limit int
	cmd := &cobra.Command{
		Use:   "history [project]",
		Short: "Show earlier test runs with their state, duration and exit code",
		Long: "List test runs, the newest first, of one project or of all. --recipe keeps the runs of one recipe and\n" +
			"--limit the newest n runs (default " + fmt.Sprint(runs.DefaultLimit) + "). The log of a run is shown with `qargus test log <run>`.\n" +
			"args are the arguments of a run; JSON has them as a list, which is empty for none and null where they are\n" +
			"unknown, as for a run recorded before qargus kept them. The other formats show " + runs.UnknownArgs + " then.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if limit < 1 {
				return testFailure(fmt.Errorf("%w: --limit must be at least 1", core.ErrInvalid))
			}
			f := runs.Filter{Recipe: recipe, Limit: limit}
			if len(args) == 1 {
				f.Project = args[0]
			}
			return withStore(func(s *core.Store) error {
				list, err := runs.History(c.Context(), s, f)
				if err != nil {
					return testFailure(err)
				}
				return encodeRuns(c, program, list)
			})
		},
	}
	cmd.Flags().StringVar(&recipe, "recipe", "", "show only the runs of this recipe")
	cmd.Flags().IntVar(&limit, "limit", runs.DefaultLimit, "show only the newest n runs")
	return cmd
}

func newLogCommand(*cobracli.Program) *cobra.Command {
	var tail int
	var follow bool
	cmd := &cobra.Command{
		Use:   "log <run>",
		Short: "Show the log of a test run, also while it runs",
		Long: "Write the log of a run to standard output as the recipe wrote it. --tail shows only the last n lines\n" +
			"and reads only the end of the file, so a large log stays out of memory. --follow keeps writing what the\n" +
			"run adds and ends when the run has ended or on Ctrl+C. The log is output of the project and is not\n" +
			"filtered: it may hold control characters. --host <name> shows the log of a run on a host (see `qargus host`).",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if tail < 0 {
				return testFailure(fmt.Errorf("%w: --tail must not be negative", core.ErrInvalid))
			}
			if host, ok := hostName(c); ok {
				return remoteLog(c, host, args[0], tail, follow)
			}
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return withStore(func(s *core.Store) error {
				err := runs.WriteLog(ctx, s, args[0], tail, follow, c.OutOrStdout())
				if errors.Is(err, context.Canceled) {
					return nil
				}
				return testFailure(err)
			})
		},
	}
	cmd.Flags().IntVar(&tail, "tail", 0, "show only the last n lines (0 shows the whole log)")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "keep writing what the run adds until it has ended")
	return cmd
}

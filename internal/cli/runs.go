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

// settleLogLimit bounds how long `test log` fetches a log that is missing here, settleResultLimit how long
// `test result` asks for a result.
const (
	settleLogLimit    = time.Minute
	settleResultLimit = 5 * time.Second
)

func encodeRuns(c *cobra.Command, program *cobracli.Program, list []runs.Run) error {
	return output.Encode(c.OutOrStdout(), program.Format(), runs.List(list, time.Now(), program.Format() != output.FormatJSON))
}

func newStatusCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show which projects are testing now and for how long",
		Long: "List the runs that are running now, in all projects, the oldest first, with the time each has run so\n" +
			"far, then those a qargus of this machine follows on a host, with the host. A run whose qargus has ended\n" +
			"without recording a result is shown as lost, not as running. A project's failed query of its\n" +
			"remote (see `qargus project set --help`) is told on standard error. --host <name>\n" +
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
				onHosts, err := runs.FollowedOnHosts(c.Context(), s)
				if err != nil {
					return testFailure(err)
				}
				for _, r := range onHosts {
					if r.State == runs.Running {
						list = append(list, r)
					}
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
			"unknown, as for a run recorded before qargus kept them. The other formats show " + runs.UnknownArgs + " then.\n\n" +
			"Runs this machine started on a host (`--host`, see `qargus test run --help`) are listed too, with the host in\n" +
			"the column host, also for a project that only the host knows. Their state is pending while the result is due\n" +
			"because the command or the connection ended before the run; duration_ms is 0 then. qargus fetches the result\n" +
			"and the whole log when it next speaks to the host, with any command that takes --host, `qargus host list` or\n" +
			"`qargus overview`, and at once with `qargus test result <run>` and `qargus test log <run>`. A run its host no\n" +
			"longer knows becomes lost with the reason unknown-on-host. A host whose qargus speaks a protocol before 5\n" +
			"cannot send a result later, so such a run stays pending until the history is cleaned up.",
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
			"filtered: it may hold control characters. The log of a run this machine started on a host is kept here, at most\n" +
			"the first 64 MB of it, and is shown also while the host is off; what is missing is fetched first if the host\n" +
			"answers. --host <name> shows the log of any run on a host by the id it has there (see `qargus host`).",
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
				if r, err := runs.Get(ctx, s, args[0]); err == nil {
					settle(c, s, r, settleLogLimit)
				}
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

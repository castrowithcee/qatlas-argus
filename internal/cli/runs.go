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

// runColumns are the columns of every list of runs.
var runColumns = []string{"id", "project", "recipe", "runner", "state", "exit_code", "started", "duration_ms", "log"}

func runRow(r runs.Run, now time.Time) output.Row {
	var code any
	if r.ExitCode != nil {
		code = *r.ExitCode
	}
	return output.Row{"id": r.ID, "project": r.Project, "recipe": r.Recipe, "runner": r.Runner, "state": string(r.State),
		"exit_code": code, "started": stamp(r.Started), "duration_ms": r.Duration(now).Milliseconds(), "log": r.Log}
}

func encodeRuns(c *cobra.Command, program *cobracli.Program, list []runs.Run) error {
	now := time.Now()
	rows := make([]output.Row, len(list))
	for i, r := range list {
		rows[i] = runRow(r, now)
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: runColumns, Rows: rows})
}

func newStatusCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show which projects are testing now and for how long",
		Long: "List the runs that are running now, in all projects, the oldest first, with the time each has run so\n" +
			"far. A run whose qargus has ended without recording a result is shown as lost, not as running.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				list, err := runs.Active(c.Context(), s)
				if err != nil {
					return testFailure(err)
				}
				return encodeRuns(c, program, list)
			})
		},
	}
}

func newHistoryCommand(program *cobracli.Program) *cobra.Command {
	var recipe string
	var limit int
	cmd := &cobra.Command{
		Use:   "history [project]",
		Short: "Show earlier test runs with their state, duration and exit code",
		Long: "List test runs, the newest first, of one project or of all. --recipe keeps the runs of one recipe and\n" +
			"--limit the newest n runs (default " + fmt.Sprint(runs.DefaultLimit) + "). The log of a run is shown with `qargus test log <run>`.",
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
			"filtered: it may hold control characters.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if tail < 0 {
				return testFailure(fmt.Errorf("%w: --tail must not be negative", core.ErrInvalid))
			}
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return withStore(func(s *core.Store) error {
				err := writeLog(ctx, c, s, args[0], tail, follow)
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

func writeLog(ctx context.Context, c *cobra.Command, s *core.Store, id string, tail int, follow bool) error {
	r, err := runs.Get(ctx, s, id)
	if err != nil {
		return err
	}
	out := c.OutOrStdout()
	var from int64
	switch {
	case tail > 0:
		lines, off, err := runs.TailAt(r.Log, tail)
		if err != nil {
			return err
		}
		for _, l := range lines {
			if _, err := fmt.Fprintln(out, l); err != nil {
				return err
			}
		}
		from = off
	case follow:
	default:
		return runs.Print(r, out)
	}
	if !follow {
		return nil
	}
	return runs.Follow(ctx, s, id, from, out)
}

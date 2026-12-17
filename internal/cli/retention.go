package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
)

// cleanNowEnv sets the time the clean-up counts from, as RFC 3339. It is for the scenario of qargus, which cannot
// wait for data to age; it is not documented for users and unset in normal use.
const cleanNowEnv = "QARGUS_CLEAN_NOW"

func newRetentionCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retention",
		Short: "Show and change how long qargus keeps its data, and clean up now",
		Long: "qargus keeps its own data within limits. Logs of test runs older than their period and runs with their\n" +
			"results older than theirs are deleted, as are the mirrors of projects that are no longer registered and the\n" +
			"checkouts and temporary directories of runs that are gone. The latest run of each project, recipe and ref\n" +
			"always stays, with its log, and so does every run that waits or runs. Only the data directory of qargus is\n" +
			"touched; code metrics history, Docker images and everything outside it stay.\n\n" +
			"The service cleans up when it starts and then hourly, at most once a day. Without a service, `qargus test\n" +
			"run` cleans up after it has ended, at most once a day. `qargus retention prune` cleans up at once.\n" +
			"Without a setting, logs are kept for 14 days and the history for 90 days.",
	}
	cmd.AddCommand(newRetentionShow(program), newRetentionSet(program), newRetentionPrune(program))
	return cmd
}

func encodeRetention(c *cobra.Command, program *cobracli.Program, i retention.Info) error {
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
		{Name: "log_days", Value: int64(i.LogDays)}, {Name: "history_days", Value: int64(i.HistoryDays)},
		{Name: "changed", Value: strings.Join(i.Custom, ",")},
	}})
}

func newRetentionShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the periods in force",
		Long: "Show for how many days logs and the history of runs are kept. The field changed names the settings that\n" +
			"were changed from their default.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				i, err := retention.Read(c.Context(), s)
				if err != nil {
					return err
				}
				return encodeRetention(c, program, i)
			})
		},
	}
}

func newRetentionSet(program *cobracli.Program) *cobra.Command {
	flags := map[string]*string{}
	cmd := &cobra.Command{
		Use:   "set [--logs <days>] [--history <days>]",
		Short: "Change the periods",
		Long: "Change the given periods, in whole days from 1, and show the periods in force. Each value may be\n" +
			"`default` to put the setting back. All changes are made together, or none if a value is invalid. The next\n" +
			"clean-up applies them.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			changes := map[string]string{}
			for name, v := range flags {
				if c.Flags().Changed(name) {
					changes[name] = *v
				}
			}
			if len(changes) == 0 {
				return fmt.Errorf("%w: give at least one of --logs and --history", core.ErrInvalid)
			}
			return withStore(func(s *core.Store) error {
				i, err := retention.Set(c.Context(), s, changes)
				if err != nil {
					return failure(err)
				}
				return encodeRetention(c, program, i)
			})
		},
	}
	for _, f := range [][2]string{
		{retention.SettingLogs, "days a log is kept"},
		{retention.SettingHistory, "days a run with its results is kept"},
	} {
		flags[f[0]] = cmd.Flags().String(f[0], "", f[1]+", or default")
	}
	return cmd
}

func newRetentionPrune(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "prune",
		Short: "Clean up the data of qargus now",
		Long: "Delete at once what is past its period (see `qargus retention show`) and show, for each kind, how much\n" +
			"was deleted and how much space was freed: logs, runs with their results, mirrors, checkouts and temporary\n" +
			"directories. A file that is still locked, as Windows does for a file in use, is skipped and tried again\n" +
			"next time; the field skipped counts them.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			now := time.Now()
			if v := os.Getenv(cleanNowEnv); v != "" {
				t, err := time.Parse(time.RFC3339, v)
				if err != nil {
					return fmt.Errorf("%w: %s %q is not a time in RFC 3339", core.ErrInvalid, cleanNowEnv, v)
				}
				now = t
			}
			return withStore(func(s *core.Store) error {
				res, err := retention.Run(c.Context(), s, now)
				if encErr := encodePrune(c, program, res); encErr != nil {
					return encErr
				}
				return err
			})
		},
	}
}

func encodePrune(c *cobra.Command, program *cobracli.Program, res retention.Result) error {
	var fields []output.Field
	for _, k := range retention.Kinds {
		fields = append(fields, output.Field{Name: string(k), Value: int64(res.Deleted[k])})
	}
	fields = append(fields, output.Field{Name: "freed_bytes", Value: res.Bytes},
		output.Field{Name: "freed", Value: retention.FormatBytes(res.Bytes)}, output.Field{Name: "skipped", Value: int64(res.Skipped)})
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: fields})
}

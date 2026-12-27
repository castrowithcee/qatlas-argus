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
			"checkouts and temporary directories of runs that are gone. The files a run keeps (see `qargus help\n" +
			"recipe-environment`) go with its log, and folders without a run go too. The cache of a project goes when no\n" +
			"run has used it for its period, and with the project. The latest run of\n" +
			"each project, recipe and ref always stays, with its log, and so does every run that waits or runs and the\n" +
			"cache of its project. Runs this machine started on hosts keep to the same periods, with the latest ended run\n" +
			"of each host, project and recipe; one whose result is still due goes with the history. Only the data\n" +
			"directory of qargus is touched; code metrics history, Docker images and everything outside it stay.\n\n" +
			"The service cleans up when it starts and then hourly, at most once a day. Without a service, `qargus test\n" +
			"run` cleans up after it has ended, at most once a day. `qargus retention prune` cleans up at once.\n" +
			"Without a setting, logs are kept for 14 days, the history for 90 days and a cache for 30 days, and the\n" +
			"files of one run may take 200 MB (--files). Files fetched from a run on a host (`qargus test fetch`) keep to the\n" +
			"size limit and the periods of this machine.",
	}
	cmd.AddCommand(newRetentionShow(program), newRetentionSet(program), newRetentionPrune(program))
	return cmd
}

func encodeRetention(c *cobra.Command, program *cobracli.Program, i retention.Info, more ...output.Field) error {
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: append([]output.Field{
		{Name: "log_days", Value: int64(i.LogDays)}, {Name: "history_days", Value: int64(i.HistoryDays)},
		{Name: "cache_days", Value: int64(i.CacheDays)},
		{Name: "files_mb", Value: int64(i.FilesMB)},
		{Name: "changed", Value: strings.Join(i.Custom, ",")},
	}, more...)})
}

func newRetentionShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the periods in force",
		Long: "Show for how many days logs, the history of runs and the cache of a project are kept, how much the files of\n" +
			"one run may take (files_mb) and the space the data of qargus takes: the fields used_logs, used_files,\n" +
			"used_caches, used_repos (mirrors and checkouts), used_database and used_total; JSON has them in bytes,\n" +
			"with the ending _bytes. The field changed names the settings that were changed from their default.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				i, err := retention.Read(c.Context(), s)
				if err != nil {
					return err
				}
				u, err := s.Usage(c.Context())
				if err != nil {
					return err
				}
				return encodeRetention(c, program, i, usageFields(u, program.Format() != output.FormatJSON)...)
			})
		},
	}
}

// usageFields are the space the data takes, in bytes for JSON and as a person reads it otherwise.
func usageFields(u core.Usage, text bool) []output.Field {
	var fields []output.Field
	for _, f := range []struct {
		name  string
		bytes int64
	}{{"logs", u.Logs}, {"files", u.Files}, {"caches", u.Caches}, {"repos", u.Repos}, {"database", u.Database}, {"total", u.Total()}} {
		if text {
			fields = append(fields, output.Field{Name: "used_" + f.name, Value: core.FormatBytes(f.bytes)})
		} else {
			fields = append(fields, output.Field{Name: "used_" + f.name + "_bytes", Value: f.bytes})
		}
	}
	return fields
}

func newRetentionSet(program *cobracli.Program) *cobra.Command {
	flags := map[string]*string{}
	cmd := &cobra.Command{
		Use:   "set [--logs <days>] [--history <days>] [--cache <days>] [--files <MB>]",
		Short: "Change the periods and the size limit of the files of a run",
		Long: "Change the given periods, in whole days from 1, and the size the files of one run may take, in whole MB\n" +
			"from 1, and show the settings in force. Each value may be `default` to put the setting back. All changes are\n" +
			"made together, or none if a value is invalid. The next clean-up applies the periods, the next run that\n" +
			"ends the size limit.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			changes := map[string]string{}
			for name, v := range flags {
				if c.Flags().Changed(name) {
					changes[name] = *v
				}
			}
			if len(changes) == 0 {
				return fmt.Errorf("%w: give at least one of --logs, --history, --cache and --files", core.ErrInvalid)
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
		{retention.SettingCache, "days a cache of a project is kept after the last run that used it"},
		{retention.SettingFiles, "MB the files of one run may take"},
	} {
		flags[f[0]] = cmd.Flags().String(f[0], "", f[1]+", or default")
	}
	return cmd
}

func newRetentionPrune(program *cobracli.Program) *cobra.Command {
	var cache string
	cmd := &cobra.Command{
		Use:   "prune [--cache <project>]",
		Short: "Clean up the data of qargus now",
		Long: "Delete at once what is past its period (see `qargus retention show`) and show, for each kind, how much\n" +
			"was deleted and how much space was freed: logs, runs with their results, mirrors, checkouts, temporary\n" +
			"directories, caches and folders of the files of runs. A file that is still locked, as Windows does for a\n" +
			"file in use, is skipped and tried again next time; the field skipped counts them.\n\n" +
			"With --cache <project>, nothing else is cleaned up: only the cache of that project is emptied at once, and\n" +
			"the field caches is 1 if there was something in it. This is refused while a run of the project waits or\n" +
			"runs.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if c.Flags().Changed("cache") {
				return withStore(func(s *core.Store) error {
					res, err := retention.ClearCache(c.Context(), s, cache)
					if err != nil && res.Deleted == nil {
						return failure(err)
					}
					if encErr := encodePrune(c, program, res); encErr != nil {
						return encErr
					}
					return err
				})
			}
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
	cmd.Flags().StringVar(&cache, "cache", "", "empty only the cache of this project")
	return cmd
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

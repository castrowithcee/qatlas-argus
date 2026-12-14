package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func newBudgetCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "budget",
		Short: "Show and change what this machine allows test runs",
		Long: "The budget of the machine limits the test runs of qargus: how many run at the same time and, for each\n" +
			"run, its CPU, its memory and its time. A run that finds no free place waits in the queue, see `qargus test queue`.\n" +
			"Without a setting, half the cores run tests at the same time (at least one), CPU and memory are not\n" +
			"limited and a run may take 15 minutes.",
	}
	cmd.AddCommand(newBudgetShow(program), newBudgetSet(program))
	return cmd
}

func encodeBudget(c *cobra.Command, program *cobracli.Program, b runs.BudgetInfo) error {
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
		{Name: "max_runs", Value: int64(b.MaxRuns)}, {Name: "cpu_percent", Value: int64(b.CPUPercent)},
		{Name: "memory_mb", Value: int64(b.MemoryMB)}, {Name: "timeout_seconds", Value: int64(b.Timeout.Seconds())},
		{Name: "changed", Value: strings.Join(b.Custom, ",")},
	}})
}

func newBudgetShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the budget in force",
		Long: "Show the number of runs at the same time and the CPU, memory and time limit of one run. A limit of 0 is\n" +
			"no limit. The field changed names the settings that were changed from their default.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				b, err := runs.ReadBudget(c.Context(), s)
				if err != nil {
					return err
				}
				return encodeBudget(c, program, b)
			})
		},
	}
}

func newBudgetSet(program *cobracli.Program) *cobra.Command {
	flags := map[string]*string{}
	cmd := &cobra.Command{
		Use:   "set [--runs <n>] [--cpu <percent>] [--memory <mb>] [--timeout <duration>]",
		Short: "Change settings of the budget",
		Long: "Change the given settings and show the budget in force. Each value may be `default` to put the setting\n" +
			"back. All changes are made together, or none if a value is invalid. A run that is already running keeps\n" +
			"the limits it started with.\n\n" +
			"On Linux the CPU and memory limits need the user manager of systemd; on Windows the job object of the run\n" +
			"enforces them. Where a limit cannot be enforced, such as on macOS, the run gets a lower priority and\n" +
			"its record says that the limit did not apply.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			changes := map[string]string{}
			for name, v := range flags {
				if c.Flags().Changed(name) {
					changes[name] = *v
				}
			}
			if len(changes) == 0 {
				return fmt.Errorf("%w: give at least one of --runs, --cpu, --memory and --timeout", core.ErrInvalid)
			}
			return withStore(func(s *core.Store) error {
				b, err := runs.SetBudget(c.Context(), s, changes)
				if err != nil {
					return failure(err)
				}
				return encodeBudget(c, program, b)
			})
		},
	}
	for _, f := range [][2]string{
		{runs.SettingRuns, "number of runs at the same time, at least 1"},
		{runs.SettingCPU, "CPU limit of one run in percent of one core, 200 for two cores, 0 for no limit"},
		{runs.SettingMemory, "memory limit of one run in MB, 0 for no limit"},
		{runs.SettingTimeout, "time limit of one run, such as 90s or 15m"},
	} {
		flags[f[0]] = cmd.Flags().String(f[0], "", f[1]+", or default")
	}
	return cmd
}

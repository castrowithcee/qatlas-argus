package cli

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// projectSetHelp is the long help of `project set`.
var projectSetHelp = "--git-access assigns a Git access (ID or name, see `qargus git-access list`) to the project; an empty\n" +
	"value (--git-access \"\") takes it off, so that the remote of the project decides again. This is the way to\n" +
	"reach a private repository, also with a remote over SSH. See `qargus help private-repositories`.\n\n" +
	"--junit sets the pattern of the JUnit XML files a test run of the project writes, so qargus can count the\n" +
	"tests that passed, failed or were skipped. The pattern is relative to the project directory and uses / as\n" +
	"separator on every system; * ? and [...] match within one part, as in `reports/*.xml`. A pattern that\n" +
	"leaves the project is refused. An empty pattern (--junit \"\") clears it. Only files written during a\n" +
	"run are read.\n\n" +
	"--remote sets the Git remote of the project whose branches and tags `qargus test run --commit` accepts\n" +
	"commits from (default origin). qargus reads the URL of the remote from the project and never writes into\n" +
	"the project. An empty name (--remote \"\") restores the default.\n\n" +
	"--status-command sets the program qargus calls with the state of every run on a commit, for instance to\n" +
	"report it to a code platform. Give a program name or a path without arguments; it never runs through a\n" +
	"shell. An empty value (--status-command \"\") removes it. See `qargus help status-command`.\n\n" +
	"--status-queued makes qargus call the status command also when a run on a commit is queued, with the\n" +
	"state queued (--status-queued=false turns it off again). It is off by default, as a script written for\n" +
	"the earlier states may not know queued.\n\n" +
	"--repeat-failed makes qargus run a failed run on a commit once more, to show whether the failure is flaky\n" +
	"(--repeat-failed=false turns it off again). It is off by default. It counts for automatic runs and for\n" +
	"`qargus test run --commit`, which --repeat overrides for one run. A passed repeat leaves the result red.\n" +
	"See `qargus test flaky --help`.\n\n" +
	"--ports sets how many TCP ports on 127.0.0.1 each run of the project gets, 0 to " + fmt.Sprint(core.MaxPorts) + ". They reach the\n" +
	"recipe as QARGUS_PORT_1 and on. 0 (the default) gives none. See `qargus help ports`.\n\n" + offloadHelp + cleanupHelp + watchHelp

func newProjectSet(program *cobracli.Program) *cobra.Command {
	var junit, remote, statusCommand, gitAccess string
	var ports int
	var statusQueued, repeatFailed bool
	var watch watchFlags
	var cleanup cleanupFlag
	var offload offloadFlags
	cmd := &cobra.Command{
		Use:   "set <name> [--junit <pattern>] [--remote <name>] [--status-command <program>] [--status-queued[=false]] [--repeat-failed[=false]] [--ports <n>] [--cleanup-recipe <recipe>] [--watch-rule <rule>]... [--watch-branches <patterns>] [--watch-tags <patterns>] [--watch-recipe <recipe>] [--watch-interval <seconds>] [--git-access <access>] [--offload-recipes <patterns> | --offload-never | --inherit-offload-recipes] [--offload-order <machines> | --inherit-offload-order]",
		Short: "Set the JUnit pattern, the remote, the status command, the repeat of failed runs, the ports of a run, the cleanup recipe, the Git access, the offload or the automatic runs of a project",
		Long:  projectSetHelp,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			ctx, name, f := c.Context(), args[0], c.Flags()
			wc, watched, err := watch.change(c)
			if err != nil {
				return failure(err)
			}
			oc, offloaded, err := offload.change(c)
			if err != nil {
				return failure(err)
			}
			steps := []setStep{
				{f.Changed("junit"), func(s *core.Store) (core.Project, error) { return s.SetJUnit(ctx, name, junit) },
					func(p core.Project) []output.Field { return []output.Field{{Name: "junit", Value: p.JUnit}} }},
				{f.Changed("remote"), func(s *core.Store) (core.Project, error) { return s.SetRemote(ctx, name, remote) },
					func(p core.Project) []output.Field { return []output.Field{{Name: "remote", Value: p.RemoteName()}} }},
				{f.Changed("status-command"), func(s *core.Store) (core.Project, error) { return s.SetStatusCommand(ctx, name, statusCommand) },
					func(p core.Project) []output.Field { return one("status_command", p.StatusCommand) }},
				{f.Changed("status-queued"), func(s *core.Store) (core.Project, error) { return s.SetStatusQueued(ctx, name, statusQueued) },
					func(p core.Project) []output.Field { return one("status_queued", p.StatusQueued) }},
				{f.Changed("repeat-failed"), func(s *core.Store) (core.Project, error) { return s.SetRepeatFailed(ctx, name, repeatFailed) },
					func(p core.Project) []output.Field { return one("repeat_failed", p.RepeatFailed) }},
				{f.Changed("ports"), func(s *core.Store) (core.Project, error) { return s.SetPorts(ctx, name, ports) },
					func(p core.Project) []output.Field { return []output.Field{{Name: "ports", Value: int64(p.Ports)}} }},
				cleanup.step(ctx, name, c),
				{offloaded, func(s *core.Store) (core.Project, error) { return s.SetProjectOffload(ctx, name, oc) },
					func(p core.Project) []output.Field { return offloadFields(p, program.Format()) }},
				gitAccessStep(ctx, name, gitAccess, f.Changed("git-access")),
				{watched, func(s *core.Store) (core.Project, error) { return s.SetWatch(ctx, name, wc) },
					func(p core.Project) []output.Field { return watchFields(wc, p, program.Format()) }},
			}
			return runSetSteps(c, program, name, steps)
		},
	}
	cmd.Flags().StringVar(&junit, "junit", "", "pattern of the JUnit XML files, relative to the project (empty clears it)")
	cmd.Flags().StringVar(&remote, "remote", "", "Git remote that commits are tested from (empty restores origin)")
	cmd.Flags().StringVar(&statusCommand, "status-command", "", "program called with the state of every run on a commit (empty removes it)")
	cmd.Flags().BoolVar(&statusQueued, "status-queued", false, "also call the status command with the state queued (off by default)")
	cmd.Flags().BoolVar(&repeatFailed, "repeat-failed", false, "repeat a failed run on a commit once to find flaky tests (off by default)")
	cmd.Flags().IntVar(&ports, "ports", 0, "number of TCP ports on 127.0.0.1 each run gets as QARGUS_PORT_1 and on (0 gives none)")
	cmd.Flags().StringVar(&gitAccess, "git-access", "", "Git access to reach the remote with, ID or name (empty takes it off)")
	cleanup.register(cmd)
	offload.register(cmd)
	watch.register(cmd)
	return cmd
}

// one is the single field a setting reports.
func one(name string, v any) []output.Field { return []output.Field{{Name: name, Value: v}} }

// setStep is one group of options of `project set`: whether it was given, how it is stored and what it reports.
type setStep struct {
	given  bool
	apply  func(*core.Store) (core.Project, error)
	fields func(core.Project) []output.Field
}

func runSetSteps(c *cobra.Command, program *cobracli.Program, name string, steps []setStep) error {
	if !slices.ContainsFunc(steps, func(st setStep) bool { return st.given }) {
		return failure(fmt.Errorf("%w: nothing to set; give --junit, --remote, --status-command, --status-queued, --repeat-failed, --ports, --cleanup-recipe, --git-access, an offload option or a --watch option", core.ErrInvalid))
	}
	return withStore(func(s *core.Store) error {
		fields := []output.Field{{Name: "name", Value: name}}
		for _, st := range steps {
			if !st.given {
				continue
			}
			p, err := st.apply(s)
			if err != nil {
				return failure(err)
			}
			fields[0].Value = p.Name
			fields = append(fields, st.fields(p)...)
		}
		return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: fields})
	})
}

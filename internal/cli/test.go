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

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// exitCancelled is the exit code of a cancelled run, as a shell reports a program ended by Ctrl+C.
const exitCancelled = 130

// newTestCommand holds the commands of test runs. A finished run sets *exit to the exit code qargus ends with.
func newTestCommand(program *cobracli.Program, exit *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Run recipes of a project as tests and inspect the runs",
		Long: "A test run starts a recipe of a project through its task runner and records its start, end, exit code\n" +
			"and state. Its output goes to a log under the data directory of qargus; the project stays unchanged.",
	}
	run, cancel, status, queue, log := newTestRun(program, exit), newTestCancel(program), newStatusCommand(program),
		newQueueCommand(program), newLogCommand(program)
	allowHost(run, cancel, status, queue, log)
	cmd.AddCommand(run, cancel, newRecipesCommand(program), status, queue, newHistoryCommand(program), log,
		newResultCommand(program), newFetchCommand(program, exit), newFlakyCommand(program), newBudgetCommand(program))
	return cmd
}

// recipeArgs takes the project and the recipe, and further arguments only after "--".
func recipeArgs(c *cobra.Command, args []string) error {
	at := c.ArgsLenAtDash()
	if (at >= 0 && at != 2) || (at < 0 && len(args) != 2) {
		return fmt.Errorf("accepts <project> <recipe>, then the arguments of the recipe after --; received %d before --", max(at, len(args)))
	}
	return nil
}

const testRunLong = "Run a recipe of the project through its task runner (just or make) in the project directory. The run id\n" +
	"and the log path come first on standard error, then the output of the recipe as it runs; the summary of\n" +
	"the run follows on standard output. Arguments after -- go to the task runner as a list, untouched by any\n" +
	"shell of qargus, and are recorded and shown with the run. Ctrl+C cancels the run and ends all of its\n" +
	"processes, as `qargus test cancel` does.\n" +
	"qargus exits with the exit code of the recipe, and with 130 when the run was cancelled.\n\n" +
	"The recipe gets variables of its run, such as QARGUS_RUN_SLUG and QARGUS_TMP (see `qargus help\n" +
	"recipe-environment`). The values of the vault for the project are variables too and are replaced in the log\n" +
	"(see `qargus help test-values`). While the vault is locked and has values for the project, the test does\n" +
	"not start. Files the recipe writes into QARGUS_FILES are kept with the log of the run.\n\n" +
	"--commit <id> tests that commit instead of the project directory: the full ID (40 or 64 hex characters)\n" +
	"of a commit that a branch or tag of the remote of the project holds (see `qargus project set --remote`).\n" +
	"qargus fetches only branches and tags into a mirror of its own, checks the commit out into a directory of\n" +
	"its own, runs the recipe there and removes the directory afterwards. The project is not changed. A commit\n" +
	"that no branch or tag of the remote reaches is refused as invalid: only commits of the own repository run.\n\n" +
	"--target <branch> tests the commit merged with the tip of that branch of the remote, as a pull request is\n" +
	"tested, and needs --commit and Git 2.38 or later. The merge happens in the mirror only: nothing is pushed and\n" +
	"neither the project nor a branch changes. A conflict ends the run as failed with the reason merge-conflict,\n" +
	"and the log names the files. The run shows the target branch and its commit: a passed result holds for that\n" +
	"state of the branch and can be out of date once the branch moves.\n\n" +
	"--repeat runs a run that failed once more, to show whether the failure is flaky, and --repeat=false does not;\n" +
	"without it the setting of the project counts (see `qargus project set --repeat-failed`), with --host the one\n" +
	"of the host. It needs --commit. A repeat is only made when the recipe itself ended with an error, not after a\n" +
	"cancel, a time limit or a merge conflict. The exit code and the state of the run stay those of the failure,\n" +
	"also when the repeat passed, and the summary names the repeat.\n\n" +
	"Without --host and --local, the offload setting of this machine and of the project decides where the run goes\n" +
	"(see `qargus help offloading`): a recipe it names starts on the first machine of the order that can take it, with\n" +
	"the commit of the project directory unless --commit is given. Hosts passed over and the host chosen are named\n" +
	"on standard error first. --local runs on this machine whatever the setting says.\n\n" +
	"--host <name> runs the recipe on a host instead of this machine (see `qargus host`). It takes no place in the\n" +
	"queue here. id and log are those of the host; the history of this machine keeps the run with its log and result\n" +
	"under an id of its own, which standard error and the field local_id name. If this command or the connection ends\n" +
	"before the run, the run goes on there and stands as pending here (see `qargus test history`). Files the run kept\n" +
	"stay on the host until `qargus test fetch <local_id>` brings them; the fields host_files* say what is there."

func newTestRun(program *cobracli.Program, exit *int) *cobra.Command {
	var commit, target string
	var repeat, local bool
	cmd := &cobra.Command{
		Use:   "run <project> <recipe> [-- <argument>...]",
		Short: "Run a recipe of a project in the foreground and record the run",
		Long:  testRunLong,
		Args:  recipeArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if target != "" && commit == "" {
				return failure(fmt.Errorf("%w: --target needs --commit, the commit to merge with the branch", core.ErrInvalid))
			}
			req := runs.Request{Project: args[0], Recipe: args[1], Args: args[2:], Commit: commit, TargetBranch: target}
			if c.Flags().Changed("repeat") {
				if commit == "" {
					return failure(fmt.Errorf("%w: --repeat needs --commit, only a run of a commit can be repeated", core.ErrInvalid))
				}
				req.Repeat = &repeat
			}
			if host, ok := hostName(c); ok {
				if local {
					return failure(fmt.Errorf("%w: --host and --local contradict each other, give one of them", core.ErrInvalid))
				}
				return remoteRun(c, program, exit, host, req)
			}
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
			defer stop()
			return withStore(func(s *core.Store) error {
				if !local {
					if done, err := offloadedRun(c, program, exit, s, ctx, req); done {
						return err
					}
				}
				return localRun(c, program, exit, s, ctx, req)
			})
		},
	}
	cmd.Flags().BoolVar(&local, "local", false, "run on this machine whatever the offload setting says")
	cmd.Flags().StringVar(&commit, "commit", "", "full ID of a commit of the remote of the project to test instead of the project directory")
	cmd.Flags().BoolVar(&repeat, "repeat", false, "repeat the run once if it fails, overriding the project (needs --commit)")
	cmd.Flags().StringVar(&target, "target", "", "branch of the remote to merge the commit with before the test (needs --commit)")
	return cmd
}

// localRun runs req on this machine; sig ends with the signal that cancels the run.
func localRun(c *cobra.Command, program *cobracli.Program, exit *int, s *core.Store, sig context.Context, req runs.Request) error {
	h, err := runs.Start(sig, s, req)
	if err != nil {
		return testFailure(err)
	}
	go func() {
		select {
		case <-sig.Done():
			h.Cancel()
		case <-h.Done():
		}
	}()
	announceRun(c, h)
	followErr := h.Follow(c.ErrOrStderr())
	r, err := h.Wait()
	if err != nil {
		return err
	}
	*exit = runExit(r)
	res, rerr := runs.Result(c.Context(), s, r.ID)
	err = errors.Join(followErr, rerr, encodeRun(c, program, s, r, res))
	// A service cannot be told apart from one for another data directory, so this asks after
	// every run; the daily limit keeps it from cleaning twice. The run is recorded and shown by now,
	// and a failure of the clean-up is not one of the run.
	_, _, _ = retention.RunDaily(c.Context(), s, time.Now())
	return err
}

func newTestCancel(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "cancel <run>",
		Short: "Cancel a running test run, also one another qargus started",
		Long: "Ask the qargus that owns the run to cancel it, wait until all processes of the run have ended and show\n" +
			"the run. The id of a run is printed when `qargus test run` starts it. A run this machine started on a host is\n" +
			"cancelled there with the id it has in the history here. --host <name> cancels any run on a host by the id it\n" +
			"has there (see `qargus host`).",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if host, ok := hostName(c); ok {
				return remoteCancel(c, program, host, args[0])
			}
			return withStore(func(s *core.Store) error {
				r, err := cancelRun(c.Context(), s, args[0])
				if err != nil {
					return err
				}
				res, err := runs.Result(c.Context(), s, r.ID)
				if err != nil {
					return testFailure(err)
				}
				return encodeRun(c, program, s, r, res)
			})
		},
	}
}

// runExit is the exit code of qargus for a finished run.
func runExit(r runs.Run) int {
	switch {
	case r.State == runs.Passed:
		return 0
	case r.State == runs.Cancelled:
		return exitCancelled
	case r.ExitCode != nil && *r.ExitCode != 0:
		return *r.ExitCode
	}
	return 1
}

func encodeRun(c *cobra.Command, program *cobracli.Program, s *core.Store, r runs.Run, res *results.Result) error {
	// The files are only shown, so a folder that cannot be read leaves their fields empty.
	files, _ := runs.Files(c.Context(), s, r.ID)
	return output.Encode(c.OutOrStdout(), program.Format(), runs.Summary(r, res, files, time.Now(), program.Format() != output.FormatJSON))
}

// testFailure gives the errors of test runs their next step.
func testFailure(err error) error {
	switch {
	case errors.Is(err, vault.ErrLocked):
		return &cli.Failure{Code: output.CodeVaultLocked, Message: err.Error(), Cause: err,
			NextStep: "Run `qargus vault unlock`, then start the test again."}
	case errors.Is(err, runs.ErrNoRecipe):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), NextStep: "Run `qargus test recipes <project>` to see the recipes."}
	case errors.Is(err, runs.ErrNotRunning):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), NextStep: "Nothing to cancel: the run has ended."}
	case errors.Is(err, runs.ErrNoRun):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), NextStep: "Use the id `qargus test run` printed when it started the run."}
	}
	return failure(err)
}

// announceRun tells where the log is, first for a run that has to wait for its place and then once it has one.
func announceRun(c *cobra.Command, h *runs.Handle) {
	r := h.Run()
	if r.State == runs.Queued {
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: run %s queued at position %d, log %s\n", r.ID, r.Position, r.Log)
		select {
		case <-h.Begun():
		case <-h.Done():
			return
		}
	}
	_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: run %s started, log %s\n", r.ID, r.Log)
}

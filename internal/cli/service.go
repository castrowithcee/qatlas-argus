package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/service"
)

// daemonHost is what the service commands take from the machine; tests replace it, so that none reaches the
// systemd of the person who runs them.
var daemonHost daemon.Host

const serviceLong = "service sets up the qargus service (see `qargus serve --help`) as a systemd service of this user, without\n" +
	"administrator rights, and starts, stops and removes it. systemd starts it at login and again after a crash. It\n" +
	"opens no port and uses the same socket as `qargus serve`; only one of the two runs at a time.\n\n" +
	"After the last logout systemd stops the service, unless lingering is on for this user. To keep it running then and\n" +
	"after a restart of the machine, run\n" +
	"  " + daemon.LingerCommand + "\n" +
	"once; qargus never runs it for you.\n\n" +
	"Every command prints the state of the service: installed, running, pid (0 unless it runs), version (of the\n" +
	"service that answers), by_hand (that one was started with `qargus serve`, not by systemd), linger, tests (its\n" +
	"running and waiting tests), restart_pending, hint, the next step if there is one, and path, the search path the\n" +
	"service was set up with (empty while it is not). Check path after `qargus service install`: it stays until the\n" +
	"next one, also directories that only this terminal session has.\n\n" +
	"After `qargus update` the service finishes its running and waiting tests, takes no new ones and then starts again\n" +
	"with the new version; restart_pending is true until then. `qargus service restart` does not wait.\n\n" +
	"The service runs on Linux; on macOS and Windows every command ends with an error."

func newServiceCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{Use: "service", Short: "Set up the service permanently, start, stop and remove it", Long: serviceLong}
	cmd.AddCommand(
		serviceCommand(program, "install", "Set up the service so that systemd starts it at login",
			"Set up the service. It takes over PATH of this terminal, so it finds the same programs, and prints it as path. It\n"+
				"also takes over the data directory if QARGUS_DATA_DIR is set; run the command again after a change of either.\n"+
				"It does not start the service.\n"+
				"The service does not use your SSH agent: for a private repository set up a Git access, see\n"+
				"`qargus help private-repositories`. Without one, a remote over SSH needs a key without a passphrase or a\n"+
				"remote with an HTTPS address.\n"+
				"qargus has to be installed at ~/.local/bin/qargus, where its installer puts it.", (*daemon.Service).Install),
		serviceCommand(program, "start", "Start the service",
			"Start the service and wait until it answers. While `qargus serve` runs in a terminal, it ends with an error.",
			(*daemon.Service).Start),
		cancellingCommand(program, "stop", "Stop the service until the next login or start",
			"Stop the service.", (*daemon.Service).Stop),
		cancellingCommand(program, "restart", "Restart the service",
			"Restart the service and wait until it answers.", (*daemon.Service).Restart),
		cancellingCommand(program, "remove", "Stop the service and remove it from systemd",
			"Stop the service and remove its systemd unit. Projects, runs and settings stay.", (*daemon.Service).Remove),
		serviceCommand(program, "status", "Show whether the service is set up and runs",
			"Show the state of the service, also the search path it was set up with.", func(*daemon.Service, context.Context) error { return nil }),
	)
	return cmd
}

type serviceAction func(*daemon.Service, context.Context) error

// serviceCommand is a command that does act and prints the state after it.
func serviceCommand(program *cobracli.Program, use, short, long string, act serviceAction) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Long: long, Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			d, err := daemon.New(daemonHost)
			if err != nil {
				return serviceFailure(err)
			}
			return finishService(c, program, d, use, act)
		}}
}

// cancellingCommand is a serviceCommand that asks first when act would cancel tests of the service.
func cancellingCommand(program *cobracli.Program, use, short, long string, act serviceAction) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs,
		Long: long + " Its running and waiting tests are\ncancelled with the reason service-stopped; the command asks first if there are any. Tests started in a\n" +
			"terminal or in the terminal interface go on."}
	gate := program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.RunE = func(c *cobra.Command, _ []string) error {
		d, err := daemon.New(daemonHost)
		if err != nil {
			return serviceFailure(err)
		}
		st, err := d.Status(c.Context())
		if err != nil {
			return serviceFailure(err)
		}
		do := func() error { return finishService(c, program, d, use, act) }
		if st.Tests == 0 {
			return do()
		}
		return gate.Run(cobracli.Request{Question: fmt.Sprintf("This cancels %d running or waiting tests of the service. Continue with %s?",
			st.Tests, use)}, do)
	}
	return cmd
}

func finishService(c *cobra.Command, program *cobracli.Program, d *daemon.Service, use string, act serviceAction) error {
	if err := act(d, c.Context()); err != nil {
		return serviceFailure(err)
	}
	st, err := d.Status(c.Context())
	if err != nil {
		return serviceFailure(err)
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
		{Name: "installed", Value: st.Installed}, {Name: "running", Value: st.Running}, {Name: "pid", Value: st.PID},
		{Name: "version", Value: st.Version}, {Name: "by_hand", Value: st.ByHand}, {Name: "linger", Value: st.Linger},
		{Name: "tests", Value: st.Tests}, {Name: "restart_pending", Value: st.Restarting}, {Name: "hint", Value: serviceHint(st, use)},
		{Name: "path", Value: st.Path},
	}})
}

// serviceHint is the next step after the command use, empty if there is none.
func serviceHint(st daemon.Status, use string) string {
	linger := "The service runs only while you are logged in; run `" + daemon.LingerCommand + "` to keep it running."
	switch {
	case st.ByHand && st.Restarting:
		return "The service started with `qargus serve` ends once its tests are done; start it again then."
	case st.Restarting:
		return "The service restarts after an update once its tests are done; `qargus service restart` cancels them and restarts now."
	case st.ByHand:
		return "A service started with `qargus serve` runs; stop it before you start the one of systemd."
	case use == "install" && st.Running:
		return "Run `qargus service restart` so that the running service takes over the new settings."
	case st.Installed && !st.Linger && use == "install":
		return "Run `qargus service start` to start it. " + linger
	case st.Installed && !st.Linger:
		return linger
	case use == "install":
		return "Run `qargus service start` to start it."
	}
	return ""
}

func serviceFailure(err error) error {
	var derr *daemon.Error
	switch {
	case errors.As(err, &derr):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: derr.Message, Cause: err, NextStep: derr.NextStep}
	case errors.Is(err, service.ErrUnsupported):
		return serveFailure(err)
	}
	return err
}

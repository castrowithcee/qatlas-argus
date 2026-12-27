package cli

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/service"
)

func newServeCommand(*cobracli.Program) *cobra.Command {
	var path, dataDir string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the local service that starts and reports test runs for clients",
		Long: "serve runs the qargus service in the foreground until it gets SIGINT or SIGTERM. It listens only on a Unix\n" +
			"socket that only this user can open, at $XDG_RUNTIME_DIR/qatlas-argus/serve.sock, else at run/serve.sock\n" +
			"under the data directory of qargus. It opens no port and has no login of its own: whoever can open the\n" +
			"socket is this user. One service runs per user. The runs it starts belong to it and go on when the client\n" +
			"that asked goes away; when it stops, it cancels them with the reason service-stopped. It also asks the\n" +
			"remotes of the projects that watch refs (see `qargus project set --help`) in their interval and starts a\n" +
			"run for every new commit of a watched branch or tag. If such a run still waits in the queue when the service\n" +
			"ends, the next service starts one for the commit again. It never uses your SSH agent, and neither do the tests it\n" +
			"starts; `qargus project set --help` says what a remote over SSH needs.\n\n" +
			"At its start it checks in the background what `qargus doctor` checks and names errors and warnings on standard\n" +
			"error.\n\n" +
			"To keep the service running without a terminal, set it up with `qargus service install` instead.\n\n" +
			"To reach the service from another machine, forward the socket over SSH, for example\n" +
			"  ssh -N -L /tmp/qargus.sock:/run/user/<uid>/qatlas-argus/serve.sock <user>@<host>\n" +
			"and connect to /tmp/qargus.sock there.\n\n" +
			"The service runs on Linux; on macOS and Windows serve ends with an error.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			for name, value := range map[string]string{"PATH": path, core.DataDirEnv: dataDir} {
				if value == "" {
					continue
				}
				if err := os.Setenv(name, value); err != nil {
					return err
				}
			}
			if err := core.DisableSSHAgent(); err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			openKeptVault(ctx, c.ErrOrStderr())
			return serveFailure(service.Serve(ctx, version, c.ErrOrStderr(), service.NotifyRestart(),
				func(ctx context.Context) { reportProblems(ctx, c.ErrOrStderr()) }))
		},
	}
	cmd.Flags().StringVar(&path, "path", "", "search path for the programs of the tests, in place of PATH")
	cmd.Flags().StringVar(&dataDir, "data-dir", "", "data directory of qargus, in place of "+core.DataDirEnv)
	return cmd
}

func serveFailure(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, service.ErrRestart):
		return &cli.Failure{Code: output.CodeRuntime, Message: err.Error(), Cause: err,
			NextStep: "systemd starts it again by itself; a service started by hand needs `qargus serve` again."}
	case errors.Is(err, service.ErrRunning):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), Cause: err,
			NextStep: "Use the service that runs, or stop it before you start another."}
	case errors.Is(err, service.ErrUnsupported):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), Cause: err,
			NextStep: "Run the service on a Linux machine and reach it over an SSH tunnel."}
	}
	return err
}

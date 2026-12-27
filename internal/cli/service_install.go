package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

const lingerQuestion = "The service ends with your last logout. Turn on lingering, so that it goes on then and after a restart of the\n" +
	"machine? This runs `" + daemon.LingerCommand + "`, which affects all your user services; sudo may ask for your password."

// confirmLinger asks the question of the gate; tests replace it to answer.
var confirmLinger = func(gate *cobracli.Gate) error {
	return gate.Run(cobracli.Request{Question: lingerQuestion, Changes: true}, func() error { return nil })
}

func newServiceInstall(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{Use: "install", Short: "Set up the service so that systemd starts it at login", Args: cobra.NoArgs,
		Long: "Set up the service. It takes over PATH of this terminal, so it finds the same programs, and prints it as path. It\n" +
			"also takes over the data directory if QARGUS_DATA_DIR is set; run the command again after a change of either.\n" +
			"It does not start the service.\n\n" +
			"If lingering is off for your user, it asks at a terminal whether to turn it on; agents and scripts do that with\n" +
			"--confirm, and without it lingering stays off. If the system leaves lingering to an administrator, sudo asks for\n" +
			"your password at the terminal. Where that fails, the service is set up all the same and hint names the command.\n\n" +
			"The service does not use your SSH agent: for a private repository set up a Git access, see\n" +
			"`qargus help private-repositories`. Without one, a remote over SSH needs a key without a passphrase or a\n" +
			"remote with an HTTPS address.\n" +
			"qargus has to be installed at ~/.local/bin/qargus, where its installer puts it."}
	gate := program.AddGate(cmd, cobracli.Gates{Change: true})
	cmd.RunE = func(c *cobra.Command, _ []string) error {
		host := daemonHost
		host.Runner = provisionRunner(program)
		d, err := daemon.New(host)
		if err != nil {
			return serviceFailure(err)
		}
		if err := d.Install(c.Context()); err != nil {
			return serviceFailure(err)
		}
		command, err := offerLinger(c, program, gate, d)
		if err != nil {
			return err
		}
		return printService(c, program, d, "install", command)
	}
	return cmd
}

// offerLinger turns on lingering after a yes and returns the command that does so where it stays off. The service is
// set up already, so nothing about lingering fails the command.
func offerLinger(c *cobra.Command, program *cobracli.Program, gate *cobracli.Gate, d *daemon.Service) (string, error) {
	st, err := d.Status(c.Context())
	if err != nil {
		return "", serviceFailure(err)
	}
	confirmed, err := c.Flags().GetBool("confirm")
	if err != nil {
		return "", err
	}
	ask := !program.Agent() && program.Format() == output.FormatTable && atTerminal()
	if st.Linger || !confirmed && !ask {
		return daemon.LingerCommand, nil
	}
	if err := confirmLinger(gate); err != nil {
		var refused *cli.Failure
		if errors.As(err, &refused) {
			return daemon.LingerCommand, nil
		}
		return "", err
	}
	err = d.EnableLinger(c.Context())
	if err == nil {
		return daemon.LingerCommand, nil
	}
	fmt.Fprintf(c.ErrOrStderr(), "Lingering stays off: %v\n", err)
	var failed *provision.Failed
	if errors.As(err, &failed) {
		return failed.ByHand, nil
	}
	return daemon.LingerCommand, nil
}

// Package cli defines the command surface of the qargus binary. Commands stay thin adapters: they parse
// options and call the core, and leave errors and exit codes to the kit.
package cli

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"

	"github.com/castrowithcee/qatlas-argus/internal/helptopics"
)

// version is overridden at build time with
// -ldflags "-X github.com/castrowithcee/qatlas-argus/internal/cli.version=<v>".
var version = "dev"

// Run executes the command line against the given streams and returns the process exit code. It never
// terminates the process, so callers and tests share the same path.
func Run(args []string, stdout, stderr io.Writer) int {
	return RunWith(args, stdout, stderr, nil)
}

// RunWith is Run with the default action: without a command it calls interactive where there is one, else it
// shows the help. The caller passes it only when input and output are a terminal. It is a parameter because
// the command line and the terminal interface never import each other.
func RunWith(args []string, stdout, stderr io.Writer, interactive func() error) int {
	root := &cobra.Command{
		Use:   "qargus",
		Short: "Make a codebase and its tests visible and run the tests on this machine",
		RunE: func(c *cobra.Command, _ []string) error {
			if interactive != nil {
				return interactive()
			}
			return c.Help()
		},
	}
	program, err := cobracli.New(root, cobracli.Options{Version: version, Topics: helptopics.All()})
	if err != nil {
		_, _ = io.WriteString(stderr, "qargus: "+err.Error()+"\n")
		return 1
	}
	addHostFlag(root)
	// The vault process does nothing that other calls do.
	if !isVaultServe(args) {
		cleanupLeftovers()
	}
	// A test run ends qargus with the exit code of its recipe, which may be one the kit keeps for itself.
	var runExit int
	root.AddCommand(newProjectCommand(program), newHostCommand(program), newGitAccessCommand(program), newTestCommand(program, &runExit),
		newCodeCommand(program), newOverviewCommand(program), newServeCommand(program), newServiceCommand(program), newVersionCommand(program), newManpageCommand(program),
		newUpdateCommand(program), newRetentionCommand(program), newVaultCommand(program))
	doctorCommand, err := newDoctorCommand(program)
	if err != nil {
		_, _ = io.WriteString(stderr, "qargus: "+err.Error()+"\n")
		return 1
	}
	root.AddCommand(doctorCommand)
	if code := program.Execute(args, stdout, stderr); code != 0 {
		return code
	}
	return runExit
}

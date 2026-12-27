package cli

import (
	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
)

// doctorOptions is what doctor takes from the machine; tests replace it.
var doctorOptions doctor.Options

// localProvision runs what installs a program or turns on lingering; tests replace it, so that none changes the machine
// of the person who runs them.
var localProvision = provision.Local

// provisionRunner lets sudo ask for the password only where a person sits at the terminal.
func provisionRunner(program *cobracli.Program) provision.Runner {
	return localProvision(func() bool { return !program.Agent() && atTerminal() })
}

const doctorLong = "doctor checks what qargus needs on this machine and names each problem with its cause and next step: git, just,\n" +
	"make, the data directory, free disk space, the budget against cores and memory, container runtimes and whether they\n" +
	"run without root, the user service (Linux only: user manager, set up, lingering) and for each project the remote\n" +
	"(asked without the SSH agent), the status command (not run) and the recipes of the watch rules.\n\n" +
	"A missing runner of a project is an error, one no project needs a warning. An unreachable remote of a watched\n" +
	"project is an error, of another project a warning. A container runtime is only a note.\n\n" +
	"It changes nothing without a yes. It can install a missing git and a missing runner that a project needs, with apt,\n" +
	"dnf, Homebrew or winget, and turn on lingering for a service that is set up. At a terminal it shows the exact\n" +
	"commands, asks once, runs them and checks again; agents and scripts confirm with --confirm, and finding IDs restrict\n" +
	"what it repairs. Where a command needs administrator rights, sudo itself asks for the password at the terminal;\n" +
	"without a terminal qargus names the command instead. Do not run qargus itself with sudo.\n\n" +
	"Exit code: 3 if a finding has the severity error, else 0; 1 and 2 as for every command. Name finding IDs as\n" +
	"arguments to report only those. It does not run on a host (--host): run it there over SSH."

func newDoctorCommand(program *cobracli.Program) (*cobra.Command, error) {
	options, runner := doctorOptions, provisionRunner(program)
	options.Repair = &runner
	reg, err := doctor.New(options)
	if err != nil {
		return nil, err
	}
	cmd := &cobra.Command{
		Use:   "doctor [finding...]",
		Short: "Check this machine, the service and the projects, and repair what is missing",
		Long:  doctorLong,
	}
	return cmd, kit.Attach(cmd, program, reg, kit.CommandOptions{})
}

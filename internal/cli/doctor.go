package cli

import (
	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
)

// doctorOptions is what doctor takes from the machine; tests replace it.
var doctorOptions doctor.Options

const doctorLong = "doctor checks what qargus needs on this machine and names each problem with its cause and next step: git, just,\n" +
	"make, the data directory, free disk space, the budget against cores and memory, container runtimes and whether they\n" +
	"run without root, the user service (Linux only: user manager, set up, lingering) and for each project the remote\n" +
	"(asked without the SSH agent), the status command (not run) and the recipes of the watch rules.\n\n" +
	"It changes nothing. A missing runner of a project is an error, one no project needs a warning. An unreachable\n" +
	"remote of a watched project is an error, of another project a warning. A container runtime is only a note.\n\n" +
	"Exit code: 3 if a finding has the severity error, else 0; 1 and 2 as for every command. Name finding IDs as\n" +
	"arguments to report only those. It does not run on a host (--host): run it there over SSH."

func newDoctorCommand(program *cobracli.Program) (*cobra.Command, error) {
	reg, err := doctor.New(doctorOptions)
	if err != nil {
		return nil, err
	}
	cmd := &cobra.Command{
		Use:   "doctor [finding...]",
		Short: "Check this machine, the service and the projects",
		Long:  doctorLong,
	}
	return cmd, kit.Attach(cmd, program, reg, kit.CommandOptions{})
}

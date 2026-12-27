package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"
	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/release"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

// migrateCommand is the word of the transition step; see upgrade.MigrateCommand.
const migrateCommand = upgrade.MigrateCommand

// selfUpdateHost is everything the self-update takes from the machine. Production code never changes it; tests
// replace it so that no real release server, key or installed file is involved.
var selfUpdateHost = struct {
	api        func() string
	keys       func() []ssh.PublicKey
	executable func() (string, error)
}{release.API, release.TrustedKeys, os.Executable}

// NewUpdater is the updater of the running program, which the terminal interface shares with the command update.
func NewUpdater() (*upgrade.Updater, error) {
	// Without a data directory there is no vault to carry over.
	dataDir, _ := core.DataDir()
	return upgrade.New(upgrade.Config{Version: version, API: selfUpdateHost.api, Keys: selfUpdateHost.keys,
		Executable: selfUpdateHost.executable, Daemon: daemonHost, DataDir: dataDir})
}

// cleanupLeftovers removes the program a Windows update moved aside; the running program could not delete it.
func cleanupLeftovers() {
	if exe, err := selfUpdateHost.executable(); err == nil {
		_ = selfupdate.CleanupLeftovers(exe)
	}
}

const updateLong = "update installs the newest stable release of qargus, or the release named with --version, which may be a\n" +
	"release candidate or an older release. It verifies the signature over the checksums of the release against the key\n" +
	"built into qargus, then the checksum of the archive, before it changes anything; any failure leaves the\n" +
	"installation unchanged. Then it replaces the program and its manpage, and the newly installed program runs the\n" +
	"transitions of its release for the stored state, each once. If one fails, it is taken back and the previous\n" +
	"program is put back. With --check it only reports the installed version and the release it would install.\n" +
	"A running service that `qargus service` set up finishes its running and waiting tests, takes no new ones, and then\n" +
	"restarts with the installed version; update does not wait for it. A service started with `qargus serve` goes on\n" +
	"with its old version until you restart it. The field service says which: restarts, by-hand, none, or failed when\n" +
	"the service could not be asked.\n" +
	"The newly installed program then checks what `qargus doctor` checks, for a few seconds, and names errors and\n" +
	"warnings with their next step on standard error. They change neither the exit code nor the output.\n" +
	"A development build cannot update; install a release first."

func newUpdateCommand(program *cobracli.Program) *cobra.Command {
	var tag string
	var check bool
	var gate *cobracli.Gate
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update qargus to the newest stable release or to the one named with --version",
		Long:  updateLong,
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return runUpdate(c, program, gate, tag, check)
		},
	}
	cmd.Flags().StringVar(&tag, "version", "", "Release to install, such as v1.2.3 or v1.2.3-rc.1; default: the newest stable release")
	cmd.Flags().BoolVar(&check, "check", false, "Report what would be installed, change nothing")
	gate = program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.AddCommand(newMigrateCommand(program))
	return cmd
}

func runUpdate(c *cobra.Command, program *cobracli.Program, gate *cobracli.Gate, tag string, check bool) error {
	updater, err := NewUpdater()
	if err != nil {
		return updateFailure(err)
	}
	ctx := c.Context()
	if tag == "" {
		latest, err := updater.Check(ctx)
		if err != nil {
			return updateFailure(err)
		}
		if !latest.UpdateAvailable {
			return emitUpdate(c, program, updateReport{installed: version, target: version, checkOnly: check})
		}
		tag = latest.Latest
	}
	target, err := updater.Target(ctx, tag)
	if err != nil {
		var te *selfupdate.TargetError
		if errors.As(err, &te) {
			return &cli.Failure{Code: output.CodeUsage, Usage: true, Message: err.Error(),
				NextStep: "Run 'qargus update --check' to see the newest stable release."}
		}
		return updateFailure(err)
	}
	if target.Current {
		return emitUpdate(c, program, updateReport{installed: version, target: version, checkOnly: check})
	}
	if check {
		return emitUpdate(c, program, updateReport{installed: version, target: target.Version, available: true, checkOnly: true})
	}
	return gate.Run(cobracli.Request{Question: updateQuestion(updater.Consequences(target))}, func() error {
		return installUpdate(c, program, updater, target)
	})
}

// updateQuestion words the question from what installing does on this platform now.
func updateQuestion(q selfupdate.Consequences) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Update qargus from %s to %s.", version, q.Version)
	if q.Older {
		b.WriteString(" This is an older release than the one running.")
	}
	if q.Prerelease {
		b.WriteString(" This is a pre-release.")
	}
	if q.RenamesRunning {
		b.WriteString(" The running program is moved aside and removed the next time qargus starts.")
	}
	if q.OtherProcesses > 0 {
		fmt.Fprintf(&b, " %d other qargus processes keep running the old version until they restart.", q.OtherProcesses)
	}
	return b.String()
}

func installUpdate(c *cobra.Command, program *cobracli.Program, updater *upgrade.Updater, target selfupdate.Target) error {
	ctx, stderr := c.Context(), c.ErrOrStderr()
	out, err := updater.Install(ctx, target, stderr)
	if out.VaultErr != nil {
		_, _ = fmt.Fprintf(stderr, "warning: the open vault was not carried over: %v\n", out.VaultErr)
	}
	if err != nil {
		if note := vaultNotes[out.Vault]; note != "" {
			_, _ = fmt.Fprintln(stderr, note)
		}
		return updateFailure(err)
	}
	if out.TransitionErr != nil {
		// The program is installed by then: warn, and the step can be run again.
		_, _ = fmt.Fprintf(stderr, "warning: the transitions of the new release did not all run: %v\n"+
			"Run 'qargus update %s' to retry.\n", out.TransitionErr, migrateCommand)
	}
	if out.ServiceErr != nil {
		// The update holds; only the service still runs the old version.
		_, _ = fmt.Fprintf(stderr, "warning: the service could not be asked to restart and keeps the old version: %v\n"+
			"Run 'qargus service restart' once its tests are done.\n", out.ServiceErr)
	}
	report := updateReport{installed: version, target: target.Version, available: true, service: out.Service}
	if out.VaultAffected() {
		report.vault = out.Vault
	}
	return emitUpdate(c, program, report)
}

// updateFailure is a failed update or release lookup; the message says whether the installation changed.
func updateFailure(err error) error {
	message := "update: " + err.Error()
	if errors.Is(err, selfupdate.ErrDevelopmentBuild) {
		message = "update: self-update is unavailable in a development build; install a tagged release first"
	}
	return &cli.Failure{Code: output.CodeRuntime, Message: message, Cause: err,
		NextStep: "Read the message: the installation is unchanged unless it says otherwise. Fix the cause, then run the command again."}
}

// serviceNotes say what an update meant for the service.
var serviceNotes = map[daemon.Update]string{
	daemon.UpdateRestarts: "The service restarts with the new version as soon as its running and waiting tests are done.",
	daemon.UpdateByHand:   "A service started with `qargus serve` keeps the old version; stop it and start it again yourself.",
}

// vaultNotes say what an update meant for an open vault.
var vaultNotes = map[vault.UpdateOutcome]string{
	vault.UpdateKept:    "The vault stays unlocked.",
	vault.UpdateReopens: "The vault opens again at the next use, as it is kept unlocked.",
	vault.UpdateLocked:  "The vault is locked; unlock it again with `qargus vault unlock`.",
}

// updateReport is the outcome: installed and target version, whether a release differs, whether it was only
// checked, and what an installation meant for the service.
type updateReport struct {
	installed, target    string
	available, checkOnly bool
	service              daemon.Update
	// vault is set only where the update concerned an open vault.
	vault vault.UpdateOutcome
}

func emitUpdate(c *cobra.Command, program *cobracli.Program, r updateReport) error {
	installed, target, available, checkOnly := r.installed, r.target, r.available, r.checkOnly
	w := io.Writer(c.OutOrStdout())
	if program.Format() == output.FormatTable {
		switch {
		case !available:
			_, err := fmt.Fprintf(w, "qargus %s is up to date\n", installed)
			return err
		case checkOnly:
			_, err := fmt.Fprintf(w, "qargus %s can be updated to %s\n", installed, target)
			return err
		}
		text := fmt.Sprintf("qargus updated from %s to %s\n", installed, target)
		if note := serviceNotes[r.service]; note != "" {
			text += note + "\n"
		}
		if note := vaultNotes[r.vault]; note != "" {
			text += note + "\n"
		}
		_, err := io.WriteString(w, text)
		return err
	}
	if r.service == "" {
		r.service = daemon.UpdateNone
	}
	fields := []output.Field{
		{Name: "installed", Value: installed},
		{Name: "version", Value: target},
		{Name: "update_available", Value: available && checkOnly},
		{Name: "updated", Value: available && !checkOnly},
		{Name: "service", Value: string(r.service)},
	}
	if r.vault != "" {
		fields = append(fields, output.Field{Name: "vault", Value: string(r.vault)})
	}
	return output.Encode(w, program.Format(), output.Object{Fields: fields})
}

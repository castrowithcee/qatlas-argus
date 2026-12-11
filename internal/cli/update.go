package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"
	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-argus/internal/release"
)

// minimumVersion is the oldest release that can be installed.
const minimumVersion = "v0.1.0"

// migrateCommand is the arguments' second word of the transition step. Every older installation calls the new
// program with "update migrate <previous version>", so it never changes.
const migrateCommand = "migrate"

// selfUpdateHost is everything the self-update takes from the machine. Production code never changes it; tests
// replace it so that no real release server, key or installed file is involved.
var selfUpdateHost = struct {
	api        func() string
	keys       func() []ssh.PublicKey
	executable func() (string, error)
}{release.API, release.TrustedKeys, os.Executable}

func newUpdateClient() (*selfupdate.Client, error) {
	exe, err := selfUpdateHost.executable()
	if err != nil {
		return nil, fmt.Errorf("cannot find the running program: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return &selfupdate.Client{
		RepositoryAPI:  strings.TrimRight(selfUpdateHost.api(), "/"),
		CurrentVersion: version,
		MinimumVersion: minimumVersion,
		ArchiveName:    release.ArchiveName,
		UserAgent:      release.Program + "/" + version,
		Namespace:      release.Namespace,
		SignatureAsset: release.SignatureAsset,
		TrustedKeys:    selfUpdateHost.keys(),
		ProgramName:    release.Program,
		Companions:     manpageCompanions(exe),
		Executable:     exe,
		// The kit runs this step in the new program after every install, with the previous version appended.
		TransitionArgs: []string{"update", migrateCommand},
		// shortcut: no stored state needs checking yet, so an older release is accepted as it is; check the
		// state the older program has to read here once a release changes stored state incompatibly.
		ValidateRollback: func(context.Context, *selfupdate.Prepared) error { return nil },
	}, nil
}

// manpageCompanions is the manpage of the release, installed beside the program where the installer put it:
// <prefix>/bin/qargus and <prefix>/share/man/man1. Windows archives carry none, and a program outside a bin
// folder has no known manpage place.
func manpageCompanions(exe string) []selfupdate.Companion {
	bin := filepath.Dir(exe)
	if runtime.GOOS == "windows" || filepath.Base(bin) != "bin" {
		return nil
	}
	man := filepath.Join(filepath.Dir(bin), "share", "man", "man1", filepath.Base(release.ManEntry))
	return []selfupdate.Companion{{Entry: release.ManEntry, Path: man}}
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
	updater, err := newUpdateClient()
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
			return emitUpdate(c, program, version, version, false, check)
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
		return emitUpdate(c, program, version, version, false, check)
	}
	if check {
		return emitUpdate(c, program, version, target.Version, true, true)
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

func installUpdate(c *cobra.Command, program *cobracli.Program, updater *selfupdate.Client, target selfupdate.Target) error {
	ctx, stderr := c.Context(), c.ErrOrStderr()
	prepared, err := updater.Prepare(ctx, target)
	if err != nil {
		return updateFailure(err)
	}
	updater.TransitionStderr = stderr
	result, err := updater.InstallPrepared(ctx, prepared)
	var te *selfupdate.TransitionError
	switch {
	case errors.As(err, &te) && !te.Reverted && result.Updated:
		// The program is installed by then: warn, and the step can be run again.
		_, _ = fmt.Fprintf(stderr, "warning: the transitions of the new release did not all run: %v\n"+
			"Run 'qargus update %s' to retry.\n", te.Err, migrateCommand)
	case err != nil:
		return updateFailure(err)
	}
	return emitUpdate(c, program, version, target.Version, true, false)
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

// emitUpdate reports the outcome: installed and target version, whether a release differs, and whether it was
// only checked.
func emitUpdate(c *cobra.Command, program *cobracli.Program, installed, target string, available, checkOnly bool) error {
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
		_, err := fmt.Fprintf(w, "qargus updated from %s to %s\n", installed, target)
		return err
	}
	return output.Encode(w, program.Format(), output.Object{Fields: []output.Field{
		{Name: "installed", Value: installed},
		{Name: "version", Value: target},
		{Name: "update_available", Value: available && checkOnly},
		{Name: "updated", Value: available && !checkOnly},
	}})
}

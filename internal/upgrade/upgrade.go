// Package upgrade is the one way qargus looks for a newer release and installs it: the command line and the
// terminal interface both go through it. It returns data and words nothing for a screen.
package upgrade

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/release"
)

// MinimumVersion is the oldest release that can be installed.
const MinimumVersion = "v0.1.0"

// MigrateCommand is the arguments' second word of the transition step. Every older installation calls the new
// program with "update migrate <previous version>", so it never changes.
const MigrateCommand = "migrate"

// ServiceNotAsked stands for a service that could not be asked to restart.
const ServiceNotAsked daemon.Update = "failed"

// Config is everything the update takes from the machine. Tests replace it, so that no real release server, key,
// installed file or service is involved.
type Config struct {
	// Version is the running version; "dev" or empty is a development build, which cannot update.
	Version    string
	API        func() string
	Keys       func() []ssh.PublicKey
	Executable func() (string, error)
	Daemon     daemon.Host
	// DataDir holds the vault an installation carries over; empty means none.
	DataDir string
}

// Updater looks for releases and installs one.
type Updater struct {
	client  *selfupdate.Client
	daemon  daemon.Host
	dataDir string
}

// New builds the updater for the running program.
func New(c Config) (*Updater, error) {
	exe, err := c.Executable()
	if err != nil {
		return nil, fmt.Errorf("cannot find the running program: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return &Updater{daemon: c.Daemon, dataDir: c.DataDir, client: &selfupdate.Client{
		RepositoryAPI:  strings.TrimRight(c.API(), "/"),
		CurrentVersion: c.Version,
		MinimumVersion: MinimumVersion,
		ArchiveName:    release.ArchiveName,
		UserAgent:      release.Program + "/" + c.Version,
		Namespace:      release.Namespace,
		SignatureAsset: release.SignatureAsset,
		TrustedKeys:    c.Keys(),
		ProgramName:    release.Program,
		Companions:     manpageCompanions(exe),
		Executable:     exe,
		// The kit runs this step in the new program after every install, with the previous version appended.
		TransitionArgs: []string{"update", MigrateCommand},
		// shortcut: no stored state needs checking yet, so an older release is accepted as it is; check the
		// state the older program has to read here once a release changes stored state incompatibly.
		ValidateRollback: func(context.Context, *selfupdate.Prepared) error { return nil },
	}}, nil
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

// Version is the running version.
func (u *Updater) Version() string { return u.client.CurrentVersion }

// Development reports a build without a release version, which never looks for a release.
func (u *Updater) Development() bool {
	v := u.client.CurrentVersion
	return v == "" || v == "dev"
}

// Check reports the newest stable release and whether it is newer than the running one. It changes nothing.
func (u *Updater) Check(ctx context.Context) (selfupdate.Result, error) { return u.client.Check(ctx) }

// Target selects the release tag for an installation.
func (u *Updater) Target(ctx context.Context, tag string) (selfupdate.Target, error) {
	return u.client.Target(ctx, tag)
}

// Consequences is what installing target does on this platform now.
func (u *Updater) Consequences(target selfupdate.Target) selfupdate.Consequences {
	return u.client.Consequences(target)
}

// Outcome is what an installation did besides replacing the program.
type Outcome struct {
	// Service says what the installation meant for the service, ServiceNotAsked where it could not be asked.
	Service daemon.Update
	// ServiceErr is why the service could not be asked; set with ServiceNotAsked only.
	ServiceErr error
	// TransitionErr is set where the program is installed but the transitions of its release did not all run.
	TransitionErr error
	// Vault says what the installation meant for an open vault; also set when the installation failed.
	Vault vault.UpdateOutcome
	// VaultErr is why an open vault was not carried over, where that was a failure.
	VaultErr error
}

// VaultAffected reports whether the installation concerned an open vault.
func (o Outcome) VaultAffected() bool { return o.Vault != "" && o.Vault != vault.UpdateNone }

// Install downloads and verifies target, which changes nothing, then replaces the program and runs the
// transitions of its release, and tells the service. ctx ends the download only: once the files are replaced
// nothing ends the installation before the transitions are through, for a program half replaced is unusable.
// What the transition step prints goes to transitions; nil discards it.
func (u *Updater) Install(ctx context.Context, target selfupdate.Target, transitions io.Writer) (Outcome, error) {
	prepared, err := u.client.Prepare(ctx, target)
	if err != nil {
		return Outcome{}, err
	}
	ctx = context.WithoutCancel(ctx)
	// The client is copied, so the writer stays with this installation.
	client := *u.client
	client.TransitionStderr = transitions
	var carry *vault.Update
	if u.dataDir != "" {
		carry = vault.New(u.dataDir).NewUpdate()
		client.BeforeReplace, client.AfterReplace = carry.BeforeReplace, carry.AfterReplace
	}
	result, err := client.InstallPrepared(ctx, prepared)
	var out Outcome
	if carry != nil {
		out.Vault, out.VaultErr = carry.Finish()
	}
	var te *selfupdate.TransitionError
	switch {
	case errors.As(err, &te) && !te.Reverted && result.Updated:
		out.TransitionErr = te.Err
	case err != nil:
		return out, err
	}
	if out.Service, err = daemon.Updated(ctx, u.daemon, u.client.Executable); err != nil {
		out.Service, out.ServiceErr = ServiceNotAsked, err
	}
	return out, nil
}

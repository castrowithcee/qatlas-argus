package vault

import (
	"context"

	"github.com/castrowithcee/qatlas-kit/selfupdate"
	"github.com/castrowithcee/qatlas-kit/vaultproc"
)

// UpdateOutcome is what a self-update meant for an open vault.
type UpdateOutcome string

// The outcomes of a self-update for the vault.
const (
	// UpdateNone: the vault was not open, or there is none.
	UpdateNone UpdateOutcome = "none"
	// UpdateKept: the new program holds the vault open.
	UpdateKept UpdateOutcome = "kept"
	// UpdateReopens: the vault process ended, and the next call opens the vault with the machine key.
	UpdateReopens UpdateOutcome = "reopens"
	// UpdateLocked: the vault is locked and needs the passphrase again.
	UpdateLocked UpdateOutcome = "locked"
)

// Update carries an open vault through one self-update: BeforeReplace and AfterReplace are the hooks of
// selfupdate.Client, and Finish ends it once the installation returned, whatever it returned. The vault process
// verifies the release itself and hands the vault only to a program that is not older. Windows has no such handover.
// An older release does not get the vault with the machine key either: installing one locks the vault as by hand.
type Update struct {
	v           *Vault
	replacement *vaultproc.Replacement
	older       bool // an older release locked the vault
	lockErr     error
}

// NewUpdate returns the Update for one installation. It touches nothing yet.
func (v *Vault) NewUpdate() *Update { return &Update{v: v} }

// BeforeReplace prepares the handover, or locks the vault where none is possible. It never stops the installation.
func (u *Update) BeforeReplace(ctx context.Context, files selfupdate.ReleaseFiles) error {
	if there, err := u.v.exists(); err != nil || !there {
		return nil
	}
	if files.Rollback {
		_, open, _ := u.v.processStatus(ctx)
		u.older = open || u.v.hasMachineKey()
		u.lockErr = u.v.Lock(ctx)
		return nil
	}
	kv, err := u.v.kit()
	if err != nil {
		return nil
	}
	client, err := u.v.client(kv)
	if err != nil {
		return nil // no process of this vault can be asked; one that runs locks once its program is replaced
	}
	u.replacement = vaultproc.NewReplacement(client)
	return u.replacement.BeforeReplace(ctx, files)
}

// AfterReplace hands the vault to the installed program.
func (u *Update) AfterReplace(ctx context.Context, files selfupdate.ReleaseFiles) {
	if u.replacement != nil {
		u.replacement.AfterReplace(ctx, files)
	}
}

// Finish returns the outcome. The error says why an open vault was not handed over where that was a failure.
func (u *Update) Finish() (UpdateOutcome, error) {
	switch {
	case u.older:
		return UpdateLocked, u.lockErr
	case u.replacement == nil:
		return UpdateNone, u.lockErr
	}
	result := u.replacement.Finish()
	switch {
	case result.Outcome == vaultproc.OutcomeNone:
		return UpdateNone, result.Err
	case result.Outcome == vaultproc.OutcomeHandedOver:
		return UpdateKept, nil
	case u.v.hasMachineKey():
		return UpdateReopens, result.Err
	}
	return UpdateLocked, result.Err
}

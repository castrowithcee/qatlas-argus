package vault

import (
	"context"
	"errors"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The functions here change a Git access together with its token. The access lies in the database and the token in the
// vault, so one of the two steps can fail alone. In their order no token ever stays without its access: what is left is
// an access whose token is missing or not used yet, and the same call again completes it. An error that wraps ErrStored
// means that all is stored, but the vault is not open.

// AddGitAccess adds a Git access with its token. Created is empty unless in.Create made the vault.
func (v *Vault) AddGitAccess(ctx context.Context, s *core.Store, a core.GitAccess, in GitSecrets) (core.GitAccess, Created, error) {
	defer in.wipe()
	if err := CheckGitToken(in.Token); err != nil {
		return core.GitAccess{}, Created{}, err
	}
	a.Source, a.Helper = core.GitSourceVault, ""
	a, err := s.AddGitAccess(ctx, a)
	if err != nil {
		return core.GitAccess{}, Created{}, err
	}
	made, err := v.putGitToken(ctx, in, a)
	if err != nil && !errors.Is(err, ErrStored) {
		_, _, undo := s.RemoveGitAccess(context.WithoutCancel(ctx), a.ID)
		return core.GitAccess{}, Created{}, errors.Join(err, undo)
	}
	return a, made, err
}

// ChangeGitAccess changes the Git access with the ID or name. A token in in makes the vault the source and replaces an
// earlier token; another server or address of an access with a token needs it as well. A change to a credential helper
// takes the token out of the vault. Any other change is that of core.Store.ChangeGitAccess and needs no secret.
func (v *Vault) ChangeGitAccess(ctx context.Context, s *core.Store, ref string, c core.GitAccessChange, in GitSecrets) (core.GitAccess, Created, error) {
	defer in.wipe()
	if in.Token != nil {
		source := core.GitSourceVault
		c.Source, c.Helper = &source, nil
	}
	a, err := s.GitAccessAfter(ctx, ref, c)
	if err != nil {
		return core.GitAccess{}, Created{}, err
	}
	var made Created
	var kept error
	switch {
	case in.Token != nil:
		made, kept = v.putGitToken(ctx, in, a)
	case a.Source == core.GitSourceHelper:
		kept = v.RemoveGitToken(ctx, in.Passphrase, a.ID)
	}
	if kept != nil && !errors.Is(kept, ErrStored) {
		return core.GitAccess{}, Created{}, kept
	}
	// ErrStored means that all is stored, so it must not come with a failure of the database.
	if a, err = s.ChangeGitAccess(ctx, a.ID, c); err != nil {
		return core.GitAccess{}, Created{}, err
	}
	return a, made, kept
}

// RemoveGitAccess removes the Git access with the ID or name and its token, also from a locked vault. The passphrase is
// only needed where GitTokenServer names a server or fails. It returns the projects that used the access.
func (v *Vault) RemoveGitAccess(ctx context.Context, s *core.Store, ref string, passphrase []byte) (core.GitAccess, []core.Project, error) {
	defer clear(passphrase)
	a, err := s.FindGitAccess(ctx, ref)
	if err != nil {
		return core.GitAccess{}, nil, err
	}
	kept := v.RemoveGitToken(ctx, passphrase, a.ID)
	if kept != nil && !errors.Is(kept, ErrStored) {
		return core.GitAccess{}, nil, kept
	}
	a, used, err := s.RemoveGitAccess(ctx, a.ID)
	if err != nil {
		return core.GitAccess{}, nil, err
	}
	return a, used, kept
}

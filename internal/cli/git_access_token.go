package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// askGitToken reads a token hidden and refuses what cannot be one, before the passphrase is asked for.
func askGitToken(w io.Writer) ([]byte, error) {
	token, err := askHidden(w, "Token: ")
	var refusal *cli.Failure
	if errors.As(err, &refusal) {
		refusal.NextStep = "Enter a longer token in the terminal interface: run `qargus` and open Settings, Git accesses."
	}
	if err != nil {
		return nil, err
	}
	if err := vault.CheckGitToken(token); err != nil {
		clear(token)
		return nil, vaultFailure(err)
	}
	return token, nil
}

// askGitSecrets asks for the token and for what the vault needs to take it. Without a vault it asks what creating one
// needs.
func askGitSecrets(c *cobra.Command, v *vault.Vault) (vault.GitSecrets, error) {
	w := c.ErrOrStderr()
	there, err := v.Exists()
	if err != nil {
		return vault.GitSecrets{}, err
	}
	warnTestValuesOnly(w)
	in := vault.GitSecrets{Create: !there}
	if in.Token, err = askGitToken(w); err != nil {
		return in, err
	}
	if there {
		in.Passphrase, err = askPassphrase(w)
	} else {
		_, _ = fmt.Fprintln(w, "This creates the vault. Choose a passphrase.")
		if in.Passphrase, err = askNewPassphrase(w); err == nil {
			keepNotice(w, v)
			var answer string
			answer, err = askLine(w, "Keep the vault unlocked? [y/N] ")
			in.KeepUnlocked = answer == "y" || answer == "yes"
		}
	}
	if err != nil {
		clear(in.Token)
		clear(in.Passphrase)
	}
	return in, err
}

// writeWithToken prints the access, with the recovery key of a vault that was made for its token.
func writeWithToken(c *cobra.Command, program *cobracli.Program, v *vault.Vault, a core.GitAccess, in vault.GitSecrets,
	made vault.Created) error {
	if made.RecoveryKey == "" {
		return writeAccess(c, program, v, a)
	}
	w := c.ErrOrStderr()
	_, _ = fmt.Fprintln(w, "Keep the recovery key somewhere safe: it resets a forgotten passphrase and is shown only now.")
	err := writeAccess(c, program, v, a, output.Field{Name: "recovery_key", Value: made.RecoveryKey},
		output.Field{Name: "keep_unlocked", Value: in.KeepUnlocked})
	if made.OpenErr != nil {
		_, _ = fmt.Fprintf(w, "warning: the vault is created but not open: %v\nRun `qargus vault unlock`.\n", made.OpenErr)
	}
	return err
}

// addWithToken adds an access whose token goes into the vault.
func addWithToken(c *cobra.Command, program *cobracli.Program, s *core.Store, f *accessFlags) error {
	ctx, source := c.Context(), core.GitSourceVault
	paths := f.pathList()
	if _, err := s.GitAccessAfter(ctx, "", core.GitAccessChange{Name: &f.name, Comment: &f.comment, Server: &f.server,
		Paths: &paths, Address: &f.address, User: &f.user, Expires: &f.expires, Source: &source}); err != nil {
		return accessFailure(err)
	}
	v := vault.New(s.Dir())
	in, err := askGitSecrets(c, v)
	if err != nil {
		return err
	}
	a, made, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: f.name, Comment: f.comment, Server: f.server,
		Paths: paths, Address: f.address, User: f.user, Expires: f.expires}, in)
	if err := keptFailure(c.ErrOrStderr(), err); err != nil {
		return err
	}
	return writeWithToken(c, program, v, a, in, made)
}

// setWithToken changes an access and gives it the token typed, which makes the vault its source.
func setWithToken(c *cobra.Command, program *cobracli.Program, s *core.Store, ref string, change core.GitAccessChange) error {
	ctx, source := c.Context(), core.GitSourceVault
	check := change
	check.Source = &source
	if _, err := s.GitAccessAfter(ctx, ref, check); err != nil {
		return accessFailure(err)
	}
	v := vault.New(s.Dir())
	in, err := askGitSecrets(c, v)
	if err != nil {
		return err
	}
	a, made, err := v.ChangeGitAccess(ctx, s, ref, change, in)
	if err := keptFailure(c.ErrOrStderr(), err); err != nil {
		return err
	}
	return writeWithToken(c, program, v, a, in, made)
}

// setWithoutToken changes an access; a change to a credential helper takes its token out of the vault.
func setWithoutToken(c *cobra.Command, program *cobracli.Program, s *core.Store, ref string, change core.GitAccessChange) error {
	ctx := c.Context()
	after, err := s.GitAccessAfter(ctx, ref, change)
	if err != nil {
		return accessFailure(err)
	}
	v := vault.New(s.Dir())
	var in vault.GitSecrets
	if after.Source == core.GitSourceHelper {
		if in.Passphrase, err = askPassphraseForToken(c, v, after.ID); err != nil {
			return err
		}
	}
	a, _, err := v.ChangeGitAccess(ctx, s, after.ID, change, in)
	if errors.Is(err, vault.ErrStored) {
		err = keptFailure(c.ErrOrStderr(), err)
	}
	if err != nil {
		return accessFailure(err)
	}
	return writeAccess(c, program, v, a)
}

// askPassphraseForToken asks for the passphrase only where the vault may hold a token of the access.
func askPassphraseForToken(c *cobra.Command, v *vault.Vault, access string) ([]byte, error) {
	if server, err := v.GitTokenServer(access); err == nil && server == "" {
		return nil, nil
	}
	return askPassphrase(c.ErrOrStderr())
}

// removeToken takes the token out of the vault and leaves the access.
func removeToken(c *cobra.Command, program *cobracli.Program, s *core.Store, ref string) error {
	a, err := s.FindGitAccess(c.Context(), ref)
	if err != nil {
		return accessFailure(err)
	}
	v := vault.New(s.Dir())
	if server, err := v.GitTokenServer(a.ID); err == nil && server == "" {
		return failure(fmt.Errorf("%w: the vault has no token for the Git access %q", core.ErrInvalid, a.Name))
	}
	passphrase, err := askPassphrase(c.ErrOrStderr())
	if err != nil {
		return err
	}
	if err := keptFailure(c.ErrOrStderr(), v.RemoveGitToken(c.Context(), passphrase, a.ID)); err != nil {
		return err
	}
	return writeAccess(c, program, v, a)
}

// tokenStored reports whether the vault holds a token of the access, which it can tell while locked.
func tokenStored(v *vault.Vault, a core.GitAccess) (bool, error) {
	server, err := v.GitTokenServer(a.ID)
	return server != "", err
}

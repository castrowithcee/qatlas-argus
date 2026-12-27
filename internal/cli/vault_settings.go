package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// personAndVault refuses what needs a person and a vault before anything is asked.
func personAndVault(program *cobracli.Program) (*vault.Vault, error) {
	if err := vaultPersonOnly(program); err != nil {
		return nil, err
	}
	return existingVault()
}

func newVaultLockAfter(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "lock-after <duration>",
		Short: "Set how long the vault stays unlocked without use (a person at a terminal)",
		Long: "Set the time without use after which the vault locks, such as 30m or 12h. It does not apply while the\n" +
			"vault is kept unlocked.",
		Args: vaultArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			v, err := personAndVault(program)
			if err != nil {
				return err
			}
			after, err := time.ParseDuration(args[0])
			if err != nil {
				return vaultFailure(fmt.Errorf("%w: the duration looks like 30m or 12h", core.ErrInvalid))
			}
			if err := vault.CheckLockAfter(after); err != nil {
				return vaultFailure(err)
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			if err := keptFailure(c.ErrOrStderr(), v.SetLockAfter(c.Context(), passphrase, after)); err != nil {
				return err
			}
			return writeStatus(c, program, v)
		},
	}
}

func newVaultKeepUnlocked(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "keep-unlocked on|off",
		Short: "Keep the vault unlocked across restarts, or stop that (a person at a terminal)",
		Long: "Switched on, a machine key in a file of the data directory opens the vault without the passphrase, also\n" +
			"after a restart, and it does not lock after a time. This user and the administrators of this machine can\n" +
			"read the file, and a backup of the whole data directory holds vault and key. Switched off, the key is\n" +
			"removed and the vault is locked.",
		Args: vaultArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			v, err := personAndVault(program)
			if err != nil {
				return err
			}
			on := args[0] == "on"
			if !on && args[0] != "off" {
				return vaultFailure(fmt.Errorf("%w: give on or off", core.ErrInvalid))
			}
			if on {
				keepNotice(c.ErrOrStderr(), v)
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			if err := keptFailure(c.ErrOrStderr(), v.SetKeepUnlocked(c.Context(), passphrase, on)); err != nil {
				return err
			}
			return writeStatus(c, program, v)
		},
	}
}

// done reports a change that has nothing else to show.
func done(c *cobra.Command, program *cobracli.Program, what string) error {
	return output.Encode(c.OutOrStdout(), program.Format(),
		output.Object{Fields: []output.Field{{Name: "changed", Value: what}}})
}

func newVaultPassphrase(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "passphrase",
		Short: "Change the passphrase of the vault (a person at a terminal)",
		Long:  "Change the passphrase. The recovery key and an open vault stay as they are.",
		Args:  vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			v, err := personAndVault(program)
			if err != nil {
				return err
			}
			current, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			defer clear(current)
			next, err := askNewPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			if err := v.ChangePassphrase(current, next); err != nil {
				return vaultFailure(err)
			}
			return done(c, program, "passphrase")
		},
	}
}

func newVaultReset(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "reset-passphrase",
		Short: "Set a new passphrase with the recovery key (a person at a terminal)",
		Long:  "Set a new passphrase for a forgotten one. The recovery key stays valid and the values stay.",
		Args:  vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			v, err := personAndVault(program)
			if err != nil {
				return err
			}
			key, err := askHidden(c.ErrOrStderr(), "Recovery key: ")
			if err != nil {
				return err
			}
			defer clear(key)
			next, err := askNewPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			if err := v.ResetPassphrase(key, next); err != nil {
				return vaultFailure(err)
			}
			return done(c, program, "passphrase")
		},
	}
}

func newVaultRecoveryKey(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "recovery-key",
		Short: "Replace the recovery key and show the new one once (a person at a terminal)",
		Long:  "Make a new recovery key; the old one stops working. It is shown once and stored nowhere.",
		Args:  vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			v, err := personAndVault(program)
			if err != nil {
				return err
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			key, err := v.NewRecoveryKey(passphrase)
			if err != nil {
				return vaultFailure(err)
			}
			return output.Encode(c.OutOrStdout(), program.Format(),
				output.Object{Fields: []output.Field{{Name: "recovery_key", Value: key}}})
		},
	}
}

func newVaultDelete(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete the vault with all values and Git tokens (a person at a terminal)",
		Long:  "Delete the vault, its values, its Git tokens, its machine key and its process. It cannot be undone.",
		Args:  vaultArgs(0),
	}
	gate := program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.RunE = func(c *cobra.Command, _ []string) error {
		v, err := personAndVault(program)
		if err != nil {
			return err
		}
		return gate.Run(cobracli.Request{Question: "Delete the vault with all its values and Git tokens? This cannot be undone."}, func() error {
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			if err := v.Delete(c.Context(), passphrase); err != nil {
				return vaultFailure(err)
			}
			return writeStatus(c, program, v)
		})
	}
	return cmd
}

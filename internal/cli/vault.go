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
	valuemask "github.com/castrowithcee/qatlas-argus/internal/core/mask"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/release"
)

func newVaultCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vault",
		Short: "Keep secret values for tests and Git tokens in an encrypted vault of this machine",
		Long: "The vault is voluntary: it is created with the first value of `qargus vault add` or the first token of\n" +
			"`qargus git-access`, and holds only values for tests and Git tokens, never values of production. It is\n" +
			"encrypted with a passphrase and has a recovery key. No command shows a stored value or token.\n\n" +
			"status and list work for everyone. Every other command needs a person at a terminal and refuses --agent;\n" +
			"secrets are only typed when asked, never given as arguments.\n\n" +
			"Tests run as your user, so the vault does not protect against a targeted attack by a program of that\n" +
			"user. See `qargus help test-values`.",
		Args: vaultArgs(0),
	}
	// A flag error of cobra can repeat what was typed, which may be a secret.
	cmd.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return errors.New("unknown or malformed option; see --help")
	})
	cmd.AddCommand(newVaultStatus(program), newVaultList(program), newVaultAdd(program), newVaultEdit(program),
		newVaultReplace(program), newVaultRemove(program), newVaultUnlock(program), newVaultLock(program),
		newVaultLockAfter(program), newVaultKeepUnlocked(program), newVaultPassphrase(program),
		newVaultReset(program), newVaultRecoveryKey(program), newVaultDelete(program), newVaultServe())
	return cmd
}

func statusObject(st vault.Status) output.Object {
	fields := []output.Field{{Name: "state", Value: string(st.State)}}
	if st.State != vault.StateAbsent {
		fields = append(fields, output.Field{Name: "keep_unlocked", Value: st.KeepUnlocked},
			output.Field{Name: "lock_after", Value: st.LockAfter.String()})
	}
	if !st.LocksAt.IsZero() {
		fields = append(fields, output.Field{Name: "locks_at", Value: stamp(st.LocksAt)})
	}
	if st.Problem != nil {
		fields = append(fields, output.Field{Name: "problem", Value: st.Problem.Error()})
	}
	return output.Object{Fields: fields}
}

// writeStatus prints the state of the vault, which opens a vault that is kept unlocked.
func writeStatus(c *cobra.Command, program *cobracli.Program, v *vault.Vault) error {
	st, err := v.Status(c.Context())
	if err != nil {
		return vaultFailure(err)
	}
	return output.Encode(c.OutOrStdout(), program.Format(), statusObject(st))
}

func newVaultStatus(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show whether the vault is locked, unlocked or absent",
		Long: "Show the state of the vault and its settings, never a value. A vault that is kept unlocked is opened\n" +
			"first where its process ended.",
		Args: vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			v, err := vaultOf()
			if err != nil {
				return err
			}
			return writeStatus(c, program, v)
		},
	}
}

func newVaultList(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the entries of the vault without their values",
		Long: "List ID, name, comment, variable and projects of every entry, also while the vault is locked. A value is\n" +
			"never shown. The list lies beside the vault in plain text.",
		Args: vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			v, err := vaultOf()
			if err != nil {
				return err
			}
			openKeptVault(c.Context(), c.ErrOrStderr())
			entries, err := v.Entries()
			if err != nil {
				return vaultFailure(err)
			}
			names := map[string]string{}
			if len(entries) > 0 {
				if names, err = projectNamesByID(c.Context()); err != nil {
					return err
				}
			}
			rows := make([]output.Row, len(entries))
			for i, e := range entries {
				rows[i] = output.Row{"id": e.ID, "name": e.Name, "comment": e.Comment, "variable": e.Variable,
					"all_projects": e.All, "projects": entryProjects(names, e)}
			}
			return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{
				Columns: []string{"id", "name", "comment", "variable", "all_projects", "projects"}, Rows: rows})
		},
	}
}

func newVaultUnlock(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "unlock",
		Short: "Unlock the vault with its passphrase (a person at a terminal)",
		Long: "Unlock the vault. A background process holds it open until it locks after a time without use, 12 hours\n" +
			"unless set with `qargus vault lock-after`. A vault that is kept unlocked gets a new machine key.",
		Args: vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			if err := vaultPersonOnly(program); err != nil {
				return err
			}
			v, err := existingVault()
			if err != nil {
				return err
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			if err := v.Unlock(c.Context(), passphrase); err != nil {
				return vaultFailure(err)
			}
			return writeStatus(c, program, v)
		},
	}
}

func newVaultLock(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "lock",
		Short: "Lock the vault (a person at a terminal)",
		Long: "Lock the vault; no passphrase is needed. A vault that is kept unlocked loses its machine key and stays\n" +
			"locked until the next `qargus vault unlock`, also after a restart.",
		Args: vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			if err := vaultPersonOnly(program); err != nil {
				return err
			}
			v, err := vaultOf()
			if err != nil {
				return err
			}
			if err := v.Lock(c.Context()); err != nil {
				return vaultFailure(err)
			}
			return writeStatus(c, program, v)
		},
	}
}

// isHiddenCall reports whether the arguments call the vault process or the credential helper, which do nothing that other
// calls do.
func isHiddenCall(args []string) bool {
	return len(args) >= 2 && (args[0] == vault.ServeCommand && args[1] == vault.ServeVerb || args[0] == core.GitCredentialCommand)
}

// newVaultServe is the vault process, which only qargus starts.
func newVaultServe() *cobra.Command {
	var successor bool
	cmd := &cobra.Command{
		Use:    vault.ServeVerb,
		Short:  "Hold the open vault; started by qargus only",
		Hidden: true,
		Args:   vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			dir, err := core.DataDir()
			if err != nil {
				return err
			}
			err = vault.New(dir).Serve(c.Context(), vault.ServeOptions{Version: version, Keys: release.TrustedKeys(),
				Successor: successor})
			if err != nil {
				return &cli.Failure{Code: output.CodeRuntime, Message: err.Error(), Cause: err,
					NextStep: "Use `qargus vault unlock`."}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&successor, vault.SuccessorFlag, false, "take over from the process of an older release")
	return cmd
}

// warnTestValuesOnly is said whenever a value is added.
func warnTestValuesOnly(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Only values for tests and Git tokens belong in this vault, never values of production systems.")
}

// shortValueBytes is the length under which a value is not replaced in the log of a run.
const shortValueBytes = valuemask.MinLength

// warnShortValue says that a value too short to be replaced stays readable; the value is stored all the same.
func warnShortValue(w io.Writer, value []byte) {
	if !valuemask.Covers(value) {
		_, _ = fmt.Fprintf(w, "note: a value shorter than %d bytes stays readable in the log of a run.\n", shortValueBytes)
	}
}

// keepNotice says what keeping the vault unlocked means.
func keepNotice(w io.Writer, v *vault.Vault) {
	_, _ = fmt.Fprintf(w, "Kept unlocked, the vault opens without the passphrase with a machine key in %s. This user and\n"+
		"the administrators of this machine can read it. A backup of the whole data directory holds the vault and\n"+
		"the key, so whoever reads it can read the values and Git tokens.\n", v.MachineKeyPath())
}

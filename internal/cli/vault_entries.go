package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// detailFlags are the options that name what an entry is and whom it is for.
type detailFlags struct {
	name, comment, variable string
	projects                []string
	all                     bool
}

func (f *detailFlags) register(cmd *cobra.Command) {
	fl := cmd.Flags()
	fl.StringVar(&f.name, "name", "", "unique name of the entry")
	fl.StringVar(&f.comment, "comment", "", "what the value is for")
	fl.StringVar(&f.variable, "variable", "", "environment variable that carries the value")
	fl.StringArrayVar(&f.projects, "project", nil, "name of a project the entry is for; repeatable")
	fl.BoolVar(&f.all, "all-projects", false, "the entry is for every project, also later ones")
}

// apply changes d by the given options and reports whether one was given.
func (f *detailFlags) apply(c *cobra.Command, d *vault.Details) (bool, error) {
	given := c.Flags().Changed
	if given("project") && f.all {
		return false, vaultFailure(fmt.Errorf("%w: give either --project or --all-projects", core.ErrInvalid))
	}
	if given("name") {
		d.Name = f.name
	}
	if given("comment") {
		d.Comment = f.comment
	}
	if given("variable") {
		d.Variable = f.variable
	}
	if f.all {
		d.All, d.Projects = true, nil
	}
	if given("project") {
		ids, err := projectIDs(c.Context(), f.projects)
		if err != nil {
			return false, err
		}
		d.All, d.Projects = false, ids
	}
	return slices.ContainsFunc([]string{"name", "comment", "variable", "project", "all-projects"}, given), nil
}

func projectIDs(ctx context.Context, names []string) (ids []string, err error) {
	err = withStore(func(s *core.Store) error {
		for _, name := range names {
			p, err := s.FindProject(ctx, name)
			if err != nil {
				return failure(err)
			}
			ids = append(ids, p.ID)
		}
		return nil
	})
	return ids, err
}

// entryFields are one entry without its value.
func entryFields(ctx context.Context, e vault.Entry) ([]output.Field, error) {
	names := map[string]string{}
	if len(e.Projects) > 0 {
		var err error
		if names, err = projectNamesByID(ctx); err != nil {
			return nil, err
		}
	}
	return []output.Field{{Name: "id", Value: e.ID}, {Name: "name", Value: e.Name}, {Name: "comment", Value: e.Comment},
		{Name: "variable", Value: e.Variable}, {Name: "all_projects", Value: e.All},
		{Name: "projects", Value: entryProjects(names, e)}}, nil
}

func writeEntry(c *cobra.Command, program *cobracli.Program, e vault.Entry, more ...output.Field) error {
	fields, err := entryFields(c.Context(), e)
	if err != nil {
		return err
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: append(fields, more...)})
}

func newVaultAdd(program *cobracli.Program) *cobra.Command {
	var f detailFlags
	cmd := &cobra.Command{
		Use:   "add --name <name> --variable <variable> (--project <project>... | --all-projects)",
		Short: "Add a value, creating the vault with the first one (a person at a terminal)",
		Long: "Add an entry; its value is typed hidden, one line. The first one creates the vault: it asks for a\n" +
			"passphrase twice and whether to keep the vault unlocked, and shows the recovery key once. Only values\n" +
			"for tests belong in the vault. A value shorter than " + strconv.Itoa(shortValueBytes) + " bytes is stored, but stays\n" +
			"readable in the log of a run.",
		Args: vaultArgs(0),
		RunE: func(c *cobra.Command, _ []string) error {
			if err := vaultPersonOnly(program); err != nil {
				return err
			}
			var d vault.Details
			if _, err := f.apply(c, &d); err != nil {
				return err
			}
			v, err := vaultOf()
			if err != nil {
				return err
			}
			there, err := v.Exists()
			if err != nil {
				return err
			}
			if err := v.Check("", d); err != nil {
				return vaultFailure(err)
			}
			warnTestValuesOnly(c.ErrOrStderr())
			if !there {
				return createVault(c, program, v, d)
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			defer clear(passphrase)
			value, err := askHidden(c.ErrOrStderr(), "Value: ")
			if err != nil {
				return err
			}
			warnShortValue(c.ErrOrStderr(), value)
			e, err := v.Add(c.Context(), passphrase, d, value)
			if err := keptFailure(c.ErrOrStderr(), err); err != nil {
				return err
			}
			return writeEntry(c, program, e)
		},
	}
	f.register(cmd)
	return cmd
}

func createVault(c *cobra.Command, program *cobracli.Program, v *vault.Vault, d vault.Details) error {
	w := c.ErrOrStderr()
	_, _ = fmt.Fprintln(w, "This creates the vault. Choose a passphrase.")
	passphrase, err := askNewPassphrase(w)
	if err != nil {
		return err
	}
	defer clear(passphrase)
	value, err := askHidden(w, "Value: ")
	if err != nil {
		return err
	}
	defer clear(value)
	warnShortValue(w, value)
	keepNotice(w, v)
	answer, err := askLine(w, "Keep the vault unlocked? [y/N] ")
	if err != nil {
		return err
	}
	keep := answer == "y" || answer == "yes"
	made, err := v.Create(c.Context(), passphrase, d, value, keep)
	if err != nil {
		return vaultFailure(err)
	}
	_, _ = fmt.Fprintln(w, "Keep the recovery key somewhere safe: it resets a forgotten passphrase and is shown only now.")
	err = writeEntry(c, program, made.Entry, output.Field{Name: "recovery_key", Value: made.RecoveryKey},
		output.Field{Name: "keep_unlocked", Value: keep})
	if made.OpenErr != nil {
		_, _ = fmt.Fprintf(w, "warning: the vault is created but not open: %v\nRun `qargus vault unlock`.\n", made.OpenErr)
	}
	return err
}

func newVaultEdit(program *cobracli.Program) *cobra.Command {
	var f detailFlags
	cmd := &cobra.Command{
		Use:   "edit <entry> [--name <name>] [--variable <variable>] [--project <project>... | --all-projects]",
		Short: "Change name, comment, variable or projects of an entry (a person at a terminal)",
		Long:  "Change the named settings of the entry, given by ID or name; its ID and value stay. --project replaces the\nwhole list.",
		Args:  vaultArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			v, e, err := entryForChange(program, args[0])
			if err != nil {
				return err
			}
			d := e.Details
			given, err := f.apply(c, &d)
			if err != nil {
				return err
			}
			if !given {
				return vaultFailure(fmt.Errorf("%w: nothing to change; give at least one option", core.ErrInvalid))
			}
			if err := v.Check(e.ID, d); err != nil {
				return vaultFailure(err)
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			e, err = v.Edit(c.Context(), passphrase, e.ID, d)
			if err := keptFailure(c.ErrOrStderr(), err); err != nil {
				return err
			}
			return writeEntry(c, program, e)
		},
	}
	f.register(cmd)
	return cmd
}

// entryForChange refuses a change of the entry ref before anything is asked.
func entryForChange(program *cobracli.Program, ref string) (*vault.Vault, vault.Entry, error) {
	if err := vaultPersonOnly(program); err != nil {
		return nil, vault.Entry{}, err
	}
	v, err := existingVault()
	if err != nil {
		return nil, vault.Entry{}, err
	}
	e, err := v.Find(ref)
	if errors.Is(err, core.ErrNotFound) {
		// The argument could be a value typed in the wrong place, so it is not repeated.
		err = fmt.Errorf("%w: the vault has no such entry", core.ErrNotFound)
	}
	return v, e, vaultFailure(err)
}

func newVaultReplace(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "replace <entry>",
		Short: "Replace the value of an entry (a person at a terminal)",
		Long: "Replace the value of the entry, given by ID or name. The new value is typed hidden, one line. A value\n" +
			"shorter than " + strconv.Itoa(shortValueBytes) + " bytes stays readable in the log of a run.",
		Args: vaultArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			v, e, err := entryForChange(program, args[0])
			if err != nil {
				return err
			}
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			defer clear(passphrase)
			value, err := askHidden(c.ErrOrStderr(), "New value: ")
			if err != nil {
				return err
			}
			warnShortValue(c.ErrOrStderr(), value)
			e, err = v.ReplaceValue(c.Context(), passphrase, e.ID, value)
			if err := keptFailure(c.ErrOrStderr(), err); err != nil {
				return err
			}
			return writeEntry(c, program, e)
		},
	}
}

func newVaultRemove(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <entry>",
		Short: "Delete an entry and its value (a person at a terminal)",
		Long:  "Delete the entry, given by ID or name, with its value. The vault stays, also without an entry.",
		Args:  vaultArgs(1),
	}
	gate := program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.RunE = func(c *cobra.Command, args []string) error {
		v, e, err := entryForChange(program, args[0])
		if err != nil {
			return err
		}
		return gate.Run(cobracli.Request{Question: fmt.Sprintf("Delete the entry %q and its value?", e.Name)}, func() error {
			passphrase, err := askPassphrase(c.ErrOrStderr())
			if err != nil {
				return err
			}
			removed, err := v.Remove(c.Context(), passphrase, e.ID)
			if err := keptFailure(c.ErrOrStderr(), err); err != nil {
				return err
			}
			return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
				{Name: "removed", Value: removed.Name}, {Name: "id", Value: removed.ID}}})
		})
	}
	return cmd
}

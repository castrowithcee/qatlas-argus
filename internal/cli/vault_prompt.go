package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// maxTyped is below what every system takes on one line: macOS drops what goes beyond 1024 bytes, Linux beyond 4096,
// and neither says so.
const maxTyped = 1000

// askHidden reads one line from the terminal without showing it and refuses it where more was pasted. askLine reads
// one line that may be seen. Tests replace both.
var (
	askHidden = func(w io.Writer, prompt string) ([]byte, error) {
		secret, more, err := readHidden(int(os.Stdin.Fd()), func() { _, _ = fmt.Fprint(w, prompt) })
		_, _ = fmt.Fprintln(w)
		if err == nil && more {
			err = &cli.Failure{Code: output.CodeInvalidRequest, Usage: true,
				Message: "more than one line was pasted into a hidden input; it was discarded and nothing was stored",
				NextStep: "Type or paste one line. A value of several lines is entered in the terminal interface: run " +
					"`qargus` and open Settings, Vault."}
		}
		if err == nil && len(secret) > maxTyped {
			err = &cli.Failure{Code: output.CodeInvalidRequest, Usage: true,
				Message:  fmt.Sprintf("a terminal may cut a line of more than %d bytes; it was discarded and nothing was stored", maxTyped),
				NextStep: "Enter a longer value in the terminal interface: run `qargus` and open Settings, Vault."}
		}
		if err != nil {
			clear(secret)
			return nil, err
		}
		return secret, nil
	}
	askLine = func(w io.Writer, prompt string) (string, error) {
		_, _ = fmt.Fprint(w, prompt)
		var line []byte
		// One byte at a time: nothing typed ahead may be swallowed before a hidden read.
		for b := make([]byte, 1); ; {
			if _, err := os.Stdin.Read(b); err != nil {
				return "", err
			}
			if b[0] == '\n' {
				return strings.ToLower(strings.TrimSpace(string(line))), nil
			}
			line = append(line, b[0])
		}
	}
)

// askNewPassphrase asks for a new passphrase twice.
func askNewPassphrase(w io.Writer) ([]byte, error) {
	next, err := askHidden(w, "New passphrase: ")
	if err != nil {
		return nil, err
	}
	again, err := askHidden(w, "Repeat the new passphrase: ")
	defer clear(again)
	if err == nil && len(next) == 0 {
		err = vaultFailure(vault.ErrEmptyPassphrase)
	}
	if err == nil && !bytes.Equal(next, again) {
		err = &cli.Failure{Code: output.CodeInvalidRequest, Message: "the two passphrases do not match",
			NextStep: "Run the command again."}
	}
	if err != nil {
		clear(next)
		return nil, err
	}
	return next, nil
}

func askPassphrase(w io.Writer) ([]byte, error) { return askHidden(w, "Passphrase: ") }

// vaultPersonOnly refuses a change of the vault that no person at a terminal asks for. An open vault and the
// machine key prove no person.
func vaultPersonOnly(program *cobracli.Program) error {
	if !program.Agent() && atTerminal() {
		return nil
	}
	return &cli.Failure{Code: output.CodeAdminRequired, Usage: true,
		Message:       "only a person at a terminal can change the vault",
		NextStep:      "Run the command yourself at a terminal, without --agent.",
		AgentNextStep: "Ask the user to run the command at a terminal."}
}

// vaultArgs takes exactly n arguments. Unlike cobra's validators it never repeats one, which could be a secret
// typed in the wrong place.
func vaultArgs(n int) cobra.PositionalArgs {
	return func(c *cobra.Command, args []string) error {
		if len(args) == n {
			return nil
		}
		return fmt.Errorf("%s takes this many arguments: %d, not %d; secrets are only typed when asked", c.CommandPath(), n, len(args))
	}
}

// vaultOf is the vault of the data directory.
func vaultOf() (*vault.Vault, error) {
	dir, err := core.DataDir()
	if err != nil {
		return nil, err
	}
	return vault.New(dir), nil
}

// existingVault is vaultOf, refusing a missing vault before anything is asked.
func existingVault() (*vault.Vault, error) {
	v, err := vaultOf()
	if err != nil {
		return nil, err
	}
	there, err := v.Exists()
	if err != nil {
		return nil, err
	}
	if !there {
		return nil, vaultFailure(vault.ErrAbsent)
	}
	return v, nil
}

// vaultFailure turns an error of the vault into a diagnostic with a next step.
func vaultFailure(err error) error {
	var conflict *vault.ConflictError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, vault.ErrAbsent):
		return &cli.Failure{Code: output.CodeNotFound, Message: "there is no vault yet", Cause: err,
			NextStep: "`qargus vault add` creates it with the first value."}
	case errors.Is(err, vault.ErrWrongPassphrase):
		return &cli.Failure{Code: output.CodeAuth, Message: "wrong passphrase; nothing changed", Cause: err,
			NextStep: "Try again, or set a new one with `qargus vault reset-passphrase`."}
	case errors.Is(err, vault.ErrWrongRecoveryKey):
		return &cli.Failure{Code: output.CodeAuth, Message: "wrong recovery key; nothing changed", Cause: err,
			NextStep: "Try again with the recovery key that was shown last."}
	case errors.Is(err, vault.ErrEmptyPassphrase):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: "a passphrase must not be empty", Cause: err,
			NextStep: "Run the command again."}
	case errors.As(err, &conflict) && conflict.Project != "":
		return &cli.Failure{Code: output.CodeInvalidRequest, Cause: err, Usage: true,
			Message: fmt.Sprintf("the entry %q already sets %s for the project %q", conflict.Other.Name,
				conflict.Variable, projectLabel(conflict.Project)),
			NextStep: "Use another variable or assignment; see `qargus vault list`."}
	case errors.Is(err, core.ErrNotFound):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), Cause: err,
			NextStep: "Run `qargus vault list` to see the entries."}
	case errors.Is(err, core.ErrExists), errors.Is(err, core.ErrInvalid):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), Cause: err, Usage: true,
			NextStep: "Correct the request and repeat it."}
	}
	return err
}

// keptFailure is vaultFailure, except that a stored change that could not be kept open only warns.
func keptFailure(w io.Writer, err error) error {
	if errors.Is(err, vault.ErrStored) {
		_, _ = fmt.Fprintf(w, "warning: %v\nRun `qargus vault unlock`.\n", err)
		return nil
	}
	return vaultFailure(err)
}

// openKeptVault opens a vault that is kept unlocked, as the service does when it starts. A failure is only
// reported.
func openKeptVault(ctx context.Context, w io.Writer) {
	v, err := vaultOf()
	if err == nil {
		_, err = v.Open(ctx)
	}
	if err != nil {
		_, _ = fmt.Fprintf(w, "warning: the vault could not be opened: %v\n", err)
	}
}

// projectNamesByID are the names of the projects. An ID of a removed project is missing.
func projectNamesByID(ctx context.Context) (map[string]string, error) {
	names := map[string]string{}
	err := withStore(func(s *core.Store) error {
		all, err := s.Projects(ctx)
		for _, p := range all {
			names[p.ID] = p.Name
		}
		return err
	})
	return names, err
}

func labelOf(names map[string]string, id string) string {
	if name, ok := names[id]; ok {
		return name
	}
	return "removed project (" + id + ")"
}

func projectLabel(id string) string {
	names, err := projectNamesByID(context.Background())
	if err != nil {
		return id
	}
	return labelOf(names, id)
}

// entryProjects are the names of the projects of the entry; empty for an entry for all projects.
func entryProjects(names map[string]string, e vault.Entry) string {
	labels := make([]string, len(e.Projects))
	for i, id := range e.Projects {
		labels[i] = labelOf(names, id)
	}
	return strings.Join(labels, ", ")
}

package vault

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/castrowithcee/qatlas-kit/vaultproc"
)

// ErrLocked: the vault is locked and has what was asked for, or cannot tell whether it has.
var ErrLocked = errors.New("the vault is locked, open it with `qargus vault unlock`")

// Value is a value for the environment of a run.
type Value struct {
	Variable string `json:"variable"`
	Secret   []byte `json:"secret"`
}

// Values returns the values assigned to the project with the ID, for the environment of its runs; none without a
// vault. Like every use, it opens a vault that is kept unlocked, and it restarts the time until the vault locks.
//
// The vault process alone decides which values a project gets, from the encrypted document. Where the vault is
// locked, the plain list only tells whether to refuse with ErrLocked: a project without an entry there needs no value.
func (v *Vault) Values(ctx context.Context, project string) ([]Value, error) {
	if there, err := v.exists(); err != nil || !there {
		return nil, err
	}
	var values []Value
	open, err := v.ask(ctx, opValues, []byte(project), &values)
	if open {
		return usableValues(values, err)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	l, listErr := v.readList()
	if listErr == nil && len(ForProject(l.Entries, project)) == 0 {
		return nil, nil
	}
	return nil, lockedBy(err, listErr)
}

// lockedBy is ErrLocked with what else went wrong.
func lockedBy(causes ...error) error {
	if cause := errors.Join(causes...); cause != nil {
		return fmt.Errorf("%w: %w", ErrLocked, cause)
	}
	return ErrLocked
}

// ask opens a vault that is kept unlocked and reads the answer of the vault process to op into answer. It returns false
// where the vault is locked; the error then says why it could not be opened, if it should have been.
func (v *Vault) ask(ctx context.Context, op string, request []byte, answer any) (open bool, err error) {
	if _, open, err = v.open(ctx); !open {
		return false, err
	}
	if err = v.askProcess(ctx, op, request, answer); errors.Is(err, vaultproc.ErrNotRunning) {
		return false, nil // locked since it was found open
	}
	return true, err
}

func (v *Vault) askProcess(ctx context.Context, op string, request []byte, answer any) error {
	kv, err := v.kit()
	if err != nil {
		return err
	}
	client, err := v.client(kv)
	if err != nil {
		return err
	}
	call, err := client.CallLong(ctx, op, request)
	if err != nil {
		return err
	}
	defer call.Close()
	data, err := io.ReadAll(call)
	defer clear(data)
	if err != nil {
		return err
	}
	if json.Unmarshal(data, answer) != nil {
		return errors.New("the answer of the vault process cannot be read")
	}
	return nil
}

// usableValues passes the answer on unless it has a variable no run may get.
func usableValues(values []Value, err error) ([]Value, error) {
	if err != nil {
		return nil, err
	}
	for _, value := range values {
		// An entry of a release that allowed more variables may still be stored. The request for the run is valid, so the
		// error does not wrap core.ErrInvalid.
		if err := checkVariable(value.Variable); err != nil {
			return nil, fmt.Errorf("the vault has an entry that must be changed: %v", err)
		}
	}
	return values, nil
}

// sendValues answers opValues in the vault process.
func sendValues(_ context.Context, session *vaultproc.LongSession, project []byte) error {
	return sendAnswer(session, func(doc *document) any { return doc.valuesFor(string(project)) })
}

// sendAnswer sends what pick makes of the document and restarts the time until the vault locks.
func sendAnswer(session *vaultproc.LongSession, pick func(*document) any) error {
	var answer []byte
	err := session.Vault(func(held *vaultproc.Held) error {
		doc, err := decodeDocument(held.Document())
		if err != nil {
			return err
		}
		defer doc.wipe()
		held.Touch()
		answer, err = json.Marshal(pick(doc))
		return err
	})
	defer clear(answer)
	if err != nil {
		return err
	}
	_, err = session.Write(answer)
	return err
}

// valuesFor returns the values of the project, which share their bytes with the document.
func (d *document) valuesFor(project string) []Value {
	var out []Value
	for _, e := range ForProject(d.entries(), project) {
		out = append(out, Value{Variable: e.Variable, Secret: d.Entries[find(d.entries(), e.ID)].Value})
	}
	return out
}

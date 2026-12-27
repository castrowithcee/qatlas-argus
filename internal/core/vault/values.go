package vault

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/castrowithcee/qatlas-kit/vaultproc"
)

// ErrLocked: the vault is locked and has values for the project, or cannot tell whether it has.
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
	_, open, err := v.open(ctx)
	if open {
		values, askErr := v.askValues(ctx, project)
		if !errors.Is(askErr, vaultproc.ErrNotRunning) {
			return values, askErr
		}
		err = nil // locked since it was found open
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	l, listErr := v.readList()
	if listErr == nil && len(ForProject(l.Entries, project)) == 0 {
		return nil, nil
	}
	if cause := errors.Join(err, listErr); cause != nil {
		return nil, fmt.Errorf("%w: %w", ErrLocked, cause)
	}
	return nil, ErrLocked
}

func (v *Vault) askValues(ctx context.Context, project string) ([]Value, error) {
	kv, err := v.kit()
	if err != nil {
		return nil, err
	}
	client, err := v.client(kv)
	if err != nil {
		return nil, err
	}
	call, err := client.CallLong(ctx, opValues, []byte(project))
	if err != nil {
		return nil, err
	}
	defer call.Close()
	data, err := io.ReadAll(call)
	defer clear(data)
	if err != nil {
		return nil, err
	}
	var values []Value
	if json.Unmarshal(data, &values) != nil {
		return nil, errors.New("the answer of the vault process cannot be read")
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
	var answer []byte
	err := session.Vault(func(held *vaultproc.Held) error {
		doc, err := decodeDocument(held.Document())
		if err != nil {
			return err
		}
		defer doc.wipe()
		held.Touch()
		answer, err = json.Marshal(doc.valuesFor(string(project)))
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

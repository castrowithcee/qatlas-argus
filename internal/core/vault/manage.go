package vault

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	kitvault "github.com/castrowithcee/qatlas-kit/vault"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The bounds of SetLockAfter.
const (
	MinLockAfter = time.Minute
	MaxLockAfter = 365 * 24 * time.Hour
)

// Created is a new vault.
type Created struct {
	// Entry is the first entry; empty for a vault that was made with a Git token.
	Entry Entry
	// RecoveryKey resets a forgotten passphrase. It is shown once and stored nowhere.
	RecoveryKey string
	// OpenErr is why the vault is not open although it was created; nil where it is.
	OpenErr error
}

// Create makes the vault with its first entry and opens it. With keepUnlocked the vault stays open for good; see
// SetKeepUnlocked. An error means that there is no vault.
func (v *Vault) Create(ctx context.Context, passphrase []byte, d Details, value []byte, keepUnlocked bool) (Created, error) {
	defer clear(passphrase)
	defer clear(value)
	e := Entry{ID: newID(), Details: d}
	if err := errors.Join(check(nil, &e), checkValue(value)); err != nil {
		return Created{}, err
	}
	created, err := v.createWith(ctx, passphrase, &document{Entries: []secretEntry{{Entry: e, Value: value}}}, keepUnlocked)
	if err == nil {
		created.Entry = e
	}
	return created, err
}

// createWith makes the vault with what doc holds and opens it.
func (v *Vault) createWith(ctx context.Context, passphrase []byte, doc *document, keepUnlocked bool) (Created, error) {
	if len(passphrase) == 0 {
		return Created{}, ErrEmptyPassphrase
	}
	if err := os.MkdirAll(v.data, 0o700); err != nil {
		return Created{}, err
	}
	release, err := v.exclusive()
	if err != nil {
		return Created{}, err
	}
	defer release()
	kv, err := v.kit()
	if err != nil {
		return Created{}, err
	}
	defer kv.Forget()
	doc.settings = settings{KeepUnlocked: keepUnlocked, LockAfterSeconds: int64(DefaultLockAfter / time.Second)}
	recoveryKey, err := v.create(kv, passphrase, doc)
	if err != nil {
		return Created{}, err
	}
	created := Created{RecoveryKey: recoveryKey}
	if created.OpenErr = v.setMachineKey(kv, keepUnlocked); created.OpenErr == nil {
		// A process may still hold a vault that was deleted by hand.
		created.OpenErr = v.restart(ctx, kv)
	}
	return created, nil
}

// create writes the vault and returns its recovery key. A vault that did not come about completely is removed again.
func (v *Vault) create(kv *kitvault.Vault, passphrase []byte, doc *document) (recoveryKey string, err error) {
	data, err := doc.encode()
	if err != nil {
		return "", err
	}
	defer clear(data)
	if err := kv.CreateBytes(passphrase, data); errors.Is(err, kitvault.ErrExists) {
		return "", fmt.Errorf("%w: the vault", core.ErrExists)
	} else if err != nil {
		return "", err
	}
	if recoveryKey, err = kv.NewRecoveryKey(); err == nil {
		err = v.writeList(doc)
	}
	if err != nil {
		return "", errors.Join(err, v.removeFiles())
	}
	return recoveryKey, nil
}

// removeFiles removes the vault directory, the key first: without it the vault is gone, whatever else stays.
func (v *Vault) removeFiles() error {
	if err := removeFile(filepath.Join(v.Dir(), keyFileName)); err != nil {
		return err
	}
	return os.RemoveAll(v.Dir())
}

// change stores what do makes of the document and gives it to a running vault process. An error that wraps ErrStored
// means that the change itself holds.
func (v *Vault) change(ctx context.Context, passphrase []byte, do func(*document) error) error {
	defer clear(passphrase)
	return v.unlocked(passphrase, func(kv *kitvault.Vault, doc *document) error {
		if err := do(doc); err != nil {
			return err
		}
		if err := v.store(kv, doc); err != nil {
			return err
		}
		return stored(v.refresh(ctx, kv))
	})
}

func stored(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrStored, err)
}

// Add adds an entry with its value.
func (v *Vault) Add(ctx context.Context, passphrase []byte, d Details, value []byte) (Entry, error) {
	defer clear(value)
	e := Entry{ID: newID(), Details: d}
	err := v.change(ctx, passphrase, func(doc *document) error {
		if len(doc.Entries) >= MaxEntries {
			return invalid("the vault holds at most %d entries", MaxEntries)
		}
		if err := errors.Join(check(doc.entries(), &e), checkValue(value)); err != nil {
			return err
		}
		doc.Entries = append(doc.Entries, secretEntry{Entry: e, Value: value})
		return nil
	})
	return e, err
}

// changeEntry runs do on the entry ref names and returns the entry as it is afterwards.
func (v *Vault) changeEntry(ctx context.Context, passphrase []byte, ref string, do func(*document, int) error) (Entry, error) {
	var e Entry
	err := v.change(ctx, passphrase, func(doc *document) error {
		i := find(doc.entries(), ref)
		if i < 0 {
			return notFound(ref)
		}
		id := doc.Entries[i].ID
		e = doc.Entries[i].Entry
		if err := do(doc, i); err != nil {
			return err
		}
		if i := find(doc.entries(), id); i >= 0 {
			e = doc.Entries[i].Entry
		}
		return nil
	})
	return e, err
}

// ReplaceValue replaces the value of the entry with the ID or name ref.
func (v *Vault) ReplaceValue(ctx context.Context, passphrase []byte, ref string, value []byte) (Entry, error) {
	defer clear(value)
	return v.changeEntry(ctx, passphrase, ref, func(doc *document, i int) error {
		if err := checkValue(value); err != nil {
			return err
		}
		clear(doc.Entries[i].Value)
		doc.Entries[i].Value = value
		return nil
	})
}

// Edit replaces the name, the comment, the variable and the assignment of the entry ref; its ID and value stay.
func (v *Vault) Edit(ctx context.Context, passphrase []byte, ref string, d Details) (Entry, error) {
	return v.changeEntry(ctx, passphrase, ref, func(doc *document, i int) error {
		e := Entry{ID: doc.Entries[i].ID, Details: d}
		if err := check(doc.entries(), &e); err != nil {
			return err
		}
		doc.Entries[i].Entry = e
		return nil
	})
}

// Remove deletes the entry ref with its value and returns what it was. The vault stays, also without an entry.
func (v *Vault) Remove(ctx context.Context, passphrase []byte, ref string) (Entry, error) {
	return v.changeEntry(ctx, passphrase, ref, func(doc *document, i int) error {
		clear(doc.Entries[i].Value)
		doc.Entries = slices.Delete(doc.Entries, i, i+1)
		return nil
	})
}

// CheckLockAfter reports whether SetLockAfter takes the duration, before a person types the passphrase.
func CheckLockAfter(after time.Duration) error {
	if after < MinLockAfter || after > MaxLockAfter {
		return invalid("the time until the vault locks must be between %s and %s", MinLockAfter, MaxLockAfter)
	}
	return nil
}

// SetLockAfter sets how long the vault stays open without use while it is not kept unlocked. An open vault stays open
// and counts anew.
func (v *Vault) SetLockAfter(ctx context.Context, passphrase []byte, after time.Duration) error {
	defer clear(passphrase)
	if err := CheckLockAfter(after); err != nil {
		return err
	}
	return v.unlocked(passphrase, func(kv *kitvault.Vault, doc *document) error {
		doc.LockAfterSeconds = int64(after / time.Second)
		if err := v.store(kv, doc); err != nil {
			return err
		}
		_, open, err := v.processStatus(ctx)
		if !open && err == nil {
			return nil
		}
		return stored(v.restart(ctx, kv))
	})
}

// SetKeepUnlocked switches the permanently open vault on or off. On, the vault gets a machine key and is open
// afterwards. Off, it loses the machine key first and is locked afterwards.
func (v *Vault) SetKeepUnlocked(ctx context.Context, passphrase []byte, on bool) error {
	defer clear(passphrase)
	return v.unlocked(passphrase, func(kv *kitvault.Vault, doc *document) error {
		doc.KeepUnlocked = on
		if !on {
			return errors.Join(v.removeMachineKey(kv), v.store(kv, doc), v.end(ctx, kv))
		}
		if err := v.setMachineKey(kv, true); err != nil {
			return err
		}
		if err := v.store(kv, doc); err != nil {
			return err
		}
		return stored(v.restart(ctx, kv))
	})
}

// ChangePassphrase replaces the passphrase. The recovery key, the machine key and an open vault stay as they are.
func (v *Vault) ChangePassphrase(passphrase, next []byte) error {
	defer clear(next)
	defer clear(passphrase)
	if len(next) == 0 {
		return ErrEmptyPassphrase
	}
	return v.unlocked(passphrase, func(kv *kitvault.Vault, _ *document) error {
		return kv.ChangePassphraseBytes(passphrase, next)
	})
}

// ResetPassphrase sets a new passphrase with the recovery key, for a person who forgot the passphrase. Nothing else
// changes, and the recovery key stays valid.
func (v *Vault) ResetPassphrase(recoveryKey, next []byte) error {
	defer clear(next)
	defer clear(recoveryKey)
	if there, err := v.exists(); err != nil {
		return err
	} else if !there {
		return ErrAbsent
	}
	release, err := v.exclusive()
	if err != nil {
		return err
	}
	defer release()
	kv, err := v.kit()
	if err != nil {
		return err
	}
	return kv.ResetPassphraseBytes(recoveryKey, next)
}

// NewRecoveryKey replaces the recovery key and returns the new one, which is shown once and stored nowhere.
func (v *Vault) NewRecoveryKey(passphrase []byte) (string, error) {
	defer clear(passphrase)
	var key string
	err := v.unlocked(passphrase, func(kv *kitvault.Vault, _ *document) (err error) {
		key, err = kv.NewRecoveryKey()
		return err
	})
	return key, err
}

// Delete removes the vault with all values, its machine key and its process.
func (v *Vault) Delete(ctx context.Context, passphrase []byte) error {
	defer clear(passphrase)
	return v.unlocked(passphrase, func(kv *kitvault.Vault, _ *document) error {
		if err := v.removeMachineKey(kv); err != nil {
			return err
		}
		if err := v.end(ctx, kv); err != nil {
			return err
		}
		return v.removeFiles()
	})
}

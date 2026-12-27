// Package vault keeps secret values for tests in an encrypted vault of this machine and assigns them to projects. Apart
// from them it keeps the tokens of Git accesses, which no run ever gets. It is voluntary: without a vault nothing here
// creates a file or starts a process.
//
// The vault is a directory of the data directory. Its document holds the values and the settings, encrypted by the
// kit's package vault. Beside it lies a list of the entries without their values, in plain text and readable only by
// the user, so that names and assignments can be shown while the vault is locked. The list is a copy for display: no
// decision about a value rests on it, and every change and every unlock with the passphrase writes it anew.
//
// Once unlocked, a background process holds the vault open (the kit's package vaultproc). A vault that is kept
// unlocked has a machine key in a file beside the vault directory, with which Open and Status start that process again
// after it ended.
//
// Every function that changes values, assignments or settings takes the passphrase and checks it, also while the vault
// is open: an open vault and the machine key prove no person. Functions overwrite the secrets passed to them before
// they return. Only Values returns stored values, for the environment of a run, and only GitToken a token, for the fetch
// of its access. No error quotes one.
package vault

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/castrowithcee/qatlas-kit/filelock"
	kitvault "github.com/castrowithcee/qatlas-kit/vault"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

const (
	vaultDirName   = "vault"
	lockFileName   = "vault.lock"
	machineKeyName = "vault-machine-key"
	keyFileName    = "key.age"
	listFileName   = "entries.json"
)

// The failures a surface tells apart, beside core.ErrInvalid, core.ErrNotFound and core.ErrExists.
var (
	// ErrAbsent: there is no vault yet.
	ErrAbsent = kitvault.ErrAbsent
	// ErrWrongPassphrase and ErrWrongRecoveryKey: the secret does not open the vault, and nothing changed.
	ErrWrongPassphrase  = kitvault.ErrWrongPassphrase
	ErrWrongRecoveryKey = kitvault.ErrWrongRecoveryKey
	// ErrEmptyPassphrase: a new passphrase is empty.
	ErrEmptyPassphrase = kitvault.ErrEmptyPassphrase
	// ErrStored: the change is stored, but the vault process could not take it over, so the vault is not open.
	ErrStored = errors.New("the change is stored, but the vault could not be kept open")
)

// workFactor is the scrypt work factor of a new passphrase; 0 is the kit's default. Only tests lower it.
var workFactor int

// Vault is the vault of one data directory. It holds no secret itself.
type Vault struct{ data string }

// New returns the vault of the data directory, an absolute path as core.DataDir returns it, because the vault process
// runs in another working directory. The vault does not have to exist.
func New(dataDir string) *Vault { return &Vault{data: dataDir} }

// Dir is the directory of the vault. A copy of it opens only with the passphrase or the recovery key.
func (v *Vault) Dir() string { return filepath.Join(v.data, vaultDirName) }

// MachineKeyPath is the file that keeps the machine key while the vault is kept unlocked. Whoever can read it and the
// vault directory can read the values, and a copy of the whole data directory holds both.
func (v *Vault) MachineKeyPath() string { return filepath.Join(v.data, machineKeyName) }

func (v *Vault) kitOptions() kitvault.Options {
	return kitvault.Options{Dir: v.Dir(), Schemas: documentSchemas, WorkFactor: workFactor, RetryFiles: true,
		Files: kitvault.Files{Key: keyFileName, RecoveryKey: "recovery.age", MachineKey: "machine.age",
			Bridge: "bridge.age", PreviousKey: "previous.age", Recipient: "recipient.txt", Document: "document.age",
			Pending: "pending"}}
}

func (v *Vault) kit() (*kitvault.Vault, error) { return kitvault.New(v.kitOptions()) }

func (v *Vault) exists() (bool, error) {
	kv, err := v.kit()
	if err != nil {
		return false, err
	}
	state, err := kv.State()
	return state != kitvault.StateAbsent, err
}

// exclusive waits until no other process changes, opens or locks the vault, and keeps others from it until release.
// With it a start of the vault process and a lock never overlap, and calls at once start one process.
func (v *Vault) exclusive() (release func(), err error) {
	f, err := os.OpenFile(filepath.Join(v.data, lockFileName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := filelock.Lock(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() {
		_ = filelock.Unlock(f)
		_ = f.Close()
	}, nil
}

// unlocked runs do with the vault opened with the passphrase, which it checks in every case, and with its document.
// No other process changes the vault meanwhile.
func (v *Vault) unlocked(passphrase []byte, do func(*kitvault.Vault, *document) error) error {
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
	defer kv.Forget()
	if _, err := kv.UnlockVerifiedBytes(passphrase); err != nil {
		return err
	}
	doc, err := documentOf(kv)
	if err != nil {
		return err
	}
	defer doc.wipe()
	return do(kv, doc)
}

// Exists reports whether there is a vault. It changes and opens nothing.
func (v *Vault) Exists() (bool, error) { return v.exists() }

// State is what a person can do with the vault now.
type State string

// The states of the vault.
const (
	StateAbsent   State = "absent"
	StateLocked   State = "locked"
	StateUnlocked State = "unlocked"
)

// Status describes the vault without any secret.
type Status struct {
	State State
	// KeepUnlocked is the setting. A vault locked by hand stays locked until the next unlock with the passphrase, also
	// with the setting on.
	KeepUnlocked bool
	// LockAfter is how long the vault stays open without use while it is not kept unlocked.
	LockAfter time.Duration
	// LocksAt is when an unlocked vault locks unless it is used before; zero while it is kept unlocked.
	LocksAt time.Time
	// Problem says why a vault that should be open is not, or why its settings cannot be told; nil without one.
	Problem error
}

// Status reports the state of the vault. Like every use, it opens a vault that is kept unlocked; see Open.
func (v *Vault) Status(ctx context.Context) (Status, error) {
	there, err := v.exists()
	if err != nil {
		return Status{}, err
	}
	if !there {
		return Status{State: StateAbsent}, nil
	}
	st := Status{State: StateLocked}
	process, open, err := v.open(ctx)
	st.Problem = err
	l, err := v.readList()
	if err != nil {
		st.Problem = errors.Join(st.Problem, err)
	}
	st.KeepUnlocked, st.LockAfter = l.KeepUnlocked, l.lockAfter()
	if open {
		st.State = StateUnlocked
		if !st.KeepUnlocked {
			st.LocksAt = process.LocksAt
		}
	}
	return st, nil
}

// Entries lists the entries in the order of their creation, without their values, also while the vault is locked. It
// is empty without a vault.
func (v *Vault) Entries() ([]Entry, error) {
	there, err := v.exists()
	if err != nil || !there {
		return nil, err
	}
	l, err := v.readList()
	return l.Entries, err
}

// Find returns the entry with the ID or, where no ID matches, the name; case does not matter in a name.
func (v *Vault) Find(ref string) (Entry, error) {
	entries, err := v.Entries()
	if err != nil {
		return Entry{}, err
	}
	i := find(entries, ref)
	if i < 0 {
		return Entry{}, notFound(ref)
	}
	return entries[i], nil
}

// Check reports what the vault would refuse about d, before a person types a secret: for the entry ref, or for a new
// one with an empty ref.
func (v *Vault) Check(ref string, d Details) error {
	entries, err := v.Entries()
	if err != nil {
		return err
	}
	e := Entry{Details: d}
	if ref != "" {
		i := find(entries, ref)
		if i < 0 {
			return notFound(ref)
		}
		e.ID = entries[i].ID
	}
	return check(entries, &e)
}

func notFound(ref string) error {
	return fmt.Errorf("%w: the vault has no entry %q", core.ErrNotFound, ref)
}

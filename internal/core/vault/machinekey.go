package vault

import (
	"errors"
	"io/fs"
	"os"
	"runtime"

	kitvault "github.com/castrowithcee/qatlas-kit/vault"
)

var errMachineKeyAccess = errors.New("the machine key file is not a private file of this user and is not used; " +
	"unlock the vault with its passphrase to write a new one")

// hasMachineKey reports whether a file keeps a machine key; nothing is read.
func (v *Vault) hasMachineKey() bool {
	_, err := os.Lstat(v.MachineKeyPath())
	return err == nil
}

// setMachineKey gives the unlocked vault a new machine key, which ends an earlier one and every copy of it, or without
// keep takes the machine key away. The caller holds exclusive.
func (v *Vault) setMachineKey(kv *kitvault.Vault, keep bool) error {
	if !keep {
		return v.removeMachineKey(kv)
	}
	key, err := kv.NewMachineKey()
	if err != nil {
		return err
	}
	defer clear(key)
	return writePrivate(v.MachineKeyPath(), key)
}

// removeMachineKey removes the file that keeps the machine key, then the vault's own key file for it, so that no copy
// of the machine key opens the vault any more either. The vault may be locked.
func (v *Vault) removeMachineKey(kv *kitvault.Vault) error {
	return errors.Join(removeFile(v.MachineKeyPath()), kv.RemoveMachineKey())
}

// readMachineKey returns the machine key, nil without one.
func (v *Vault) readMachineKey() ([]byte, error) {
	info, err := os.Lstat(v.MachineKeyPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, errMachineKeyAccess
	}
	return os.ReadFile(v.MachineKeyPath())
}

// unlockWithMachineKey opens the locked vault for a vault process. Only the setting in the encrypted document decides
// whether that is allowed: where it is off, a machine key that is still there is taken away. It reports false without
// an error where the vault has no machine key to use.
func (v *Vault) unlockWithMachineKey(kv *kitvault.Vault) (bool, error) {
	key, err := v.readMachineKey()
	if err != nil || key == nil {
		return false, err
	}
	defer clear(key)
	if _, err := kv.UnlockWithMachineKey(key); err != nil {
		return false, err
	}
	doc, err := documentOf(kv)
	if err != nil {
		return false, err
	}
	defer doc.wipe()
	if !doc.KeepUnlocked {
		return false, v.removeMachineKey(kv)
	}
	return true, nil
}

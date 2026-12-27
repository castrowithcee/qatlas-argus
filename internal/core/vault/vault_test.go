package vault

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func TestWithoutAVaultNothingChanges(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	wantState(t, v, StateAbsent)
	if entries, err := v.Entries(); len(entries) != 0 || err != nil {
		t.Fatal(entries, err)
	}
	if open, err := v.Open(ctx); open || err != nil {
		t.Fatal(open, err)
	}
	ok(t, v.Lock(ctx))
	u := v.NewUpdate()
	ok(t, u.BeforeReplace(ctx, selfupdate.ReleaseFiles{}))
	if out, err := u.Finish(); out != UpdateNone || err != nil {
		t.Fatal(out, err)
	}
	wantIs(t, v.Unlock(ctx, pass()), ErrAbsent)
	wantIs(t, v.ResetPassphrase(secret("key"), pass()), ErrAbsent)
	_, err := v.Add(ctx, pass(), forAll("a", "A"), secret("value"))
	wantIs(t, err, ErrAbsent)
	_, err = v.Create(ctx, pass(), forAll("", "A"), secret("value"), true)
	wantIs(t, err, core.ErrInvalid)
	_, err = v.Create(ctx, nil, forAll("a", "A"), secret("value"), true)
	wantIs(t, err, ErrEmptyPassphrase)
	if _, err := os.Lstat(v.data); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the data directory exists: %v", err)
	}
}

func TestCreateUnlockLockReset(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	passphrase, value := pass(), secret("value")
	made, err := v.Create(ctx, passphrase, forAll("mail", "MAIL_TOKEN"), value, false)
	if err != nil || made.OpenErr != nil {
		t.Fatal(err, made.OpenErr)
	}
	wantCleared(t, passphrase, value)
	if !idPattern.MatchString(made.Entry.ID) || made.RecoveryKey == "" {
		t.Fatalf("created %+v", made.Entry)
	}
	st := wantState(t, v, StateUnlocked)
	if left := time.Until(st.LocksAt); st.LockAfter != 12*time.Hour || left > 12*time.Hour || left < 11*time.Hour {
		t.Fatalf("status %+v", st)
	}
	_, err = v.Create(ctx, pass(), forAll("mail", "MAIL_TOKEN"), secret("value"), false)
	wantIs(t, err, core.ErrExists)

	ok(t, v.Lock(ctx))
	wantState(t, v, StateLocked)
	wrong := secret("wrong")
	wantIs(t, v.Unlock(ctx, wrong), ErrWrongPassphrase)
	wantCleared(t, wrong)
	wantState(t, v, StateLocked)
	ok(t, v.Unlock(ctx, pass()))
	wantState(t, v, StateUnlocked)
	// Unlocking an open vault checks the passphrase as well.
	wantIs(t, v.Unlock(ctx, secret("wrong")), ErrWrongPassphrase)

	wantIs(t, v.ResetPassphrase(secret("key"), secret("new")), ErrWrongRecoveryKey)
	key, next := []byte(made.RecoveryKey), secret("new")
	ok(t, v.ResetPassphrase(key, next))
	wantCleared(t, key, next)
	ok(t, v.Lock(ctx))
	wantIs(t, v.Unlock(ctx, pass()), ErrWrongPassphrase)
	ok(t, v.Unlock(ctx, secret("new")))
	if got := storedValue(t, v, secret("new"), "mail"); got != string(secret("value")) {
		t.Fatal("the value changed with the passphrase")
	}
}

func TestEntriesChangeOnlyWithThePassphrase(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	mail := create(t, v, false).Entry
	before, err := os.ReadFile(v.listPath())
	ok(t, err)
	wrong := func() []byte { return secret("wrong") }
	wantState(t, v, StateUnlocked)
	_, addErr := v.Add(ctx, wrong(), forAll("a", "A"), secret("value"))
	_, replaceErr := v.ReplaceValue(ctx, wrong(), "mail", secret("other"))
	_, editErr := v.Edit(ctx, wrong(), "mail", forAll("a", "A"))
	_, removeErr := v.Remove(ctx, wrong(), "mail")
	_, keyErr := v.NewRecoveryKey(wrong())
	for name, err := range map[string]error{"add": addErr, "replace": replaceErr, "edit": editErr, "remove": removeErr,
		"recovery key": keyErr, "lock after": v.SetLockAfter(ctx, wrong(), time.Hour),
		"keep unlocked": v.SetKeepUnlocked(ctx, wrong(), true), "do not keep": v.SetKeepUnlocked(ctx, wrong(), false),
		"passphrase": v.ChangePassphrase(wrong(), secret("new")), "delete": v.Delete(ctx, wrong())} {
		if !errors.Is(err, ErrWrongPassphrase) {
			t.Errorf("%s: %v", name, err)
		}
		wantNoSecret(t, err)
	}
	if after, err := os.ReadFile(v.listPath()); err != nil || string(after) != string(before) || v.hasMachineKey() {
		t.Fatalf("something changed: %v", err)
	}
	if got := storedValue(t, v, pass(), "mail"); got != string(secret("value")) {
		t.Fatal("the value changed")
	}
	if e, err := v.Find(mail.ID); err != nil || e.Name != "mail" {
		t.Fatal(e, err)
	}
	wantState(t, v, StateUnlocked)
}

func TestManageEntries(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, false)
	passphrase, value := pass(), secret("shop")
	shop, err := v.Add(ctx, passphrase, forProjects("shop", "MAIL_TOKEN", "p1"), value)
	ok(t, err)
	wantCleared(t, passphrase, value)
	_, err = v.Add(ctx, pass(), forProjects("again", "MAIL_TOKEN", "p1"), secret("again"))
	wantIs(t, err, core.ErrExists)
	wantIs(t, v.Check("", forProjects("again", "MAIL_TOKEN", "p1")), core.ErrExists)
	ok(t, v.Check("shop", forProjects("shop", "MAIL_TOKEN", "p1", "p2")))

	edited, err := v.Edit(ctx, pass(), "SHOP", Details{Name: "store", Comment: "sandbox", Variable: "MAIL_TOKEN", Projects: []string{"p2"}})
	if err != nil || edited.ID != shop.ID || edited.Name != "store" || edited.Comment != "sandbox" {
		t.Fatal(edited, err)
	}
	value = secret("other")
	if _, err := v.ReplaceValue(ctx, pass(), shop.ID, value); err != nil {
		t.Fatal(err)
	}
	wantCleared(t, value)
	if got := storedValue(t, v, pass(), "store"); got != string(secret("other")) {
		t.Fatal("the value was not replaced")
	}
	_, err = v.ReplaceValue(ctx, pass(), "shop", secret("other"))
	wantIs(t, err, core.ErrNotFound)

	// Names stay readable while the vault is locked, and nothing in clear text holds a value.
	ok(t, v.Lock(ctx))
	entries, err := v.Entries()
	if err != nil || len(entries) != 2 || entries[1].Name != "store" || !slices.Equal(entries[1].Projects, []string{"p2"}) {
		t.Fatal(entries, err)
	}
	wantNoSecret(t, entries, wantState(t, v, StateLocked))
	wantNoSecretInFiles(t, v)

	if removed, err := v.Remove(ctx, pass(), "store"); err != nil || removed.ID != shop.ID {
		t.Fatal(removed, err)
	}
	if entries, err := v.Entries(); err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	wantState(t, v, StateLocked) // a change does not open a locked vault
}

func wantNoSecretInFiles(t *testing.T, v *Vault) {
	t.Helper()
	err := filepath.WalkDir(v.data, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		// The document stores a value as base64; "bm90LWEtcmVhb" is how the invented values start then.
		if strings.Contains(string(data), "not-a-real") || strings.Contains(string(data), "bm90LWEtcmVhb") {
			t.Errorf("%s holds a value", path)
		}
		if info, statErr := d.Info(); statErr == nil && runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s has the mode %v", path, info.Mode())
		}
		return err
	})
	ok(t, err)
}

func TestADamagedListIsWrittenAnewByAnUnlock(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, false)
	ok(t, os.WriteFile(v.listPath(), []byte("{"), 0o600))
	if _, err := v.Entries(); err == nil {
		t.Fatal("a damaged list was read")
	}
	if st, err := v.Status(ctx); err != nil || st.State != StateUnlocked || st.Problem == nil {
		t.Fatal(st, err)
	}
	ok(t, v.Unlock(ctx, pass()))
	if entries, err := v.Entries(); err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}

func TestChangePassphraseAndRecoveryKey(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	first := create(t, v, false).RecoveryKey
	wantIs(t, v.ChangePassphrase(pass(), nil), ErrEmptyPassphrase)
	ok(t, v.ChangePassphrase(pass(), secret("new")))
	wantState(t, v, StateUnlocked)
	wantIs(t, v.Unlock(ctx, pass()), ErrWrongPassphrase)
	second, err := v.NewRecoveryKey(secret("new"))
	if err != nil || second == first {
		t.Fatal("no new recovery key", err)
	}
	wantIs(t, v.ResetPassphrase([]byte(first), pass()), ErrWrongRecoveryKey)
	ok(t, v.ResetPassphrase([]byte(second), pass()))
	ok(t, v.Unlock(ctx, pass()))
}

func TestDeleteRemovesEverything(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, true)
	ok(t, v.Delete(ctx, pass()))
	wantState(t, v, StateAbsent)
	left, err := os.ReadDir(v.data)
	ok(t, err)
	for _, e := range left {
		if e.Name() != lockFileName && e.Name() != "run" {
			t.Errorf("%s is left", e.Name())
		}
	}
	endpoint, err := v.endpoint()
	ok(t, err)
	if pid, err := endpoint.Holder(ctx); err == nil {
		t.Fatalf("the vault process %d still runs", pid)
	}
	create(t, v, false)
}

func TestWhatASurfaceAsksBeforeASecret(t *testing.T) {
	v := newVault(t)
	if there, err := v.Exists(); there || err != nil {
		t.Fatal(there, err)
	}
	create(t, v, false)
	if there, err := v.Exists(); !there || err != nil {
		t.Fatal(there, err)
	}
	ok(t, CheckLockAfter(MinLockAfter))
	wantIs(t, CheckLockAfter(MaxLockAfter+1), core.ErrInvalid)
}

package vault

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func wantValues(t *testing.T, v *Vault, project string, want ...string) {
	t.Helper()
	values, err := v.Values(testContext(t), project)
	ok(t, err)
	var got []string
	for _, value := range values {
		got = append(got, value.Variable+"="+string(value.Secret))
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("%s gets %d values, want %d", project, len(got), len(want))
	}
}

func TestValuesReachOnlyTheirProjects(t *testing.T) {
	v := newVault(t)
	wantValues(t, v, "p1")
	if _, err := os.Stat(v.data); !os.IsNotExist(err) {
		t.Fatalf("asking without a vault left something: %v", err)
	}
	ctx := testContext(t)
	made := create(t, v, false)
	_, err := v.Edit(ctx, pass(), made.Entry.ID, forProjects("mail", "MAIL_TOKEN", "p1"))
	ok(t, err)
	// More than one message of the vault process holds.
	var large []string
	for _, name := range []string{"A", "B", "C", "D", "E"} {
		value := bytes.Repeat([]byte(name), MaxValueBytes)
		large = append(large, name+"="+string(value))
		_, err := v.Add(ctx, pass(), forProjects(name, name, "p2"), value)
		ok(t, err)
	}
	wantValues(t, v, "p1", "MAIL_TOKEN=not-a-real-value")
	wantValues(t, v, "p2", large...)
	wantValues(t, v, "p3")
}

func TestALockedVaultRefusesOnlyProjectsWithValues(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	made := create(t, v, true)
	_, err := v.Edit(ctx, pass(), made.Entry.ID, forProjects("mail", "MAIL_TOKEN", "p1"))
	ok(t, err)
	endProcess(t, v)
	wantValues(t, v, "p1", "MAIL_TOKEN=not-a-real-value") // the machine key opens the vault

	ok(t, v.Lock(ctx))
	wantValues(t, v, "p2")
	_, err = v.Values(ctx, "p1")
	wantIs(t, err, ErrLocked)
	ok(t, os.WriteFile(v.listPath(), []byte("{"), 0o600))
	_, err = v.Values(ctx, "p2")
	wantIs(t, err, ErrLocked)

	ok(t, v.Unlock(ctx, pass()))
	wantValues(t, v, "p1", "MAIL_TOKEN=not-a-real-value")
}

func TestVariablesThatStartProgramsAreRefused(t *testing.T) {
	for _, name := range []string{"PATH", "Path", "LD_PRELOAD", "dyld_insert_libraries", "BASH_ENV", "MAKEFLAGS", "JUST_JUSTFILE", "QARGUS_RUN"} {
		if err := check(nil, &Entry{Details: forAll("a", name)}); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"MAIL_PATH", "SHELL_TOKEN", "OLD_KEY"} {
		if err := check(nil, &Entry{Details: forAll("a", name)}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// An entry stored before a variable was refused stops the run and is not left out in silence.
func TestAStoredVariableThatIsRefusedIsNotHandedOut(t *testing.T) {
	v := newVault(t)
	create(t, v, false)
	ctx := testContext(t)
	ok(t, v.change(ctx, pass(), func(doc *document) error {
		doc.Entries[0].Variable = "PATH"
		return nil
	}))
	values, err := v.Values(ctx, "p1")
	if len(values) != 0 || err == nil || !strings.Contains(err.Error(), "PATH") {
		t.Fatalf("%d values, %v", len(values), err)
	}
	wantNoSecret(t, err)
}

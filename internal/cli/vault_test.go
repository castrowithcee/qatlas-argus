package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-kit/ptytest"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/releasefake"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// Invented secrets; no output may show one that starts like this.
const (
	testPass  = "not-a-real-passphrase"
	testNext  = "not-a-real-next-passphrase"
	testValue = "not-a-real-value"
)

// vaultSetup is setup with a runtime directory of its own, a person at a terminal and no vault process left behind.
// It returns the data directory and the directory of the project shop.
func vaultSetup(t *testing.T) (data, project string) {
	t.Helper()
	project = setup(t)
	if runtime.GOOS != "windows" {
		// Short, as a socket path has about 100 bytes and the temporary directory of macOS takes half of them.
		root, err := os.MkdirTemp("/tmp", "qv")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(root) })
		t.Setenv("XDG_RUNTIME_DIR", root)
	}
	data = os.Getenv(core.DataDirEnv)
	t.Cleanup(func() { lockTestVault(t, data) })
	terminal(t, true)
	return data, project
}

func lockTestVault(t *testing.T, data string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testwait.Scaled(time.Minute))
	defer cancel()
	if err := vault.New(data).Lock(ctx); err != nil {
		t.Errorf("the vault process may still run: %v", err)
	}
}

// typed makes the next prompts answer with the given lines, in their order. A prompt more fails the test.
func typed(t *testing.T, answers ...string) {
	t.Helper()
	oldHidden, oldLine := askHidden, askLine
	t.Cleanup(func() { askHidden, askLine = oldHidden, oldLine })
	next := func(prompt string) string {
		if len(answers) == 0 {
			t.Fatalf("unexpected prompt %q", prompt)
		}
		a := answers[0]
		answers = answers[1:]
		return a
	}
	askHidden = func(_ io.Writer, prompt string) ([]byte, error) { return []byte(next(prompt)), nil }
	askLine = func(_ io.Writer, prompt string) (string, error) { return next(prompt), nil }
}

// quiet runs qargus, expects success and no secret, and returns the output.
func quiet(t *testing.T, args ...string) string {
	t.Helper()
	code, out, errOut := run(t, args...)
	if code != 0 {
		t.Fatalf("%v: code %d, out %q, err %q", args, code, out, errOut)
	}
	if strings.Contains(out+errOut, "not-a-real") {
		t.Fatalf("%v shows a secret: %q %q", args, out, errOut)
	}
	return out
}

// refused runs qargus, expects the error code and no secret.
func refused(t *testing.T, code string, args ...string) string {
	t.Helper()
	exit, out, errOut := run(t, args...)
	if exit == 0 || !strings.Contains(errOut, code) || strings.Contains(out+errOut, "not-a-real") {
		t.Fatalf("%v: code %d, want %s, out %q, err %q", args, exit, code, out, errOut)
	}
	return errOut
}

func jsonOf(t *testing.T, args ...string) map[string]any {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal([]byte(quiet(t, append([]string{"--output", "json"}, args...)...)), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func wantVaultState(t *testing.T, want string) map[string]any {
	t.Helper()
	got := jsonOf(t, "vault", "status")
	if got["state"] != want {
		t.Fatalf("status %v, want %s", got, want)
	}
	return got
}

// createTestVault makes the vault with the entry mail for all projects and returns the recovery key.
func createTestVault(t *testing.T, keep string) string {
	t.Helper()
	typed(t, testPass, testPass, testValue, keep)
	got := jsonOf(t, "vault", "add", "--name", "mail", "--variable", "MAIL_TOKEN", "--all-projects")
	key, _ := got["recovery_key"].(string)
	if key == "" {
		t.Fatalf("no recovery key in %v", got)
	}
	return key
}

func TestVaultWithoutOne(t *testing.T) {
	data, _ := vaultSetup(t)
	typed(t)
	wantVaultState(t, "absent")
	if out := quiet(t, "--output", "json", "vault", "list"); strings.TrimSpace(out) != "[]" {
		t.Fatalf("list %q", out)
	}
	for _, args := range [][]string{{"unlock"}, {"edit", "mail", "--name", "x"}, {"replace", "mail"}, {"remove", "mail"},
		{"lock-after", "1h"}, {"keep-unlocked", "on"}, {"passphrase"}, {"reset-passphrase"}, {"recovery-key"}, {"delete"}} {
		refused(t, "not-found", append([]string{"vault"}, args...)...)
	}
	quiet(t, "vault", "lock")
	for _, name := range []string{"vault", "vault-machine-key", "qargus.db"} {
		if _, err := os.Stat(filepath.Join(data, name)); !os.IsNotExist(err) {
			t.Errorf("%s came about: %v", name, err)
		}
	}
}

func TestVaultEntries(t *testing.T) {
	_, project := vaultSetup(t)
	quiet(t, "project", "add", project)
	createTestVault(t, "n")

	typed(t, testPass, testValue+"-2")
	added := jsonOf(t, "vault", "add", "--name", "pay", "--variable", "PAY_KEY", "--project", "shop")
	if added["projects"] != "shop" || added["recovery_key"] != nil {
		t.Fatalf("added %v", added)
	}
	// A second value for the variable in one project is refused before anything is typed, naming the project.
	typed(t)
	msg := refused(t, "invalid-request", "vault", "add", "--name", "pay2", "--variable", "PAY_KEY", "--project", "shop")
	if !strings.Contains(msg, `"shop"`) {
		t.Fatal(msg)
	}
	typed(t, testPass)
	quiet(t, "vault", "edit", "pay", "--comment", "test payments", "--name", "payments")
	typed(t, testPass, testValue+"-3")
	quiet(t, "vault", "replace", "payments")

	// Entries of a removed project are still listed, also while locked.
	quiet(t, "project", "remove", "shop", "--yes")
	typed(t)
	quiet(t, "vault", "lock")
	if out := quiet(t, "--output", "json", "vault", "list"); !strings.Contains(out, "removed project (") || !strings.Contains(out, "test payments") {
		t.Fatalf("list %q", out)
	}
	typed(t, testPass)
	quiet(t, "vault", "remove", "payments", "--yes")
	typed(t, testPass)
	quiet(t, "vault", "delete", "--yes")
	wantVaultState(t, "absent")
}

func TestVaultUnlockAndReset(t *testing.T) {
	vaultSetup(t)
	recovery := createTestVault(t, "n")
	wantVaultState(t, "unlocked")

	typed(t)
	quiet(t, "vault", "lock")
	wantVaultState(t, "locked")
	typed(t, "not-a-real-wrong")
	refused(t, "auth", "vault", "unlock")
	typed(t, testPass)
	quiet(t, "vault", "unlock")
	wantVaultState(t, "unlocked")

	typed(t, recovery, testNext, testNext)
	quiet(t, "vault", "reset-passphrase")
	typed(t, testPass)
	refused(t, "auth", "vault", "unlock")
	typed(t, testNext, testPass, testPass)
	quiet(t, "vault", "passphrase")
	typed(t, testPass, testPass+"x", testPass)
	refused(t, "do not match", "vault", "passphrase")
	typed(t, testPass)
	if got := jsonOf(t, "vault", "recovery-key"); got["recovery_key"] == recovery || got["recovery_key"] == "" {
		t.Fatal(got)
	}
	typed(t, testPass)
	if got := jsonOf(t, "vault", "lock-after", "30m"); got["lock_after"] != "30m0s" {
		t.Fatal(got)
	}
}

func TestVaultKeepUnlocked(t *testing.T) {
	data, _ := vaultSetup(t)
	createTestVault(t, "n")

	// Switching the option on keeps a machine key, switching it off removes it and the vault stays locked.
	key := filepath.Join(data, "vault-machine-key")
	typed(t, testPass)
	quiet(t, "vault", "keep-unlocked", "on")
	if _, err := os.Stat(key); err != nil {
		t.Fatal(err)
	}
	typed(t, testPass)
	quiet(t, "vault", "keep-unlocked", "off")
	if _, err := os.Stat(key); !os.IsNotExist(err) {
		t.Fatalf("the machine key is still there: %v", err)
	}
	wantVaultState(t, "locked")
}

func TestVaultOnlyAPersonChanges(t *testing.T) {
	vaultSetup(t)
	createTestVault(t, "y")
	before := quiet(t, "--output", "json", "vault", "list")
	changes := [][]string{
		{"add", "--name", "other", "--variable", "OTHER", "--all-projects"}, {"edit", "mail", "--comment", "changed"},
		{"replace", "mail"}, {"remove", "mail", "--yes"}, {"unlock"}, {"lock"}, {"lock-after", "1h"},
		{"keep-unlocked", "off"}, {"keep-unlocked", "on"}, {"passphrase"}, {"reset-passphrase"}, {"recovery-key"},
		{"delete", "--yes"},
	}
	typed(t)
	for _, at := range []struct {
		terminal bool
		global   []string
	}{{true, []string{"--agent"}}, {false, nil}} {
		terminal(t, at.terminal)
		for _, args := range changes {
			refused(t, "admin-required", append(append(append([]string{}, at.global...), "vault"), args...)...)
		}
		wantVaultState(t, "unlocked")
		if after := quiet(t, "--output", "json", "vault", "list"); after != before {
			t.Fatalf("changed: %s", after)
		}
	}
}

func TestVaultRepeatsNoArgument(t *testing.T) {
	vaultSetup(t)
	createTestVault(t, "n")
	typed(t)
	secret := testValue
	for _, args := range [][]string{{secret}, {"add", secret}, {"unlock", secret}, {"replace", "mail", secret},
		{"replace", secret}, {"lock-after", secret}, {"keep-unlocked", secret}, {"status", "--" + "value=" + secret},
		{"replace", "mail", "-" + secret}} {
		code, out, errOut := run(t, append([]string{"vault"}, args...)...)
		if code == 0 || strings.Contains(out+errOut, secret) {
			t.Errorf("%v: code %d, out %q, err %q", args, code, out, errOut)
		}
	}
}

func TestUpdateSaysWhatItMeantForTheVault(t *testing.T) {
	vaultSetup(t)
	signer := releasefake.NewSigner(t)
	updateEnv(t, "v0.1.0", signer, signer, "v0.1.1", "v0.1.0")
	// updateEnv brings a data directory of its own.
	data := os.Getenv(core.DataDirEnv)
	t.Cleanup(func() { lockTestVault(t, data) })
	createTestVault(t, "n")
	// The vault process trusts only the real keys, so it does not hand the vault to the release of the test.
	code, out, errOut := run(t, "--output", "json", "update", "--yes")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil || got["vault"] != "locked" {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	wantVaultState(t, "locked")
}

// TestVaultAtATerminal runs the program at a real terminal: the secrets are typed hidden and never shown.
func TestVaultAtATerminal(t *testing.T) {
	data, _ := vaultSetup(t)
	at := func(args []string, dialog ...string) string {
		t.Helper()
		return atPseudoTerminal(t, 0, args, dialog...)
	}
	out := at([]string{"vault", "add", "--name", "mail", "--variable", "MAIL_TOKEN", "--all-projects"},
		"New passphrase:", testPass, "Repeat the new passphrase:", testPass, "Value:", testValue, "[y/N]", "y")
	for _, want := range []string{"RECOVERY_KEY", "Only values for tests", "vault-machine-key"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %q", want, out)
		}
	}
	refusesPastedLines(t)
	at([]string{"vault", "lock"})
	if _, err := os.Stat(filepath.Join(data, "vault-machine-key")); !os.IsNotExist(err) {
		t.Fatalf("lock kept the machine key: %v", err)
	}
}

// atPseudoTerminal runs the program at a terminal of its own, answers each prompt and returns what it showed, which
// holds no secret. An answer is sent with enter unless it ends in a null byte.
func atPseudoTerminal(t *testing.T, exit int, args []string, dialog ...string) string {
	t.Helper()
	term, err := ptytest.Start(ptytest.Command{Path: os.Args[0], Args: args,
		Env: append(os.Environ(), programEnv+"=1"), Size: ptytest.Size{Columns: 200, Rows: 50}})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	for i := 0; i < len(dialog); i += 2 {
		if err := term.WaitForText(testwait.Scaled(time.Minute), dialog[i]); err != nil {
			t.Fatalf("no prompt %q: %v: %s", dialog[i], err, term.Output())
		}
		if strings.HasSuffix(dialog[i], ":") {
			_ = term.WaitFor(testwait.Scaled(time.Minute), func(string) bool {
				echo, err := term.Echo()
				return err != nil || !echo
			})
		}
		answer, whole := strings.CutSuffix(dialog[i+1], "\x00")
		if !whole {
			answer += "\r"
		}
		if _, err := term.Write([]byte(answer)); err != nil {
			t.Fatal(err)
		}
	}
	code, err := term.Wait(testwait.Scaled(time.Minute))
	if code != exit || err != nil {
		t.Fatalf("code %d, %v: %s", code, err, term.Output())
	}
	if strings.Contains(term.Output(), "not-a-real") {
		t.Fatalf("a secret on the screen: %q", term.Output())
	}
	return term.Output()
}

// refusesPastedLines pastes several lines, with and without a last newline: they are refused and read away, and
// nothing is stored.
func refusesPastedLines(t *testing.T) {
	t.Helper()
	before := quiet(t, "--output", "json", "vault", "list")
	for _, pasted := range []string{testValue + "\r" + testValue + "-rest", testValue + "\r" + testValue + "-rest\x00"} {
		out := atPseudoTerminal(t, 2, []string{"vault", "add", "--name", "other", "--variable", "OTHER", "--all-projects"},
			"Passphrase:", testPass, "Value:", pasted)
		if !strings.Contains(out, "more than one line") {
			t.Errorf("no refusal in %q", out)
		}
	}
	out := atPseudoTerminal(t, 2, []string{"vault", "replace", "mail"}, "Passphrase:", testPass, "New value:", strings.Repeat("x", maxTyped+1))
	if !strings.Contains(out, "may cut a line") {
		t.Errorf("no refusal in %q", out)
	}
	if after := quiet(t, "--output", "json", "vault", "list"); after != before {
		t.Fatalf("stored: %s", after)
	}
}

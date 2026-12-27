package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/release"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// testVersion is the version of every vault process the tests start, and keysFile names the public keys it trusts in
// its data directory instead of the real ones.
const (
	testVersion = "v1.1.0"
	keysFile    = "test-release-keys"
)

// TestMain also is the vault process: the package starts its own program with the arguments of the hidden command.
func TestMain(m *testing.M) {
	workFactor = 4
	if len(os.Args) > 2 && os.Args[1] == ServeCommand && os.Args[2] == ServeVerb {
		if err := serveForTest(len(os.Args) > 3 && os.Args[3] == "--"+SuccessorFlag); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) > 1 && helpers[os.Args[1]] != nil {
		if err := helpers[os.Args[1]](os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// helpers are further programs a test runs from its own binary, by their first argument.
var helpers = map[string]func(args []string) error{}

func serveForTest(successor bool) error {
	dir, err := core.DataDir()
	if err != nil {
		return err
	}
	keys := release.TrustedKeys()
	raw, _ := os.ReadFile(filepath.Join(dir, keysFile))
	if key, _, _, _, err := ssh.ParseAuthorizedKey(raw); err == nil {
		keys = []ssh.PublicKey{key}
	}
	return New(dir).Serve(context.Background(), ServeOptions{Version: testVersion, Keys: keys, Successor: successor})
}

// newVault returns a vault in a data directory of its own that does not exist yet. Its process, if any, has ended when
// the test is over.
func newVault(t *testing.T) *Vault {
	t.Helper()
	if runtime.GOOS != "windows" {
		// Short, as a socket path has about 100 bytes and the temporary directory of macOS takes half of them.
		root, err := os.MkdirTemp("/tmp", "qv")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(root) })
		t.Setenv("XDG_RUNTIME_DIR", root)
	}
	v := New(filepath.Join(t.TempDir(), "data"))
	t.Cleanup(func() {
		if err := v.Lock(context.Background()); err != nil {
			t.Errorf("the vault process may still run: %v", err)
		}
	})
	return v
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testwait.Scaled(time.Minute))
	t.Cleanup(cancel)
	return ctx
}

// secret returns invented bytes, fresh for each call because the vault overwrites what it is given.
func secret(text string) []byte { return []byte("not-a-real-" + text) }

func pass() []byte { return secret("passphrase") }

func forAll(name, variable string) Details { return Details{Name: name, Variable: variable, All: true} }

func forProjects(name, variable string, projects ...string) Details {
	return Details{Name: name, Variable: variable, Projects: projects}
}

// create makes the vault with the entry "mail" for all projects.
func create(t *testing.T, v *Vault, keep bool) Created {
	t.Helper()
	made, err := v.Create(testContext(t), pass(), forAll("mail", "MAIL_TOKEN"), secret("value"), keep)
	if err != nil || made.OpenErr != nil {
		t.Fatal(err, made.OpenErr)
	}
	return made
}

func wantState(t *testing.T, v *Vault, want State) Status {
	t.Helper()
	st, err := v.Status(testContext(t))
	if err != nil || st.Problem != nil || st.State != want {
		t.Fatalf("status %+v, %v, want %s", st, err, want)
	}
	return st
}

// endProcess ends the vault process as a restart of the machine does: the machine key stays.
func endProcess(t *testing.T, v *Vault) {
	t.Helper()
	kv, err := v.kit()
	if err != nil {
		t.Fatal(err)
	}
	if err := v.end(testContext(t), kv); err != nil {
		t.Fatal(err)
	}
	if _, running, err := v.processStatus(testContext(t)); running || err != nil {
		t.Fatalf("running %v, %v after the end", running, err)
	}
}

// storedValue reads the value of the entry from the document on disk.
func storedValue(t *testing.T, v *Vault, passphrase []byte, name string) string {
	t.Helper()
	kv, err := v.kit()
	if err != nil {
		t.Fatal(err)
	}
	defer kv.Forget()
	if _, err := kv.UnlockVerifiedBytes(passphrase); err != nil {
		t.Fatal(err)
	}
	doc, err := documentOf(kv)
	if err != nil {
		t.Fatal(err)
	}
	i := find(doc.entries(), name)
	if i < 0 {
		t.Fatalf("no entry %q", name)
	}
	return string(doc.Entries[i].Value)
}

// wantNoSecret fails if a secret of the tests is in what a surface could show, formatted or as JSON.
func wantNoSecret(t *testing.T, shown ...any) {
	t.Helper()
	for _, s := range shown {
		data, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if err, ok := s.(error); ok {
			data = append(data, err.Error()...)
		}
		if all := string(data) + fmt.Sprintf("%v %+v %#v", s, s, s); strings.Contains(all, "not-a-real") {
			t.Fatalf("a secret in %s", all)
		}
	}
}

func wantCleared(t *testing.T, secrets ...[]byte) {
	t.Helper()
	for i, s := range secrets {
		if len(bytes.Trim(s, "\x00")) != 0 {
			t.Fatalf("the secret %d was not overwritten", i)
		}
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantIs(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
	wantNoSecret(t, err)
}

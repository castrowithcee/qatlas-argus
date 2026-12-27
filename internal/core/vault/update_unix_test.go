//go:build linux || darwin

package vault

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"
	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/release"
)

const updateHelper = "test-update"

func init() { helpers[updateHelper] = updateForTest }

// updateForTest plays the running program of an update: it creates a vault, replaces its own file with the program at
// args[0] between the hooks and prints the outcome and the state the installed program finds. args[1] is the directory
// of the release files and args[2] the name of the archive.
func updateForTest(args []string) error {
	dir, err := core.DataDir()
	if err != nil {
		return err
	}
	v, ctx := New(dir), context.Background()
	made, err := v.Create(ctx, pass(), forAll("mail", "MAIL_TOKEN"), secret("value"), false)
	if err = errors.Join(err, made.OpenErr); err != nil {
		return err
	}
	files := selfupdate.ReleaseFiles{Checksums: filepath.Join(args[1], "checksums.txt"),
		Signature: filepath.Join(args[1], release.SignatureAsset), Archive: filepath.Join(args[1], args[2]), ArchiveName: args[2]}
	u := v.NewUpdate()
	if err := u.BeforeReplace(ctx, files); err != nil {
		return err
	}
	own, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.Rename(args[0], own); err != nil {
		return err
	}
	u.AfterReplace(ctx, files)
	outcome, why := u.Finish()
	fmt.Println(outcome, why)
	return nil
}

func init() {
	helpers["test-status"] = func([]string) error {
		dir, err := core.DataDir()
		if err != nil {
			return err
		}
		st, err := New(dir).Status(context.Background())
		fmt.Println(st.State, st.Problem)
		return err
	}
	helpers["test-lock"] = func([]string) error {
		dir, err := core.DataDir()
		if err != nil {
			return err
		}
		return New(dir).Lock(context.Background())
	}
}

func TestAnUpdateHandsTheVaultOnlyForward(t *testing.T) {
	program, err := os.ReadFile(os.Args[0])
	ok(t, err)
	signer := releasetest.NewSigner(t)
	for _, c := range []struct {
		version       string
		outcome, then string
	}{{"v1.2.0", "kept <nil>", "unlocked <nil>"}, {testVersion, "kept <nil>", "unlocked <nil>"}, {"v1.0.9", "locked", "locked <nil>"}} {
		t.Run(c.version, func(t *testing.T) {
			v := newVault(t)
			t.Setenv(core.DataDirEnv, v.data)
			ok(t, os.MkdirAll(v.data, 0o700))
			ok(t, os.WriteFile(filepath.Join(v.data, keysFile), ssh.MarshalAuthorizedKey(signer.PublicKey()), 0o600))
			dir, name := t.TempDir(), release.ArchiveName(c.version)
			assets := releasetest.Release(t, signer, release.Namespace, release.SignatureAsset, map[string][]byte{
				name: releasetest.Archive(t, name, releasetest.File{Name: "bin/" + release.Program, Body: program})})
			for file, body := range assets {
				ok(t, os.WriteFile(filepath.Join(dir, file), body, 0o600))
			}
			installed, next := filepath.Join(dir, release.Program), filepath.Join(dir, "next")
			ok(t, os.WriteFile(installed, program, 0o700))
			ok(t, os.WriteFile(next, program, 0o700))
			run := func(args ...string) string {
				out, err := exec.CommandContext(testContext(t), installed, args...).CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %s", err, out)
				}
				return strings.TrimSpace(string(out))
			}
			if got := run(updateHelper, next, dir, name); !strings.HasPrefix(got, c.outcome) {
				t.Fatalf("the update says %q, want %q", got, c.outcome)
			}
			if got := run("test-status"); got != c.then {
				t.Fatalf("the installed program finds the vault %q, want %q", got, c.then)
			}
			run("test-lock")
			if got := run("test-status"); got != "locked <nil>" {
				t.Fatalf("after a lock the vault is %q", got)
			}
		})
	}
}

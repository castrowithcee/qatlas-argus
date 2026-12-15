package upgrade

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/selfupdate"
)

func offline(t *testing.T, version string) *Updater {
	t.Helper()
	u, err := New(Config{Version: version, API: func() string { return "http://127.0.0.1:1/repos/example/qargus" },
		Keys:       func() []ssh.PublicKey { return nil },
		Executable: func() (string, error) { return filepath.Join(t.TempDir(), "qargus"), nil }})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestADevelopmentBuildNeverLooksForARelease(t *testing.T) {
	for _, v := range []string{"", "dev"} {
		u := offline(t, v)
		if _, err := u.Check(context.Background()); !u.Development() || !errors.Is(err, selfupdate.ErrDevelopmentBuild) {
			t.Fatalf("version %q: development %v, error %v", v, u.Development(), err)
		}
	}
	if offline(t, "v0.1.0").Development() {
		t.Fatal("a release counts as a development build")
	}
}

func TestNewNamesAProgramThatCannotBeFound(t *testing.T) {
	_, err := New(Config{Version: "v0.1.0", Executable: func() (string, error) { return "", errors.New("gone") }})
	if err == nil {
		t.Fatal("no error")
	}
}

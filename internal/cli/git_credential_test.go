package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

func TestTheCredentialHelperIsHiddenAndSilentOutsideAFetch(t *testing.T) {
	var out, errs bytes.Buffer
	if code := Run([]string{core.GitCredentialCommand, "get"}, &out, &errs); code == 0 || out.Len() != 0 || !strings.Contains(errs.String(), "only Git gets an answer") {
		t.Fatalf("code %d, output %q, %s", code, &out, &errs)
	}
	errs.Reset()
	if code := Run([]string{"--help"}, &out, &errs); code != 0 || strings.Contains(out.String()+errs.String(), core.GitCredentialCommand) {
		t.Fatalf("code %d, the help names the hidden command", code)
	}
}

// The commands get the token from the vault, and Git gets it from the hidden command.
func TestACommandFetchesWithATokenOfTheVault(t *testing.T) {
	token := rand.Text()
	data, project := vaultSetup(t)
	testgit.Init(t, project)
	g := testgit.NewServer(t)
	g.Trust(t, "")
	g.Passwords["acme"] = []string{token}
	g.AddRepo(t, "acme/shop.git")
	testgit.Run(t, project, "remote", "add", "origin", g.URL+"/acme/shop.git")
	quiet(t, "project", "add", project, "--name", "shop")
	err := withStore(func(s *core.Store) error {
		_, _, err := vault.New(data).AddGitAccess(context.Background(), s, core.GitAccess{Name: "acme", Server: "git.example.com", Address: g.URL},
			vault.GitSecrets{Token: []byte(token), Passphrase: []byte(testPass), Create: true})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		if out := quiet(t, "--output", "json", "git-access", "check", "acme"); !strings.Contains(out, want) {
			t.Fatalf("want %s in %s", want, out)
		}
	}
	check(`"reached":true`)
	quiet(t, "vault", "lock")
	check("qargus vault unlock")
}

package cli

import (
	"crypto/rand"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// noToken runs qargus, expects success and none of the tokens in its output, and returns the output.
func noToken(t *testing.T, tokens []string, args ...string) string {
	t.Helper()
	code, out, errOut := run(t, args...)
	if code != 0 {
		t.Fatalf("%v: code %d, out %q, err %q", args, code, out, errOut)
	}
	for _, token := range tokens {
		if strings.Contains(out+errOut, token) {
			t.Fatalf("%v shows a token: %q %q", args, out, errOut)
		}
	}
	return out
}

func wantSource(t *testing.T, source string, stored bool) {
	t.Helper()
	m := jsonOf(t, "--agent", "git-access", "show", "work")
	if m["source"] != source || m["token_stored"] != stored {
		t.Fatalf("want source %s, stored %v: %v", source, stored, m)
	}
}

func TestGitAccessKeepsReplacesAndDropsATokenOfTheVault(t *testing.T) {
	vaultSetup(t)
	tokens := []string{rand.Text(), rand.Text(), rand.Text()}
	typed(t, tokens[0], testPass, testPass, "n")
	out := noToken(t, tokens, "--output", "json", "git-access", "add", "--name", "work", "--server", "git.example.com", "--token")
	if decodeRun(t, out)["recovery_key"] == "" || decodeRun(t, out)["token_stored"] != true {
		t.Fatalf("add: %s", out)
	}
	wantSource(t, "vault", true)
	if list := noToken(t, tokens, "--output", "json", "git-access", "list"); !strings.Contains(list, `"token_stored":true`) {
		t.Fatalf("list: %s", list)
	}
	typed(t, tokens[1], testPass)
	noToken(t, tokens, "git-access", "set", "work", "--token")
	typed(t, testPass)
	noToken(t, tokens, "git-access", "set", "work", "--remove-token")
	wantSource(t, "vault", false)
	typed(t, tokens[2], testPass)
	noToken(t, tokens, "git-access", "set", "work", "--token")
	// The helper takes the token out; it works while the vault is locked.
	quiet(t, "vault", "lock")
	wantSource(t, "vault", true)
	typed(t, testPass)
	noToken(t, tokens, "git-access", "set", "work", "--helper", testHelper)
	wantSource(t, "helper", false)
	typed(t, tokens[0], testPass)
	noToken(t, tokens, "git-access", "set", "work", "--token")
	typed(t, testPass)
	noToken(t, tokens, "git-access", "remove", "work", "--yes")
	if list := noToken(t, tokens, "--output", "json", "git-access", "list"); strings.TrimSpace(list) != "[]" {
		t.Fatalf("list: %s", list)
	}
}

func TestGitAccessRefusesBothSourcesAndABadToken(t *testing.T) {
	vaultSetup(t)
	typed(t)
	add := []string{"git-access", "add", "--name", "work", "--server", "git.example.com"}
	refused(t, "invalid-request", append(add, "--token", "--helper", testHelper)...)
	typed(t, " ")
	refused(t, "invalid-request", append(add, "--token")...)
	wantVaultState(t, "absent")
}

// A run of a commit needs the token of its access, so a locked vault is named with its code.
func TestARunOfACommitSaysThatTheVaultIsLocked(t *testing.T) {
	_, project := vaultSetup(t)
	testgit.Init(t, project)
	testgit.Run(t, project, "remote", "add", "origin", "https://git.example.com/acme/shop.git")
	quiet(t, "project", "add", project, "--name", "shop")
	typed(t, rand.Text(), testPass, testPass, "n")
	jsonOf(t, "git-access", "add", "--name", "work", "--server", "git.example.com", "--token")
	quiet(t, "vault", "lock")
	refused(t, "vault-locked", "test", "run", "shop", "show", "--commit", strings.Repeat("a", 40))
}

package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

const gitServer = "git.example.com"

// newStore is the database beside the vault, with an access that has a credential helper.
func newStore(t *testing.T, v *Vault) *core.Store {
	t.Helper()
	s, err := core.OpenStoreAt(v.data)
	ok(t, err)
	t.Cleanup(func() { _ = s.Close() })
	s.UseGitTokens(v)
	_, err = s.AddGitAccess(testContext(t), core.GitAccess{Name: "helper", Server: gitServer, Helper: "store"})
	ok(t, err)
	return s
}

func wantToken(t *testing.T, v *Vault, a core.GitAccess, want string) {
	t.Helper()
	got, err := v.GitToken(testContext(t), a.ID, a.Origin())
	server, serverErr := v.GitTokenServer(a.ID)
	switch {
	case want == "" && (!errors.Is(err, errNoGitToken) || server != "" || serverErr != nil):
		t.Fatalf("a token for %q: %v, %v", server, err, serverErr)
	case want != "" && (err != nil || string(got) != "not-a-real-"+want || server != a.Origin()):
		t.Fatalf("the token is not %s: %v, %v, server %q", want, err, serverErr, server)
	}
}

// documentText is the decrypted document on disk.
func documentText(t *testing.T, v *Vault) string {
	t.Helper()
	kv, err := v.kit()
	ok(t, err)
	defer kv.Forget()
	_, err = kv.UnlockVerifiedBytes(pass())
	ok(t, err)
	data, err := kv.Document()
	ok(t, err)
	return string(data)
}

func TestTheFirstTokenMakesTheVault(t *testing.T) {
	v := newVault(t)
	s := newStore(t, v)
	ctx := testContext(t)
	in := GitSecrets{Token: secret("token\n"), Passphrase: pass()}
	if _, _, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: gitServer}, in); !errors.Is(err, ErrAbsent) {
		t.Fatal(err)
	}
	wantCleared(t, in.Token, in.Passphrase)
	if _, err := s.FindGitAccess(ctx, "acme"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("an access without its token stayed: %v", err)
	}
	in = GitSecrets{Token: secret("token\n"), Passphrase: pass(), Create: true}
	a, made, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: gitServer, Helper: "store"}, in)
	if err != nil || made.OpenErr != nil || made.RecoveryKey == "" || a.Source != core.GitSourceVault || a.Helper != "" {
		t.Fatalf("%+v, %v, %v", a, made.OpenErr, err)
	}
	wantCleared(t, in.Token, in.Passphrase)
	wantToken(t, v, a, "token")
	if entries, err := v.Entries(); err != nil || len(entries) != 0 {
		t.Fatalf("entries %+v, %v", entries, err)
	}
}

func TestATokenIsNoValueForTests(t *testing.T) {
	v := newVault(t)
	create(t, v, false)
	s := newStore(t, v)
	ctx := testContext(t)
	a, _, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: gitServer}, GitSecrets{Token: secret("token"), Passphrase: pass()})
	ok(t, err)
	values, err := v.Values(ctx, a.ID)
	if err != nil || len(values) != 1 || values[0].Variable != "MAIL_TOKEN" {
		t.Fatalf("%d values, %v", len(values), err)
	}
	entries, err := v.Entries()
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries %+v, %v", entries, err)
	}
	if _, err := v.Find(a.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("the token is found as an entry: %v", err)
	}
	_, err = v.Remove(ctx, pass(), a.ID)
	wantIs(t, err, core.ErrNotFound)
	wantToken(t, v, a, "token")
	if l, err := os.ReadFile(v.listPath()); err != nil || bytes.Contains(l, []byte("not-a-real")) || !bytes.Contains(l, []byte(a.ID)) {
		t.Fatalf("list %s, %v", l, err)
	}
}

func TestATokenIsOnlyForItsServer(t *testing.T) {
	v := newVault(t)
	create(t, v, false)
	s := newStore(t, v)
	ctx := testContext(t)
	a, _, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: gitServer}, GitSecrets{Token: secret("token"), Passphrase: pass()})
	ok(t, err)
	if got, err := v.GitToken(ctx, a.ID, "https://other.example.com"); got != nil || err == nil || !strings.Contains(err.Error(), "only for "+gitServer) {
		t.Fatalf("%d bytes, %v", len(got), err)
	}
	address := "https://other.example.com:8443"
	_, _, err = v.ChangeGitAccess(ctx, s, "acme", core.GitAccessChange{Address: &address}, GitSecrets{})
	wantIs(t, err, core.ErrInvalid)
	b, _, err := v.ChangeGitAccess(ctx, s, "acme", core.GitAccessChange{Address: &address}, GitSecrets{Token: secret("next"), Passphrase: pass()})
	if err != nil || b.ID != a.ID || b.Address != address {
		t.Fatalf("%+v, %v", b, err)
	}
	wantToken(t, v, b, "next")
	if text := documentText(t, v); strings.Count(text, a.ID) != 1 {
		t.Fatal("the earlier token stayed")
	}
}

func TestTheSourceChangesBothWays(t *testing.T) {
	v := newVault(t)
	create(t, v, false)
	s := newStore(t, v)
	ctx := testContext(t)
	old, err := s.FindGitAccess(ctx, "helper")
	ok(t, err)
	_, _, err = v.ChangeGitAccess(ctx, s, "helper", core.GitAccessChange{}, GitSecrets{Token: secret("token"), Passphrase: secret("wrong")})
	wantIs(t, err, ErrWrongPassphrase)
	if a, _ := s.FindGitAccess(ctx, "helper"); a.Source != core.GitSourceHelper || a.Helper != "store" {
		t.Fatalf("a refused change: %+v", a)
	}
	a, _, err := v.ChangeGitAccess(ctx, s, "helper", core.GitAccessChange{}, GitSecrets{Token: secret("token"), Passphrase: pass()})
	if err != nil || a.ID != old.ID || a.Source != core.GitSourceVault || a.Helper != "" {
		t.Fatalf("%+v, %v", a, err)
	}
	wantToken(t, v, a, "token")

	// Back again works from the locked vault, but not without the passphrase.
	ok(t, v.Lock(ctx))
	helper := "store"
	_, _, err = v.ChangeGitAccess(ctx, s, "helper", core.GitAccessChange{Helper: &helper}, GitSecrets{Passphrase: secret("wrong")})
	wantIs(t, err, ErrWrongPassphrase)
	a, _, err = v.ChangeGitAccess(ctx, s, "helper", core.GitAccessChange{Helper: &helper}, GitSecrets{Passphrase: pass()})
	if err != nil || a.ID != old.ID || a.Source != core.GitSourceHelper || a.Helper != helper {
		t.Fatalf("%+v, %v", a, err)
	}
	wantToken(t, v, a, "")
	if text := documentText(t, v); strings.Contains(text, a.ID) {
		t.Fatal("the token stayed in the vault")
	}
	comment := "no secret needed"
	_, _, err = v.ChangeGitAccess(ctx, s, "helper", core.GitAccessChange{Comment: &comment}, GitSecrets{})
	ok(t, err)
}

func TestRemovingTheAccessRemovesTheToken(t *testing.T) {
	v := newVault(t)
	create(t, v, false)
	s := newStore(t, v)
	ctx := testContext(t)
	a, _, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: gitServer}, GitSecrets{Token: secret("token"), Passphrase: pass()})
	ok(t, err)
	ok(t, v.Lock(ctx))
	if server, err := v.GitTokenServer(a.ID); err != nil || server != a.Origin() {
		t.Fatalf("the locked vault does not tell of the token: %q, %v", server, err)
	}
	if _, err := v.GitToken(ctx, a.ID, a.Origin()); !errors.Is(err, ErrLocked) {
		t.Fatal(err)
	}
	for _, p := range [][]byte{nil, secret("wrong")} {
		if _, _, err = v.RemoveGitAccess(ctx, s, "acme", p); err == nil {
			t.Fatal("removed without the passphrase")
		}
		if _, err := s.FindGitAccess(ctx, "acme"); err != nil {
			t.Fatalf("the access is gone and its token is not: %v", err)
		}
	}
	// The second of the two steps fails: the access stays without its token, and the same call completes it.
	ok(t, v.RemoveGitToken(ctx, pass(), a.ID))
	wantState(t, v, StateLocked)
	if text := documentText(t, v); strings.Contains(text, a.ID) {
		t.Fatal("the token stayed in the vault")
	}
	_, _, err = v.RemoveGitAccess(ctx, s, "acme", nil)
	ok(t, err)
	if _, err := s.FindGitAccess(ctx, "acme"); !errors.Is(err, core.ErrNotFound) {
		t.Fatal(err)
	}
	_, _, err = v.RemoveGitAccess(ctx, s, "helper", nil)
	ok(t, err)
}

func TestTokensAreChecked(t *testing.T) {
	for _, token := range []string{"", " \n", "a\nb", "a\x00b", "\xff", strings.Repeat("a", MaxGitTokenBytes+1)} {
		if err := CheckGitToken([]byte(token)); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%.10q: %v", token, err)
		}
	}
}

// An earlier release reads only version 1. It would drop the tokens with its next change, so it must refuse the document
// while there is one, and take it again afterwards.
func TestOnlyADocumentWithTokensHasTheNewVersion(t *testing.T) {
	v := newVault(t)
	create(t, v, false)
	s := newStore(t, v)
	version := func() int {
		var d struct{ Schema int }
		ok(t, json.Unmarshal([]byte(documentText(t, v)), &d))
		return d.Schema
	}
	if version() != 1 {
		t.Fatal("a vault without tokens is closed to an earlier release")
	}
	ctx := testContext(t)
	a, _, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: gitServer}, GitSecrets{Token: secret("token"), Passphrase: pass()})
	ok(t, err)
	if version() != 2 {
		t.Fatal("an earlier release would drop the token")
	}
	// A change of a value keeps the token.
	_, err = v.ReplaceValue(ctx, pass(), "mail", secret("other"))
	ok(t, err)
	wantToken(t, v, a, "token")
	ok(t, v.RemoveGitToken(context.WithoutCancel(ctx), pass(), a.ID))
	if version() != 1 {
		t.Fatal("the version stayed without a token")
	}
}

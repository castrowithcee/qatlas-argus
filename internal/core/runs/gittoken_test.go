package runs

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// lockAfterUse is a vault that somebody locks once it gave the next token, if lock is set.
type lockAfterUse struct {
	*vault.Vault
	lock atomic.Bool
}

func (l *lockAfterUse) GitToken(ctx context.Context, access, server string) ([]byte, error) {
	token, err := l.Vault.GitToken(ctx, access, server)
	if l.lock.Swap(false) {
		err = errors.Join(err, l.Lock(ctx))
	}
	return token, err
}

// tokenRepo is the watched project "site", whose private repository Git reaches with a token of a real vault.
type tokenRepo struct {
	s      *core.Store
	v      *lockAfterUse
	g      *testgit.Server
	work   string
	secret string
}

func tokenSetup(t *testing.T) *tokenRepo {
	t.Helper()
	ctx, s, secret := context.Background(), openStore(t), newSecret()
	v, _ := realVault(t, s, "invented-value")
	r := &tokenRepo{s: s, v: &lockAfterUse{Vault: v}, work: t.TempDir(), secret: secret}
	s.UseGitTokens(r.v)
	dir := t.TempDir()
	testgit.Init(t, dir)
	r.g = testgit.NewServer(t)
	r.g.Trust(t, "")
	r.g.Passwords["acme"] = []string{secret}
	_, _, err := v.AddGitAccess(ctx, s, core.GitAccess{Name: "acme", Server: "git.example.com", Address: r.g.URL},
		vault.GitSecrets{Token: []byte(secret), Passphrase: vaultPass()})
	must(t, err)
	testgit.Run(t, dir, "remote", "add", "origin", r.g.URL+"/acme/site.git")
	testgit.Run(t, r.work, "init", "-q", "-b", "main")
	r.push(t, "one")
	_, err = s.AddProject(ctx, dir, "site")
	must(t, err)
	branches, recipe := "main", "show"
	_, err = s.SetWatch(ctx, "site", core.WatchChange{Branches: &branches, Recipe: &recipe})
	must(t, err)
	return r
}

func (r *tokenRepo) push(t *testing.T, name string) string {
	t.Helper()
	testgit.Commit(t, r.work, name, map[string]string{"Makefile": "show:\n\t@env; echo done\n", "name.txt": name})
	r.g.Push(t, r.work, "acme/site.git")
	return testgit.Head(t, r.work)
}

func (r *tokenRepo) message(t *testing.T) string {
	t.Helper()
	p, err := r.s.FindProject(context.Background(), "site")
	must(t, err)
	return p.Watch.Error
}

// poll queries once and expects a run for the commit, or a pause for the locked vault without one.
func (r *tokenRepo) poll(t *testing.T, commit string) {
	t.Helper()
	handles, err := Poll(context.Background(), r.s, "site")
	must(t, err)
	message := r.message(t)
	if commit == "" {
		if len(handles) != 0 || !strings.Contains(message, `"acme"`) || !strings.Contains(message, "qargus vault unlock") {
			t.Fatalf("%d runs, message %q", len(handles), message)
		}
		return
	}
	if len(handles) != 1 || message != "" {
		t.Fatalf("%d runs, message %q", len(handles), message)
	}
	run, err := handles[0].Wait()
	must(t, err)
	log, _ := os.ReadFile(run.Log)
	if run.State != Passed || run.Commit != commit || !strings.Contains(string(log), "done") || strings.Contains(string(log), r.secret) {
		t.Fatalf("run %s, want %s: %.200s", show(run), commit, log)
	}
}

// While the vault is locked, the queries of the project pause and a run started by hand fails; once it is open, the
// commit pushed meanwhile gets its run.
func TestFetchesWaitForTheVault(t *testing.T) {
	ctx, r := context.Background(), tokenSetup(t)
	if started, err := Poll(ctx, r.s, "site"); err != nil || len(started) != 0 || r.message(t) != "" {
		t.Fatalf("the first query: %d runs, %v, %s", len(started), err, r.message(t))
	}
	must(t, r.v.Lock(ctx))
	two := r.push(t, "two")
	r.poll(t, "")
	if _, err := Start(ctx, r.s, Request{Project: "site", Recipe: "show", Commit: two}); !errors.Is(err, vault.ErrLocked) {
		t.Fatalf("a run by hand: %v", err)
	}
	must(t, r.v.Unlock(ctx, vaultPass()))
	r.poll(t, two)

	// Locked between the query and the fetch into the mirror.
	three := r.push(t, "three")
	r.v.lock.Store(true)
	r.poll(t, "")
	must(t, r.v.Unlock(ctx, vaultPass()))
	r.poll(t, three)
	wantNowhere(t, r.s, r.secret)
}

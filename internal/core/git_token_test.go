package core

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/castrowithcee/qatlas-kit/sqlite"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// recordEnv names the file the hidden command writes its arguments and its environment to.
const recordEnv = "QARGUS_TEST_CREDENTIAL_RECORD"

func credentialChild(action string) int {
	if path := os.Getenv(recordEnv); path != "" {
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = fmt.Fprintln(f, os.Args[1:], os.Environ())
			_ = f.Close()
		}
	}
	if err := AnswerGitCredential(context.Background(), action, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// fakeTokens are tokens as the vault keeps them: by the ID of the access, each for one server.
type fakeTokens struct {
	tokens, servers map[string]string
	err             error
}

func (f *fakeTokens) GitToken(_ context.Context, access, server string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.servers[access] != server {
		return nil, errors.New("no token for " + server)
	}
	return []byte(f.tokens[access]), nil
}

func (f *fakeTokens) GitTokenServer(access string) (string, error) { return f.servers[access], nil }

func newToken() string { return "invented-token-" + rand.Text() }

// useTokens gives the store fake tokens and a runtime directory with a path short enough for a socket.
func useTokens(t *testing.T, s *Store) *fakeTokens {
	t.Helper()
	if runtime.GOOS != "windows" {
		dir, err := os.MkdirTemp("/tmp", "qc")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		t.Setenv("XDG_RUNTIME_DIR", dir)
	}
	f := &fakeTokens{tokens: map[string]string{}, servers: map[string]string{}}
	s.UseGitTokens(f)
	return f
}

func addTokenAccess(t *testing.T, s *Store, f *fakeTokens, a GitAccess, token string) GitAccess {
	t.Helper()
	a.Server, a.Source = accessHost, GitSourceVault
	a, err := s.AddGitAccess(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	f.tokens[a.ID], f.servers[a.ID] = token, a.Origin()
	return a
}

func TestAccessesOfOneServerUseTheirOwnTokens(t *testing.T) {
	s, g, _ := accessSetup(t, "[credential \"SERVER\"]\n\tusername = stray\n")
	neverSSH(t)
	f := useTokens(t, s)
	acme, customer := newToken(), newToken()
	g.Passwords["acme"], g.Passwords["customer"] = []string{acme}, []string{customer}
	addTokenAccess(t, s, f, GitAccess{Name: "acme", Address: g.URL, Paths: []string{"acme"}}, acme)
	addTokenAccess(t, s, f, GitAccess{Name: "customer", Address: g.URL, Paths: []string{"customer"}, User: "robot"}, customer)
	for _, path := range []string{"acme/shop.git", "customer/site.git"} {
		commit := g.AddRepo(t, path)
		if err := reach(t, s, addRemoteProject(t, s, filepath.Base(path), gitAt+accessHost+":"+path), commit); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	for _, line := range strings.Split(g.Requests(), "\n") {
		if strings.HasPrefix(line, "/acme/") != strings.HasSuffix(line, acme) && !strings.HasSuffix(line, " -") {
			t.Errorf("the token of another access: %s", line)
		}
	}
	if g.Users() != GitTokenUser+" robot" {
		t.Errorf("user names %q", g.Users())
	}
	all, err := s.CheckGitAccess(context.Background(), "acme")
	if err != nil || len(all) != 2 || !all[0].Reached || all[1].Reached {
		t.Errorf("the check: %+v, %v", all, err)
	}
}

func TestNoOtherServerGetsTheToken(t *testing.T) {
	s, g, _ := accessSetup(t, "\tfollowRedirects = true\n[http \"SERVER/acme/shop.git/\"]\n\tfollowRedirects = true\n")
	neverSSH(t)
	f := useTokens(t, s)
	token, other := newToken(), testgit.NewServer(t)
	a := addTokenAccess(t, s, f, GitAccess{Name: "acme", Address: g.URL}, token)
	if _, err := s.accessRefs(context.Background(), a, other.URL+"/acme/shop.git"); err == nil {
		t.Error("another server was asked without an error")
	}
	if strings.Contains(other.Requests(), token) {
		t.Fatalf("the token went to another server:\n%s", other.Requests())
	}
	before := other.Requests()
	g.Answer = func(w http.ResponseWriter, r *http.Request) bool {
		if _, _, ok := r.BasicAuth(); !ok {
			return false
		}
		http.Redirect(w, r, other.URL+r.URL.String(), http.StatusFound)
		return true
	}
	err := reach(t, s, addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git"), strings.Repeat("a", 40))
	if err == nil || !strings.Contains(err.Error(), "redirects this address") {
		t.Errorf("message: %v", err)
	}
	if other.Requests() != before || !strings.Contains(g.Requests(), token) {
		t.Errorf("requests:\n%s\nof the other server:\n%s", g.Requests(), other.Requests())
	}
}

// ask runs the hidden command as Git does and returns what it writes for Git.
func ask(t *testing.T, address, action, question string) string {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, GitCredentialCommand, action)
	cmd.Env = append(os.Environ(), handoverEnv+"="+address)
	cmd.Stdin = strings.NewReader(question)
	out, _ := cmd.Output() // it fails where no fetch answers
	return string(out)
}

func TestTheHiddenCommandAnswersOnlyTheRunningFetchOnce(t *testing.T) {
	s := openTemp(t)
	f, token := useTokens(t, s), newToken()
	a := addTokenAccess(t, s, f, GitAccess{Name: "acme", User: "robot"}, token)
	h, err := s.offerToken(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	question := func(protocol, host, user string) string {
		return "capability[]=authtype\nprotocol=" + protocol + "\nhost=" + host + "\nusername=" + user + "\n"
	}
	right, address := question("https", accessHost, "robot"), h.address.encode()
	stale := h.address
	stale.Proof = rand.Text()
	for name, c := range map[string][3]string{
		"another host":     {address, "get", question("https", "other.example.com", "robot")},
		"another port":     {address, "get", question("https", accessHost+":8443", "robot")},
		"without TLS":      {address, "get", question("http", accessHost, "robot")},
		"another user":     {address, "get", question("https", accessHost, "stray")},
		"nothing asked":    {address, "get", ""},
		"another fetch":    {stale.encode(), "get", right},
		"no fetch":         {"", "get", right},
		"store":            {address, "store", right},
		"an old address":   {handoverAddress{Channel: "git-none", Dir: s.dir, Proof: h.address.Proof}.encode(), "get", right},
		"a broken address": {"%", "get", right},
	} {
		if got := ask(t, c[0], c[1], c[2]); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
	if got := ask(t, address, "get", right); got != "username=robot\npassword="+token+"\n" {
		t.Errorf("the running fetch got %q", got)
	}
	if got := ask(t, address, "get", right); got != "" {
		t.Errorf("a second answer: %q", got)
	}
	h.close()
	if got := ask(t, address, "get", right); got != "" {
		t.Errorf("an answer after the fetch: %q", got)
	}

	// The next fetch may have the same channel, but not the same proof.
	if h, err = s.offerToken(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	defer h.close()
	if got := ask(t, address, "get", right); got != "" {
		t.Errorf("an answer of the next fetch: %q", got)
	}
}

func TestAProgramWithASpaceAndAQuoteInItsPathIsStarted(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "it's a place")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s, g, _ := accessSetup(t, "")
	useTokens(t, s)
	token := newToken()
	// The copy is another program than this one, so the whole fetch runs in it.
	copied := filepath.Join(dir, filepath.Base(os.Args[0]))
	data, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(copied, data, 0o755); err != nil {
		t.Fatal(err)
	}
	g.Passwords["acme"] = []string{token}
	g.AddRepo(t, "acme/shop.git")
	cmd := exec.Command(copied, "-test.run=^TestFetchChild$")
	cmd.Env = append(os.Environ(), fetchChildEnv+"="+g.URL+" "+token)
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "refs/heads/main") {
		t.Fatalf("%v\n%s", err, out)
	}
}

const fetchChildEnv = "QARGUS_TEST_FETCH_CHILD"

// TestFetchChild is the copied program of the test above.
func TestFetchChild(t *testing.T) {
	url, token, ok := strings.Cut(os.Getenv(fetchChildEnv), " ")
	if !ok {
		t.Skip("only a child")
	}
	s := openTemp(t)
	f := &fakeTokens{tokens: map[string]string{}, servers: map[string]string{}}
	s.UseGitTokens(f)
	a := addTokenAccess(t, s, f, GitAccess{Name: "acme", Address: url}, token)
	refs, err := s.accessRefs(context.Background(), a, url+"/acme/shop.git")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(refs)
}

// processesWith are the processes of this user whose arguments or environment hold the text, on Linux.
func processesWith(text string) []string {
	var out []string
	for _, kind := range []string{"cmdline", "environ"} {
		files, _ := filepath.Glob("/proc/[0-9]*/" + kind)
		for _, file := range files {
			if b, err := os.ReadFile(file); err == nil && bytes.Contains(b, []byte(text)) {
				out = append(out, file)
			}
		}
	}
	return out
}

func wantInNoFile(t *testing.T, dir, text string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || strings.HasSuffix(path, "-shm") || strings.HasSuffix(path, ".lock") {
			return err
		}
		b, err := os.ReadFile(path)
		if bytes.Contains(b, []byte(text)) {
			t.Errorf("the token is in %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheTokenIsNowhereToBeSeen(t *testing.T) {
	record, trace := filepath.Join(t.TempDir(), "record"), filepath.Join(t.TempDir(), "trace")
	t.Setenv(recordEnv, record)
	t.Setenv("GIT_TRACE", trace)
	t.Setenv("GIT_TRACE_CURL", trace)
	t.Setenv("GIT_TRACE_REDACT", "0")
	t.Setenv("GIT_CURL_VERBOSE", "1")
	s, g, _ := accessSetup(t, "[trace2]\n\tnormalTarget = "+filepath.ToSlash(trace)+"\n\tenvVars = "+handoverEnv+"\n")
	f, token := useTokens(t, s), newToken()
	addTokenAccess(t, s, f, GitAccess{Name: "acme", Address: g.URL}, token)
	commit := g.AddRepo(t, "acme/shop.git")
	p := addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git")
	var seen []string
	look := func(_ http.ResponseWriter, r *http.Request) bool {
		if _, _, ok := r.BasicAuth(); ok {
			seen = append(seen, processesWith(token)...)
		}
		return false
	}
	g.Answer = look
	err := reach(t, s, p, commit)
	if err == nil || strings.Contains(err.Error(), token) || !strings.Contains(err.Error(), "Replace its token in the vault") {
		t.Fatalf("a refused token: %v", err)
	}
	g.Passwords["acme"] = []string{token}
	if err := reach(t, s, p, commit); err != nil {
		t.Fatal(err)
	}
	if len(seen) > 0 {
		t.Errorf("the token is in %v", seen)
	}
	asked, err := os.ReadFile(record)
	if err != nil || !bytes.Contains(asked, []byte("[git-credential get]")) || bytes.Contains(asked, []byte(token)) {
		t.Errorf("the hidden command was not started or sees the token before it asks: %v", err)
	}
	if b, _ := os.ReadFile(trace); bytes.Contains(b, []byte(token)) {
		t.Error("the token is in the trace of Git")
	}
	wantInNoFile(t, s.dir, token)
}

func TestAStoreWithoutTheVaultSaysSo(t *testing.T) {
	s, ctx := openTemp(t), context.Background()
	f := useTokens(t, s)
	a := addTokenAccess(t, s, f, GitAccess{Name: "acme"}, newToken())
	addRemoteProject(t, s, "shop", sshURL("acme/shop.git"))
	s.UseGitTokens(nil)
	name := "other"
	_, change := s.ChangeGitAccess(ctx, a.ID, GitAccessChange{Name: &name})
	_, _, remove := s.RemoveGitAccess(ctx, a.ID)
	_, add := s.AddGitAccess(ctx, GitAccess{Name: name, Server: accessHost, Source: GitSourceVault})
	p, err := s.FindProject(ctx, "shop")
	if err != nil {
		t.Fatal(err)
	}
	for what, err := range map[string]error{"change": change, "remove": remove, "add": add, "fetch": s.CheckRemote(ctx, p)} {
		if !errors.Is(err, errNoGitTokens) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func TestAChangeNeverLeavesATokenBehind(t *testing.T) {
	s, ctx := openTemp(t), context.Background()
	f := useTokens(t, s)
	a := addTokenAccess(t, s, f, GitAccess{Name: "acme"}, newToken())
	helper, address, comment := "store", "https://other.example.com", "for the shop"
	for setting, c := range map[string]GitAccessChange{GitAccessSource: {Helper: &helper}, GitAccessAddress: {Address: &address}} {
		_, err := s.ChangeGitAccess(ctx, a.ID, c)
		var refused *SettingError
		if !errors.As(err, &refused) || refused.Setting != setting || !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", setting, err)
		}
	}
	if _, _, err := s.RemoveGitAccess(ctx, a.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("removal: %v", err)
	}
	if b, err := s.ChangeGitAccess(ctx, a.ID, GitAccessChange{Comment: &comment}); err != nil || b.Source != GitSourceVault || b.Comment != comment {
		t.Errorf("another setting: %+v, %v", b, err)
	}
}

func TestAnAccessWithoutItsTokenChangesTheSource(t *testing.T) {
	s, ctx := openTemp(t), context.Background()
	f, helper := useTokens(t, s), "store"
	a := addTokenAccess(t, s, f, GitAccess{Name: "acme"}, newToken())
	delete(f.servers, a.ID)
	if b, err := s.ChangeGitAccess(ctx, a.ID, GitAccessChange{Helper: &helper}); err != nil || b.Source != GitSourceHelper || b.Helper != helper {
		t.Errorf("to a helper: %+v, %v", b, err)
	}
	source := GitSourceVault
	if b, err := s.ChangeGitAccess(ctx, a.ID, GitAccessChange{Source: &source}); err != nil || b.Source != source || b.Helper != "" {
		t.Errorf("back to the vault: %+v, %v", b, err)
	}
	if _, _, err := s.RemoveGitAccess(ctx, a.ID); err != nil {
		t.Errorf("removal without a token: %v", err)
	}
}

// A handover ends with its fetch, also while a peer holds the channel.
func TestASilentPeerDoesNotHoldUpTheEnd(t *testing.T) {
	s := openTemp(t)
	f := useTokens(t, s)
	h, err := s.offerToken(context.Background(), addTokenAccess(t, s, f, GitAccess{Name: "acme"}, newToken()))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := h.address.endpoint().Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	start := time.Now()
	h.close()
	if took := time.Since(start); took >= handoverWait {
		t.Errorf("the end took %v", took)
	}
}

// TestDatabaseBeforeGitTokensIsMigrated opens a database with an access from before the vault kept tokens.
func TestDatabaseBeforeGitTokensIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, name := range names {
		if strings.HasSuffix(name, "_git_access_source.sql") {
			break
		}
		b, err := fs.ReadFile(migrationFiles, name)
		if err != nil {
			t.Fatal(err)
		}
		old[filepath.Base(name)] = &fstest.MapFile{Data: b}
	}
	if len(old) == len(names) {
		t.Fatal("no migration adds the source")
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO git_accesses (id, name, comment, server, paths, helper, address, username, expires, created_at)
		VALUES ('0123456789abcdef0123456789abcdef', 'acme', '', 'git.example.com', '["acme"]', 'store', '', '', '', '2026-01-01T00:00:00Z')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if a, err := s.FindGitAccess(context.Background(), "acme"); err != nil || a.Source != GitSourceHelper || a.Helper != "store" || len(a.Paths) != 1 {
		t.Fatalf("%+v, %v", a, err)
	}
}

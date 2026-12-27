package core

import (
	"context"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

const accessHost = "git.example.com"

// gitServer serves bare repositories over HTTPS as plain files, each owner behind a password of its own.
type gitServer struct {
	*httptest.Server
	root string
	mu   sync.Mutex
	// seen are the requests as "path password", with "-" for none.
	seen []string
	// passwords are the ones accepted for each owner.
	passwords map[string][]string
	// answer handles a request instead when it returns true.
	answer func(http.ResponseWriter, *http.Request) bool
}

func newGitServer(t *testing.T) *gitServer {
	t.Helper()
	g := &gitServer{root: t.TempDir(), passwords: map[string][]string{}}
	files := http.FileServer(http.Dir(g.root))
	g.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, password, ok := r.BasicAuth()
		if !ok {
			if password = r.Header.Get("Authorization"); password == "" {
				password = "-"
			}
		}
		owner, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		g.mu.Lock()
		g.seen = append(g.seen, r.URL.Path+" "+password)
		allowed := false
		for _, p := range g.passwords[owner] {
			allowed = allowed || p == password
		}
		answer := g.answer
		g.mu.Unlock()
		switch {
		case answer != nil && answer(w, r):
		case !allowed:
			w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
			http.Error(w, "no", http.StatusUnauthorized)
		default:
			files.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(g.Close)
	return g
}

func (g *gitServer) requests() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return strings.Join(g.seen, "\n")
}

// addRepo puts a repository with one commit on the branch main and the tag v1 on the server.
func (g *gitServer) addRepo(t *testing.T, path string) (commit string) {
	t.Helper()
	work := t.TempDir()
	testgit.Run(t, work, "init", "-q", "-b", "main")
	testgit.Commit(t, work, "one", map[string]string{"name.txt": path})
	testgit.Run(t, work, "tag", "v1")
	bare := filepath.Join(g.root, filepath.FromSlash(path))
	testgit.Run(t, work, "clone", "-q", "--bare", ".", bare)
	testgit.Run(t, bare, "update-server-info")
	return testgit.Head(t, work)
}

// accessSetup is a store and a server whose certificate Git trusts through the configuration of the user, which
// gets the extra lines too. It returns the file of that configuration.
func accessSetup(t *testing.T, extra string) (*Store, *gitServer, string) {
	t.Helper()
	testgit.Env(t)
	g := newGitServer(t)
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: g.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "gitconfig")
	extra = "[http]\n" + sslBackend() + "\tsslCAInfo = " + filepath.ToSlash(ca) + "\n" + strings.ReplaceAll(extra, "SERVER", g.URL)
	if err := os.WriteFile(config, []byte(extra), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	for _, name := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(name, dir)
	}
	return openTemp(t), g, config
}

// sslBackend makes Git for Windows read sslCAInfo, which its default ignores.
func sslBackend() string {
	if runtime.GOOS == "windows" {
		return "\tsslBackend = openssl\n"
	}
	return ""
}

// helperFor is a credential helper that gives the password to whoever asks and notes what it was asked.
func helperFor(t *testing.T, password string) (helper, asked string) {
	t.Helper()
	asked = filepath.ToSlash(filepath.Join(t.TempDir(), "asked"))
	return `!f() { echo "$1" >>'` + asked + `'; cat >>'` + asked + `'; test "$1" = get && echo username=reader && echo password=` + password + `; }; f`, asked
}

func addAccess(t *testing.T, s *Store, g *gitServer, name, password string, paths ...string) GitAccess {
	t.Helper()
	helper, _ := helperFor(t, password)
	a, err := s.AddGitAccess(context.Background(), GitAccess{Name: name, Server: accessHost, Address: g.URL, Helper: helper, Paths: paths})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func addRemoteProject(t *testing.T, s *Store, name, url string) Project {
	t.Helper()
	dir := t.TempDir()
	testgit.Run(t, dir, "init", "-q", "-b", "main")
	testgit.Run(t, dir, "remote", "add", "origin", url)
	p, err := s.AddProject(context.Background(), dir, name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// reach lists the refs of the project and fetches the commit; it fails the test when the two do not agree.
func reach(t *testing.T, s *Store, p Project, commit string) error {
	t.Helper()
	refs, listErr := s.remoteRefs(context.Background(), p)
	_, fetchErr := s.EnsureCommit(context.Background(), p, "", commit)
	if (listErr == nil) != (fetchErr == nil) {
		t.Fatalf("list: %v, fetch: %v", listErr, fetchErr)
	}
	if listErr == nil && (refs["refs/heads/main"] != commit || refs["refs/tags/v1"] != commit) {
		t.Fatalf("refs %v lack %s", refs, commit)
	}
	return errors.Join(listErr, fetchErr)
}

func neverSSH(t *testing.T) {
	t.Helper()
	args := fakeSSH(t, deniedBySSH)
	t.Cleanup(func() {
		if b, err := os.ReadFile(args); err == nil {
			t.Errorf("ssh was called: %s", b)
		}
	})
}

func TestOneAccessReachesTwoProjectsWithSSHAddresses(t *testing.T) {
	s, g, _ := accessSetup(t, "")
	neverSSH(t)
	g.passwords["acme"] = []string{"pw-acme"}
	addAccess(t, s, g, "acme", "pw-acme")
	for name, url := range map[string]string{"shop": gitAt + accessHost + ":acme/shop.git", "api": "ssh://" + gitAt + accessHost + ":2222/acme/api.git",
		"web": g.URL + "/acme/web.git"} {
		commit := g.addRepo(t, "acme/"+name+".git")
		p := addRemoteProject(t, s, name, url)
		before := snapshot(t, p.Path)
		if err := reach(t, s, p, commit); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if snapshot(t, p.Path) != before {
			t.Errorf("%s: the project changed", name)
		}
	}
	if strings.Contains(g.requests(), " -") {
		t.Errorf("a request without the access:\n%s", g.requests())
	}
}

func TestEquallyExactAccessesReachNothing(t *testing.T) {
	s, g, _ := accessSetup(t, "")
	neverSSH(t)
	commit := g.addRepo(t, "acme/shop.git")
	one, two := addAccess(t, s, g, "one", "pw-1", "acme"), addAccess(t, s, g, "two", "pw-2", "Acme")
	comment := "for the shop"
	if _, err := s.ChangeGitAccess(context.Background(), two.ID, GitAccessChange{Comment: &comment}); err != nil {
		t.Fatal(err)
	}
	p := addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git")
	err := reach(t, s, p, commit)
	for _, want := range []string{one.ID, two.ID, `"one"`, `"two"`, comment} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q is missing: %v", want, err)
		}
	}
	if g.requests() != "" {
		t.Errorf("the server was asked:\n%s", g.requests())
	}
	if p, err = s.SetGitAccess(context.Background(), "shop", "two"); err != nil {
		t.Fatal(err)
	}
	g.passwords["acme"] = []string{"pw-2"}
	if err := reach(t, s, p, commit); err != nil {
		t.Fatal(err)
	}
}

// The configuration of the user asks Git to follow every redirect and names the address in all the ways that
// could beat the setting of the access.
func TestARedirectNeverGetsTheAccess(t *testing.T) {
	s, g, _ := accessSetup(t, "\tfollowRedirects = true\n[http \"SERVER/acme/shop.git/\"]\n\tfollowRedirects = true\n")
	neverSSH(t)
	other := newGitServer(t)
	commit := g.addRepo(t, "acme/shop.git")
	g.answer = func(w http.ResponseWriter, r *http.Request) bool {
		http.Redirect(w, r, other.URL+r.URL.String(), http.StatusFound)
		return true
	}
	addAccess(t, s, g, "acme", "pw-acme")
	err := reach(t, s, addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git"), commit)
	if err == nil || !strings.Contains(err.Error(), "redirects this address") {
		t.Errorf("message: %v", err)
	}
	if other.requests() != "" {
		t.Errorf("the other server was asked:\n%s", other.requests())
	}
}

// A repository can name others that hold its objects, on any server.
func TestObjectsOfAnotherServerAreNotFetched(t *testing.T) {
	s, g, _ := accessSetup(t, "\tfollowRedirects = true\n")
	other := newGitServer(t)
	commit := g.addRepo(t, "acme/shop.git")
	g.passwords["acme"] = []string{"pw-acme"}
	objects := filepath.Join(g.root, "acme", "shop.git", "objects")
	if err := os.Rename(objects, filepath.Join(other.root, "objects")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(objects, "info"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(objects, "info", "http-alternates"), []byte(other.URL+"/objects\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	addAccess(t, s, g, "acme", "pw-acme")
	p := addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git")
	if _, err := s.EnsureCommit(context.Background(), p, "", commit); err == nil || !strings.Contains(g.requests(), "http-alternates") {
		t.Errorf("%v\n%s", err, g.requests())
	}
	if other.requests() != "" {
		t.Errorf("the other server was asked:\n%s", other.requests())
	}
}

// Even an address of another server, which no choice gives, gets nothing: the helper exists for its server only.
func TestTheHelperIsBoundToItsServer(t *testing.T) {
	s, g, _ := accessSetup(t, "")
	other := newGitServer(t)
	helper, asked := helperFor(t, "pw-acme")
	a, err := s.AddGitAccess(context.Background(), GitAccess{Name: "acme", Server: accessHost, Address: g.URL, Helper: helper})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.accessRefs(context.Background(), a, other.URL+"/acme/shop.git"); err == nil {
		t.Fatal("no error")
	}
	if b, err := os.ReadFile(asked); err == nil {
		t.Errorf("the helper was asked: %s", b)
	}
	if r := other.requests(); strings.Contains(r, "pw-acme") {
		t.Errorf("the password went to another server:\n%s", r)
	}
}

func TestARemoteOfAnotherServerNeverGetsTheAssignedAccess(t *testing.T) {
	s, g, _ := accessSetup(t, "")
	neverSSH(t)
	other := newGitServer(t)
	a := addAccess(t, s, g, "acme", "pw-acme")
	for name, url := range map[string]string{"port": other.URL + "/acme/shop.git", "ssh": gitAt + "other.example.com:acme/shop.git", "plain": "http://" + accessHost + "/acme/shop.git"} {
		addRemoteProject(t, s, name, url)
		p, err := s.SetGitAccess(context.Background(), name, a.ID)
		if err != nil {
			t.Fatal(err)
		}
		if err := reach(t, s, p, strings.Repeat("a", 40)); err == nil || !strings.Contains(err.Error(), "take the assignment off") && !strings.Contains(err.Error(), "Take the assignment off") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if g.requests()+other.requests() != "" {
		t.Errorf("a server was asked:\n%s\n%s", g.requests(), other.requests())
	}
}

func TestTheGitConfigurationOfTheUserDoesNotChangeTheAccess(t *testing.T) {
	stray, askedStray := helperFor(t, "pw-stray")
	quoted := `"` + strings.ReplaceAll(stray, `"`, `\"`) + `"`
	config := "\textraHeader = Authorization: Bearer stray\n" +
		"[http \"SERVER/acme/shop.git\"]\n\textraHeader = Authorization: Bearer stray\n" +
		"[core]\n\taskPass = " + quoted + "\n" +
		"[credential]\n\thelper = " + quoted + "\n\tusername = stray\n" +
		"[credential \"SERVER\"]\n\thelper = " + quoted + "\n\tusername = stray\n" +
		"[credential \"SERVER/acme/shop.git\"]\n\thelper = " + quoted + "\n\tusername = stray\n" +
		"[url \"ssh://" + gitAt + "other.example.com/\"]\n\tinsteadOf = https://\n\tpushInsteadOf = https://\n" +
		"[url \"ssh://" + gitAt + "other.example.com/shop.git\"]\n\tinsteadOf = SERVER/acme/shop.git\n" +
		"[fetch]\n\tbundleURI = SERVER/stray\n"
	s, g, file := accessSetup(t, config)
	neverSSH(t)
	t.Setenv("GIT_ASKPASS", "stray-askpass")
	t.Setenv("SSH_ASKPASS", "stray-askpass")
	if err := os.WriteFile(filepath.Join(filepath.Dir(file), ".netrc"), []byte("machine 127.0.0.1 login stray password pw-netrc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(file)
	g.passwords["acme"] = []string{"pw-acme", "pw-stray", "pw-netrc", "Bearer stray"}
	commit := g.addRepo(t, "acme/shop.git")
	helper, asked := helperFor(t, "pw-acme")
	if _, err := s.AddGitAccess(context.Background(), GitAccess{Name: "acme", Server: accessHost, Address: g.URL, Helper: helper}); err != nil {
		t.Fatal(err)
	}
	for name, url := range map[string]string{"ssh": gitAt + accessHost + ":acme/shop.git", "https": g.URL + "/acme/shop.git"} {
		p := addRemoteProject(t, s, name, url)
		testgit.Run(t, p.Path, "config", "credential.helper", stray)
		testgit.Run(t, p.Path, "config", "http.extraHeader", "Authorization: Bearer stray")
		if err := reach(t, s, p, commit); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for _, line := range strings.Split(g.requests(), "\n") {
		if !strings.HasSuffix(line, " pw-acme") {
			t.Errorf("another access was used: %s", line)
		}
	}
	if b, err := os.ReadFile(askedStray); err == nil {
		t.Errorf("a helper of the user was asked: %s", b)
	}
	if b, _ := os.ReadFile(asked); strings.Contains(string(b), "username=stray") {
		t.Errorf("the helper was asked for the user name of the user's configuration: %s", b)
	}
	if after, _ := os.ReadFile(file); string(after) != string(before) {
		t.Error("the Git configuration of the user changed")
	}
}

// Git before 2.46 needs another setting against ~/.netrc. On Windows none works, so the access is not used there.
func TestOlderGitKeepsTheNetrcOut(t *testing.T) {
	old := gitHasProactiveAuth
	gitHasProactiveAuth = func() bool { return false }
	t.Cleanup(func() { gitHasProactiveAuth = old })
	s, g, file := accessSetup(t, "")
	for _, name := range []string{".netrc", "_netrc"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(file), name), []byte("machine 127.0.0.1 login stray password pw-netrc\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g.passwords["acme"] = []string{"pw-acme"}
	commit := g.addRepo(t, "acme/shop.git")
	addAccess(t, s, g, "acme", "pw-acme")
	err := reach(t, s, addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git"), commit)
	if runtime.GOOS == "windows" {
		if err == nil || !strings.Contains(err.Error(), "Install Git 2.46") || g.requests() != "" {
			t.Fatalf("%v\n%s", err, g.requests())
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(g.requests(), "pw-netrc") {
		t.Errorf("the netrc was used:\n%s", g.requests())
	}
}

func TestTheUserOfTheAccessReachesTheHelper(t *testing.T) {
	s, g, _ := accessSetup(t, "[credential \"SERVER\"]\n\tusername = stray\n")
	g.passwords["acme"] = []string{"pw-acme"}
	commit := g.addRepo(t, "acme/shop.git")
	helper, asked := helperFor(t, "pw-acme")
	if _, err := s.AddGitAccess(context.Background(), GitAccess{Name: "acme", Server: accessHost, Address: g.URL, Helper: helper, User: "robot"}); err != nil {
		t.Fatal(err)
	}
	if err := reach(t, s, addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git"), commit); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(asked); !strings.Contains(string(b), "username=robot") || strings.Contains(string(b), "stray") {
		t.Errorf("the helper was asked: %s", b)
	}
}

func TestARefusedAccessNamesTheCauseAndTriesNothingElse(t *testing.T) {
	s, g, _ := accessSetup(t, "[credential]\n\tusername = stray\n")
	neverSSH(t)
	commit := g.addRepo(t, "acme/shop.git")
	g.passwords["acme"] = []string{"pw-server"}
	addAccess(t, s, g, "server", "pw-server")
	a := addAccess(t, s, g, "acme", "pw-old", "acme")
	gone := "2026-01-31"
	if _, err := s.ChangeGitAccess(context.Background(), a.ID, GitAccessChange{Expires: &gone}); err != nil {
		t.Fatal(err)
	}
	err := reach(t, s, addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git"), commit)
	for _, want := range []string{`Git access "acme"`, "refuses its credentials", "Renew the token", "It expired on 2026-01-31", "set the user name of the access"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q is missing: %v", want, err)
		}
	}
	if r := g.requests(); strings.Contains(r, "pw-server") || !strings.Contains(r, "pw-old") {
		t.Errorf("requests:\n%s", r)
	}
}

// The helper writes the password to its error output, and the environment asks Git to trace every command.
func TestNoMessageHasThePasswordOrTheHelper(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "trace")
	t.Setenv("GIT_TRACE", trace)
	t.Setenv("GIT_CURL_VERBOSE", "1")
	s, g, _ := accessSetup(t, "[trace2]\n\tnormalTarget = "+filepath.ToSlash(trace)+"\n")
	neverSSH(t)
	helper := `!f() { echo "fatal: password=pw-secret" >&2; echo username=reader; echo password=pw-secret; }; f`
	if _, err := s.AddGitAccess(context.Background(), GitAccess{Name: "acme", Server: accessHost, Address: g.URL, Helper: helper}); err != nil {
		t.Fatal(err)
	}
	p := addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git")
	for status, want := range map[int]string{0: "", http.StatusForbidden: "denies", http.StatusNotFound: "no such repository", http.StatusBadGateway: "status 502"} {
		g.answer = nil
		if status != 0 {
			g.answer = func(w http.ResponseWriter, _ *http.Request) bool {
				http.Error(w, "no", status)
				return true
			}
		}
		err := reach(t, s, p, strings.Repeat("a", 40))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("status %d: %v", status, err)
		}
		if strings.Contains(err.Error(), "pw-secret") || strings.Contains(err.Error(), "f()") {
			t.Errorf("status %d: the message holds a secret: %v", status, err)
		}
	}
	if b, err := os.ReadFile(trace); err != nil || strings.Contains(string(b), "pw-secret") {
		t.Errorf("no trace at all, or one with the helper: %v\n%s", err, b)
	}
}

// A person who could answer is not there, and what asks in its place has another password.
func TestNothingAsksWhenTheHelperIsSilent(t *testing.T) {
	asked := filepath.ToSlash(filepath.Join(t.TempDir(), "asked"))
	program := filepath.ToSlash(filepath.Join(t.TempDir(), "askpass"))
	if err := os.WriteFile(program, []byte("#!/bin/sh\necho asked >>'"+asked+"'\necho pw-stray\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_ASKPASS", program)
	t.Setenv("SSH_ASKPASS", program)
	s, g, _ := accessSetup(t, "[core]\n\taskPass = "+program+"\n")
	neverSSH(t)
	if _, err := s.AddGitAccess(context.Background(), GitAccess{Name: "acme", Server: accessHost, Address: g.URL, Helper: "!true"}); err != nil {
		t.Fatal(err)
	}
	p := addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git")
	if err := reach(t, s, p, strings.Repeat("a", 40)); err == nil || !strings.Contains(err.Error(), "gives no credentials") {
		t.Errorf("a silent helper: %v", err)
	}
	if b, err := os.ReadFile(asked); err == nil {
		t.Errorf("another program was asked: %s", b)
	}
}

func TestAnUntrustedCertificateGetsNothing(t *testing.T) {
	s, g, file := accessSetup(t, "")
	t.Setenv("GIT_SSL_NO_VERIFY", "1")
	if err := os.WriteFile(file, []byte("[http]\n"+sslBackend()+"\tsslVerify = false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	addAccess(t, s, g, "acme", "pw-acme")
	err := reach(t, s, addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git"), strings.Repeat("a", 40))
	if err == nil || !strings.Contains(err.Error(), "no secure connection") || g.requests() != "" {
		t.Errorf("%v\n%s", err, g.requests())
	}
}

func TestASilentServerEndsTheQuestion(t *testing.T) {
	old := gitAccessWait
	gitAccessWait = time.Second
	t.Cleanup(func() { gitAccessWait = old })
	s, g, _ := accessSetup(t, "")
	end := make(chan struct{})
	t.Cleanup(func() { close(end) })
	g.answer = func(http.ResponseWriter, *http.Request) bool { <-end; return true }
	a := addAccess(t, s, g, "acme", "pw-acme")
	start := time.Now()
	_, err := s.accessRefs(context.Background(), a, g.URL+"/acme/shop.git")
	if err == nil || !strings.Contains(err.Error(), "no answer in time") || time.Since(start) > testwait.Scaled(20*time.Second) {
		t.Errorf("after %v: %v", time.Since(start), err)
	}
}

func TestChecksTellWhoReachesWhat(t *testing.T) {
	ctx := context.Background()
	s, g, _ := accessSetup(t, "")
	neverSSH(t)
	g.addRepo(t, "acme/shop.git")
	g.addRepo(t, "customer/site.git")
	g.passwords["acme"], g.passwords["customer"] = []string{"pw-acme"}, []string{"pw-customer"}
	addAccess(t, s, g, "acme", "pw-acme", "acme")
	addAccess(t, s, g, "customer", "pw-customer", "acme/shop")
	if _, err := s.AddGitAccess(ctx, GitAccess{Name: "elsewhere", Server: "other.example.com", Helper: "!false"}); err != nil {
		t.Fatal(err)
	}
	addRemoteProject(t, s, "shop", gitAt+accessHost+":acme/shop.git")
	addRemoteProject(t, s, "site", gitAt+accessHost+":customer/site.git")
	addRemoteProject(t, s, "tool", gitAt+"other.example.com:acme/tool.git")
	show := func(list []GitAccessReach, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range list {
			line := r.Project.Name + " " + r.Access.Name
			if r.Reached {
				line += " reached"
			} else if r.Problem == "" {
				t.Errorf("no reason: %+v", r)
			}
			if r.Used {
				line += " used"
			}
			out = append(out, line)
		}
		return strings.Join(out, ", ")
	}
	if got := show(s.CheckGitAccess(ctx, "acme")); got != "shop acme reached, site acme" {
		t.Errorf("access: %s", got)
	}
	if got := show(s.CheckProjectGitAccess(ctx, "shop")); got != "shop acme reached, shop customer used" {
		t.Errorf("project: %s", got)
	}
}

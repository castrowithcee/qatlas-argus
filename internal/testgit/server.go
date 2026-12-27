package testgit

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Server serves bare repositories over HTTPS as plain files, each owner behind a password of its own.
type Server struct {
	*httptest.Server
	// Root holds the repositories.
	Root string
	// Passwords are the ones accepted for each owner.
	Passwords map[string][]string
	// Answer handles a request instead when it returns true.
	Answer func(http.ResponseWriter, *http.Request) bool

	mu    sync.Mutex
	seen  []string
	users []string
}

// NewServer starts a server without a repository.
func NewServer(t *testing.T) *Server {
	t.Helper()
	g := &Server{Root: t.TempDir(), Passwords: map[string][]string{}}
	files := http.FileServer(http.Dir(g.Root))
	g.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if !ok {
			if password = r.Header.Get("Authorization"); password == "" {
				password = "-"
			}
		}
		owner, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		g.mu.Lock()
		g.seen = append(g.seen, r.URL.Path+" "+password)
		if ok && !slices.Contains(g.users, user) {
			g.users = append(g.users, user)
		}
		allowed := slices.Contains(g.Passwords[owner], password)
		answer := g.Answer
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

// Requests are the requests so far, one a line as "path password", with "-" for no password.
func (g *Server) Requests() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return strings.Join(g.seen, "\n")
}

// Users are the user names that came with a password.
func (g *Server) Users() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return strings.Join(g.users, " ")
}

// AddRepo puts a repository with one commit on the branch main and the tag v1 on the server.
func (g *Server) AddRepo(t *testing.T, path string) (commit string) {
	t.Helper()
	work := t.TempDir()
	Run(t, work, "init", "-q", "-b", "main")
	Commit(t, work, "one", map[string]string{"name.txt": path})
	Run(t, work, "tag", "v1")
	g.Push(t, work, path)
	return Head(t, work)
}

// Push brings the branches and tags of the repository work to the one at path, which it creates if needed.
func (g *Server) Push(t *testing.T, work, path string) {
	t.Helper()
	bare := filepath.Join(g.Root, filepath.FromSlash(path))
	if _, err := os.Stat(bare); err != nil {
		Run(t, work, "init", "-q", "--bare", "-b", "main", bare)
	}
	Run(t, work, "push", "-q", "--mirror", bare)
	Run(t, bare, "update-server-info")
}

// Trust makes Git trust the certificate of the server through a configuration of the user with the extra lines, which
// follow in the section http; SERVER stands for the address. It also moves the home directory there and returns the file.
func (g *Server) Trust(t *testing.T, extra string) string {
	t.Helper()
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: g.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "gitconfig")
	extra = "[http]\n" + SSLBackend() + "\tsslCAInfo = " + filepath.ToSlash(ca) + "\n" + strings.ReplaceAll(extra, "SERVER", g.URL)
	if err := os.WriteFile(config, []byte(extra), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	for _, name := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(name, dir)
	}
	return config
}

// SSLBackend makes Git for Windows read sslCAInfo, which its default ignores.
func SSLBackend() string {
	if runtime.GOOS == "windows" {
		return "\tsslBackend = openssl\n"
	}
	return ""
}

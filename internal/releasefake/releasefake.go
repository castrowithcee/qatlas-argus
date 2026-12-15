// Package releasefake serves the subset of the GitHub release API that the self-update reads, with releases signed
// by a test key. It is for tests and the scenario only and needs no network.
package releasefake

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"

	"github.com/castrowithcee/qatlas-argus/internal/release"
)

// repoPath is the path of the repository below the server URL.
const repoPath = "/repos/castrowithcee/qatlas-argus"

type asset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type rel struct {
	TagName    string  `json:"tag_name"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

// Server is a running fake release server.
type Server struct {
	srv      *httptest.Server
	releases []rel
	blobs    map[string][]byte
	requests atomic.Int64
}

// fatal adapts the log to the testing.TB that the kit's test helpers take, for use outside a test.
type fatal struct{ testing.TB }

func (fatal) Cleanup(func())            {}
func (fatal) Helper()                   {}
func (fatal) Fatal(a ...any)            { log.Fatal(a...) }
func (fatal) Fatalf(f string, a ...any) { log.Fatalf(f, a...) }

// Outside returns a testing.TB that ends the process on a failure, for the scenario helper.
func Outside() testing.TB { return fatal{} }

// NewSigner returns a fresh test signer.
func NewSigner(t testing.TB) ssh.Signer { return releasetest.NewSigner(t) }

// New starts a server with one release per tag, newest listed first as GitHub does. Each archive holds program as
// the program of this platform and a manpage. Close stops it; with t it stops when the test ends.
func New(t testing.TB, signer ssh.Signer, program []byte, tags ...string) *Server {
	t.Helper()
	s := &Server{blobs: map[string][]byte{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	sum := sha256.Sum256(program)
	id := 0
	for _, tag := range tags {
		name := release.ArchiveName(tag)
		assets := releasetest.Release(t, signer, release.Namespace, release.SignatureAsset,
			map[string][]byte{name: archive(t, name, tag, program, sum)})
		r := rel{TagName: tag, Prerelease: strings.Contains(tag, "-")}
		for _, n := range []string{name, "checksums.txt", release.SignatureAsset} {
			id++
			r.Assets = append(r.Assets, asset{Name: n, URL: s.srv.URL + repoPath + "/releases/assets/" + strconv.Itoa(id)})
			s.blobs[strconv.Itoa(id)] = assets[n]
		}
		s.releases = append(s.releases, r)
	}
	return s
}

// archiveKey names the content of an archive: its tag and the checksum of its program.
type archiveKey struct {
	tag     string
	program [sha256.Size]byte
}

// archives keeps the archives already packed. Compressing a test binary takes most of a second, and the tests of a
// package serve the same few again and again.
var archives sync.Map

// archive returns the archive name of the release tag, which holds program with the checksum sum.
func archive(t testing.TB, name, tag string, program []byte, sum [sha256.Size]byte) []byte {
	t.Helper()
	key := archiveKey{tag: tag, program: sum}
	if packed, ok := archives.Load(key); ok {
		return packed.([]byte)
	}
	entry := "bin/" + release.Program
	if strings.HasSuffix(name, ".zip") {
		entry += ".exe"
	}
	files := []releasetest.File{{Name: entry, Body: program}}
	if !strings.HasSuffix(name, ".zip") {
		files = append(files, releasetest.File{Name: release.ManEntry, Body: []byte(".TH QARGUS 1 " + tag + "\n")})
	}
	packed := releasetest.Archive(t, name, files...)
	archives.Store(key, packed)
	return packed
}

// API is the repository API base to give the self-update.
func (s *Server) API() string { return s.srv.URL + repoPath }

// Requests is how many requests the server has received, so a test can prove that none was sent.
func (s *Server) Requests() int { return int(s.requests.Load()) }

// Close stops the server.
func (s *Server) Close() { s.srv.Close() }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.requests.Add(1)
	path := r.URL.Path
	switch {
	case path == repoPath+"/releases":
		if r.URL.Query().Get("page") != "1" {
			_ = json.NewEncoder(w).Encode([]rel{})
			return
		}
		_ = json.NewEncoder(w).Encode(s.releases)
	case strings.HasPrefix(path, repoPath+"/releases/tags/"):
		for _, x := range s.releases {
			if x.TagName == strings.TrimPrefix(path, repoPath+"/releases/tags/") {
				_ = json.NewEncoder(w).Encode(x)
				return
			}
		}
		http.NotFound(w, r)
	case strings.HasPrefix(path, repoPath+"/releases/assets/"):
		if blob, ok := s.blobs[strings.TrimPrefix(path, repoPath+"/releases/assets/")]; ok {
			_, _ = w.Write(blob)
			return
		}
		http.NotFound(w, r)
	default:
		http.NotFound(w, r)
	}
}

// AuthorizedKey is the public key of signer in authorized_keys format without a comment.
func AuthorizedKey(signer ssh.Signer) string {
	return strings.TrimSpace(fmt.Sprintf("%s", ssh.MarshalAuthorizedKey(signer.PublicKey())))
}

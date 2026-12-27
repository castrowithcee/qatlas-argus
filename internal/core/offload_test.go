package core

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// offloadFixture has the host CI and the project shop.
func offloadFixture(t *testing.T) *Store {
	t.Helper()
	s := openTemp(t)
	ctx := context.Background()
	if _, err := s.AddHost(ctx, "CI", "127.0.0.1:1234"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProject(ctx, t.TempDir(), "shop"); err != nil {
		t.Fatal(err)
	}
	return s
}

func str(v string) *string { return &v }

func TestOffloadSetting(t *testing.T) {
	s := offloadFixture(t)
	ctx := context.Background()
	o, err := s.SetOffload(ctx, OffloadChange{Patterns: str("test, test-*"), Order: str("ci,:LOCAL")})
	if err != nil || !slices.Equal(o.Order, []string{"CI", LocalMachine}) || !o.Matches("test-e2e") || o.Matches("tests") || o.Matches("lint") {
		t.Fatalf("%+v, %v", o, err)
	}
	for _, c := range []OffloadChange{{Patterns: str("-a")}, {Patterns: str("a b")}, {Patterns: str("a,a")}, {Order: str("other")},
		{Order: str("local")}, {Order: str("ci,CI")}, {Order: str(":local,:local")}, {InheritOrder: true}} {
		if _, err := s.SetOffload(ctx, c); !errors.Is(err, ErrInvalid) && !errors.Is(err, ErrNotFound) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func TestProjectDeviationAndRemovedHost(t *testing.T) {
	s := offloadFixture(t)
	ctx := context.Background()
	o, err := s.SetOffload(ctx, OffloadChange{Patterns: str("test"), Order: str("ci,:local")})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.SetProjectOffload(ctx, "shop", OffloadChange{Order: str("ci")})
	if err != nil || p.Offload.Patterns != nil {
		t.Fatalf("%+v, %v", p.Offload, err)
	}
	if got := p.Offload.Over(o); !slices.Equal(got.Order, []string{"CI"}) || !got.Matches("test") {
		t.Fatalf("over: %+v", got)
	}
	_, use, err := s.RemoveHost(ctx, "ci")
	if err != nil || !use.Device || !slices.Equal(use.Projects, []string{"shop"}) {
		t.Fatalf("%+v, %v", use, err)
	}
	p, err = s.FindProject(ctx, "shop")
	if o, _ = s.Offload(ctx); err != nil || !slices.Equal(o.Order, []string{LocalMachine}) || p.Offload.Order == nil || len(*p.Offload.Order) != 0 {
		t.Fatalf("%+v, %+v, %v", o, p.Offload, err)
	}
}

func TestDatabaseBeforeOffloadIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= "0026" {
			continue
		}
		b, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		old[e.Name()] = &fstest.MapFile{Data: b}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p1', 'shop', '/srv/shop', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	p, err := s.FindProject(ctx, "shop")
	o, oerr := s.Offload(ctx)
	if err != nil || oerr != nil || p.Offload != (ProjectOffload{}) || len(o.Patterns)+len(o.Order) != 0 {
		t.Fatalf("%+v, %+v, %v, %v", p.Offload, o, err, oerr)
	}
}

func TestPushedCommit(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	testgit.Init(t, repo)
	p := Project{Path: repo}
	testgit.Commit(t, repo, "one", map[string]string{"sub/a": "a", ".gitignore": "ignored\nout/\n"})
	want := func(err error) {
		t.Helper()
		commit, got := PushedCommit(ctx, p)
		if !errors.Is(got, err) || err != nil && errors.Is(got, ErrNoPushedCommit) == (err == ErrSubdirectory) || err == nil && commit != testgit.Head(t, repo) {
			t.Fatalf("%q, %v, want %v", commit, got, err)
		}
	}
	write := func(name string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), []byte(strings.Repeat("x", 3)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want(ErrNotPushed)
	remote := filepath.Join(t.TempDir(), "r.git")
	testgit.Run(t, repo, "init", "-q", "--bare", remote)
	testgit.Run(t, repo, "remote", "add", "other", remote)
	testgit.Run(t, repo, "push", "-q", "other", "main")
	want(ErrNotPushed) // another remote than the one of the project
	p.Remote = "other"
	want(nil)
	write("ignored")
	want(nil)
	testgit.Run(t, repo, "config", "status.showUntrackedFiles", "no")
	write("outside") // beside the directory of the project
	want(ErrNotCommitted)
	testgit.Commit(t, repo, "two", nil)
	want(ErrNotPushed)
	testgit.Run(t, repo, "tag", "v1")
	want(nil)
	write("out/b")
	p.Path = filepath.Join(repo, "out") // a directory the repository does not hold
	want(ErrNoGit)
	p.Path = filepath.Join(repo, "sub")
	want(ErrSubdirectory)
	p.Path = t.TempDir()
	want(ErrNoGit)
}

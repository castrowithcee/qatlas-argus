package core

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func sshURL(path string) string { return gitAt + accessHost + ":" + path }

func newAccess(t *testing.T, s *Store, name string, paths ...string) GitAccess {
	t.Helper()
	a, err := s.AddGitAccess(context.Background(), GitAccess{Name: name, Server: accessHost, Helper: "store", Paths: paths})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func selection(t *testing.T, s *Store, project string) GitSelection {
	t.Helper()
	p, err := s.FindProject(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.GitAccessFor(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGitAccessIsStoredInItsNormalForm(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	a, err := s.AddGitAccess(ctx, GitAccess{Name: " Acme ", Comment: "the shop", Server: "Git.Example.COM", Paths: []string{"/acme/", "Acme", "customer/shop.git"},
		Helper: "!gh auth git-credential", Address: "https://Web.example.com:443/", User: "robot", Expires: "2026-02-28"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.FindGitAccess(ctx, "ACME")
	if err != nil || !accessID.MatchString(got.ID) || got.ID != a.ID || got.Name != "Acme" || got.Server != accessHost ||
		!slices.Equal(got.Paths, []string{"acme", "customer/shop"}) || got.Address != "https://web.example.com" || got.User != "robot" ||
		got.Helper != "!gh auth git-credential" || got.Expires != "2026-02-28" || got.Comment != "the shop" || got.CreatedAt.IsZero() {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestGitAccessRefusesUnusableValues(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	a := newAccess(t, s, "acme")
	newAccess(t, s, "taken")
	for setting, values := range map[string][]string{
		GitAccessName:    {"", "-x", "a/b", "a\nb", strings.Repeat("a", 64), strings.Repeat("a", 32), "TAKEN"},
		GitAccessComment: {"a\nb", strings.Repeat("a", 201)},
		GitAccessServer:  {"", "https://git.example.com", gitAt + accessHost, "git.example.com:22", "git.example.com/acme", "a b", "-x", "ü.example.com"},
		GitAccessHelper:  {"", "a\nb", "a\x00b"},
		GitAccessAddress: {"http://git.example.com", "https://u:s3cret" + "@" + accessHost, "https://git.example.com/acme", "https://git.example.com:0",
			"https://git.example.com:", "https://git.example.com?x", "git.example.com", "https://"},
		GitAccessUser:    {"a:b", "a\nb"},
		GitAccessExpires: {"2026-02-30", "soon", "28.02.2026"},
		GitAccessPaths:   {"", "/", "acme/*", "a,b", "acme/../other", "https://git.example.com/acme"},
	} {
		for _, v := range values {
			c := map[string]GitAccessChange{GitAccessName: {Name: &v}, GitAccessComment: {Comment: &v}, GitAccessServer: {Server: &v}, GitAccessHelper: {Helper: &v},
				GitAccessAddress: {Address: &v}, GitAccessUser: {User: &v}, GitAccessExpires: {Expires: &v}, GitAccessPaths: {Paths: &[]string{v}}}[setting]
			_, err := s.ChangeGitAccess(ctx, a.ID, c)
			var refused *SettingError
			if !errors.As(err, &refused) || refused.Setting != setting || !errors.Is(err, ErrInvalid) && !errors.Is(err, ErrExists) {
				t.Errorf("%s %q: %v", setting, v, err)
			} else if strings.Contains(err.Error(), "s3cret") {
				t.Errorf("the refusal repeats the password: %v", err)
			}
		}
	}
	if got, err := s.FindGitAccess(ctx, a.ID); err != nil || got.Name != "acme" || got.Helper != "store" {
		t.Fatalf("a refused change was stored: %+v, %v", got, err)
	}
}

func TestTheMostExactAccessWins(t *testing.T) {
	s := openTemp(t)
	newAccess(t, s, "all")
	newAccess(t, s, "owner", "acme")
	newAccess(t, s, "repo", "other", "acme/shop")
	for project, c := range map[string]struct{ url, access, path string }{
		"shop":    {sshURL("acme/shop.git"), "repo", "acme/shop"},
		"case":    {"https://" + accessHost + "/ACME/Shop", "repo", "acme/shop"},
		"api":     {"ssh://" + gitAt + accessHost + ":2222/acme/api.git", "owner", "acme"},
		"alike":   {sshURL("acme-old/shop.git"), "all", ""},
		"sub":     {sshURL("acme/shop/deep.git"), "repo", "acme/shop"},
		"server":  {gitAt + "other.example.com:acme/shop.git", "", ""},
		"port":    {"https://" + accessHost + ":8443/acme/shop.git", "", ""},
		"plain":   {"http://" + accessHost + "/acme/shop.git", "", ""},
		"dots":    {sshURL("acme/../customer/shop.git"), "", ""},
		"nothing": {"/srv/shop.git", "", ""},
	} {
		addRemoteProject(t, s, project, c.url)
		g := selection(t, s, project)
		want := GitAccessMatched
		if c.access == "" {
			want = GitAccessNone
		}
		if g.State != want || g.Access.Name != c.access || g.Path != c.path || g.Problem() != nil || g.Reason() == "" {
			t.Errorf("%s: %+v", project, g)
		}
	}
}

func TestAnAssignedAccessBeatsTheMostExactOne(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	newAccess(t, s, "all")
	newAccess(t, s, "repo", "acme/shop")
	addRemoteProject(t, s, "shop", sshURL("acme/shop.git"))
	if _, err := s.SetGitAccess(ctx, "shop", "ALL"); err != nil {
		t.Fatal(err)
	}
	if g := selection(t, s, "shop"); g.State != GitAccessAssigned || g.Access.Name != "all" || g.URL != "https://"+accessHost+"/acme/shop.git" {
		t.Errorf("assigned: %+v", g)
	}
	if _, err := s.SetGitAccess(ctx, "shop", ""); err != nil {
		t.Fatal(err)
	}
	if g := selection(t, s, "shop"); g.State != GitAccessMatched || g.Access.Name != "repo" {
		t.Errorf("no longer assigned: %+v", g)
	}
	if _, err := s.SetGitAccess(ctx, "shop", "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown access: %v", err)
	}
}

func TestInsteadOfDoesNotMoveARepositoryAwayFromItsAccess(t *testing.T) {
	s := openTemp(t)
	newAccess(t, s, "acme")
	// The configuration of the project stands in for the one of the user.
	for project, c := range map[string]struct{ url, base, insteadOf string }{
		"to ssh": {"https://" + accessHost + "/acme/shop.git", gitAt + "work-alias:", "https://" + accessHost + "/"},
		"short":  {"work:acme/shop.git", sshURL(""), "work:"},
	} {
		p := addRemoteProject(t, s, project, c.url)
		if _, err := Git(context.Background(), p.Path, "config", "url."+c.base+".insteadOf", c.insteadOf); err != nil {
			t.Fatal(err)
		}
		if g := selection(t, s, project); g.State != GitAccessMatched || g.URL != "https://"+accessHost+"/acme/shop.git" {
			t.Errorf("%s: %+v", project, g)
		}
	}
}

func TestTheHTTPSAddressIsBuiltFromAnyAddress(t *testing.T) {
	plain, moved := GitAccess{Server: accessHost}, GitAccess{Server: accessHost, Address: "https://web.example.com:8443"}
	for _, c := range []struct {
		access    GitAccess
		raw, want string
	}{
		{plain, sshURL("acme/shop.git"), "https://git.example.com/acme/shop.git"},
		{plain, accessHost + ":/acme/shop", "https://git.example.com/acme/shop"},
		{plain, "ssh://git:s3cret@" + "GIT.example.com:2222//acme/shop.git/", "https://git.example.com/acme/shop.git"},
		{plain, "https://user:s3cret@" + "git.example.com:443/acme/shop.git", "https://git.example.com/acme/shop.git"},
		{plain, sshURL("acme/a=b c.git"), "https://git.example.com/acme/a%3Db%20c.git"},
		{moved, sshURL("acme/shop.git"), "https://web.example.com:8443/acme/shop.git"},
		{moved, "https://git.example.com/acme/shop.git", "https://web.example.com:8443/acme/shop.git"},
		{moved, "https://web.example.com:8443/acme/shop.git", "https://web.example.com:8443/acme/shop.git"},
		{moved, "https://web.example.com/acme/shop.git", ""},
		{plain, "https://git.example.com.evil.example/acme/shop.git", ""},
		{plain, "https://git.example.com@" + "evil.example/acme/shop.git", ""},
		{plain, "https://evil.example/https://git.example.com/acme", ""},
		{plain, "https://git.example.com/acme/shop.git?x=1", ""},
		{plain, "ssh://git.example.com:port/acme", ""},
		{plain, accessHost + ":", ""},
		{plain, "git://git.example.com/acme/shop.git", ""},
	} {
		got := ""
		if r, ok := parseRemote(c.raw); ok && c.access.serves(r) {
			got = c.access.urlFor(r)
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.raw, got, c.want)
		}
	}
}

// accessInUse is a store with the access "acme", which "shop" has by its remote and "site" by assignment, and
// the access "all" for the rest.
func accessInUse(t *testing.T) (*Store, GitAccess) {
	t.Helper()
	s := openTemp(t)
	a := newAccess(t, s, "acme", "acme")
	newAccess(t, s, "all")
	for name, path := range map[string]string{"shop": "acme/shop.git", "site": "customer/site.git", "tool": "customer/tool.git"} {
		addRemoteProject(t, s, name, sshURL(path))
	}
	if _, err := s.SetGitAccess(context.Background(), "site", "acme"); err != nil {
		t.Fatal(err)
	}
	return s, a
}

func TestRenamingKeepsTheIDAndTheAssignment(t *testing.T) {
	s, a := accessInUse(t)
	name := "Acme GmbH"
	b, err := s.ChangeGitAccess(context.Background(), "acme", GitAccessChange{Name: &name})
	if err != nil || b.ID != a.ID || b.Name != name {
		t.Fatalf("%+v, %v", b, err)
	}
	if g := selection(t, s, "site"); g.State != GitAccessAssigned || g.Access.ID != a.ID || g.Access.Name != name {
		t.Errorf("after the renaming: %+v", g)
	}
}

func TestRemovingNamesTheProjects(t *testing.T) {
	ctx := context.Background()
	s, a := accessInUse(t)
	before, err := s.GitAccessProjects(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	gone, after, err := s.RemoveGitAccess(ctx, a.ID)
	if err != nil || gone.ID != a.ID {
		t.Fatalf("%+v, %v", gone, err)
	}
	for _, list := range [][]Project{before, after} {
		if len(list) != 2 || list[0].Name != "shop" || list[1].Name != "site" {
			t.Errorf("projects: %+v", list)
		}
	}
	if g := selection(t, s, "site"); g.State != GitAccessMatched || g.Access.Name != "all" {
		t.Errorf("after the removal: %+v", g)
	}
	if _, err := s.FindGitAccess(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("found again: %v", err)
	}
}

func TestExpiringGitAccesses(t *testing.T) {
	ctx, s := context.Background(), openTemp(t)
	for name, day := range map[string]string{"never": "", "far": "2026-03-16", "near": "2026-03-15", "today": "2026-03-01", "past": "2026-02-27"} {
		if _, err := s.AddGitAccess(ctx, GitAccess{Name: name, Server: accessHost, Helper: "store", Expires: day}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.ExpiringGitAccesses(ctx, time.Date(2026, 3, 1, 23, 30, 0, 0, time.FixedZone("west", -8*3600)))
	if err != nil || len(list) != 3 || list[0].Name != "near" || list[1].Name != "past" || list[2].Name != "today" {
		t.Fatalf("%+v, %v", list, err)
	}
	for i, want := range []int{14, -2, 0} {
		if days, ok := list[i].DaysLeft(time.Date(2026, 3, 1, 0, 10, 0, 0, time.UTC)); !ok || days != want {
			t.Errorf("%s: %d days, want %d", list[i].Name, days, want)
		}
	}
}

// TestDatabaseOfMigration0018TakesTheGitAccesses opens a database in the state before the accesses, with a
// project, and expects the current schema to take it over.
func TestDatabaseOfMigration0018TakesTheGitAccesses(t *testing.T) {
	dir := useTempDir(t)
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, name := range names {
		if base := strings.TrimPrefix(name, "migrations/"); base < "0019" {
			b, err := fs.ReadFile(migrationFiles, name)
			if err != nil {
				t.Fatal(err)
			}
			old[base] = &fstest.MapFile{Data: b}
		}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at, remote) VALUES ('p1', 'shop', '/srv/shop', '2026-01-01T00:00:00Z', 'upstream')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if p, err := s.FindProject(context.Background(), "shop"); err != nil || p.Remote != "upstream" || p.GitAccess != "" {
		t.Fatalf("project %+v, %v", p, err)
	}
	a := newAccess(t, s, "acme")
	if p, err := s.SetGitAccess(context.Background(), "shop", "acme"); err != nil || p.GitAccess != a.ID {
		t.Fatalf("project %+v, %v", p, err)
	}
}

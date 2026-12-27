package doctor

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// fakeHost has every program, much of everything, a user manager and lingering; no service is set up.
type fakeHost struct {
	missing []string
	calls   []string
}

func (f *fakeHost) host(goos string) Host {
	return Host{
		GOOS: goos,
		LookPath: func(name string) (string, error) {
			if slices.Contains(f.missing, name) {
				return "", errors.New("not found")
			}
			return name, nil
		},
		Output: func(_ context.Context, name string, args ...string) ([]byte, error) {
			f.calls = append(f.calls, name+" "+strings.Join(args, " "))
			switch {
			case name == "docker":
				return []byte(`["name=seccomp"]`), nil
			case name == "loginctl":
				return []byte("Linger=yes\n"), nil
			}
			return nil, errors.New("unexpected")
		},
		UID:         func() int { return 1000 },
		CPUs:        func() int { return 1024 },
		Memory:      func() (uint64, error) { return 1 << 40, nil },
		Free:        func(string) (uint64, error) { return 1 << 40, nil },
		Writable:    func(string) error { return nil },
		UserManager: func() bool { return true },
		Installed:   func(context.Context) (bool, error) { return false, nil },
	}
}

func report(t *testing.T, dir string, h Host) kit.Report {
	t.Helper()
	reg, err := New(Options{DataDir: dir, Host: h})
	if err != nil {
		t.Fatal(err)
	}
	r, err := reg.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func severity(t *testing.T, r kit.Report, id string) kit.Severity {
	t.Helper()
	f, found := r.Find(id)
	if !found {
		t.Fatalf("no finding %q in %+v", id, r.Findings)
	}
	return f.Severity
}

func want(t *testing.T, r kit.Report, severities map[string]kit.Severity) {
	t.Helper()
	for id, s := range severities {
		if got := severity(t, r, id); got != s {
			f, _ := r.Find(id)
			t.Errorf("%s: %s, want %s (%+v)", id, got, s, f)
		}
	}
}

// home is an empty home, so that nothing of the real one is read.
func home(t *testing.T) string {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, "config"))
	return h
}

func TestEmptyMachine(t *testing.T) {
	home(t)
	dir := filepath.Join(t.TempDir(), "data")
	f := &fakeHost{missing: []string{"just", "podman"}}
	r := report(t, dir, f.host("linux"))
	want(t, r, map[string]kit.Severity{
		"git": kit.SeverityOK, "data-dir": kit.SeverityOK, "disk-space": kit.SeverityOK, "state": kit.SeverityOK,
		"just": kit.SeverityWarning, "make": kit.SeverityOK, "budget": kit.SeverityOK,
		"container.docker": kit.SeverityInfo, "user-manager": kit.SeverityOK, "service": kit.SeverityInfo,
		"linger": kit.SeverityOK, "remote": kit.SeverityOK, "status-command": kit.SeverityOK, "recipes": kit.SeverityOK,
	})
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the data directory was created: %v", err)
	}
	if r.HasError() {
		t.Errorf("errors: %+v", r.Findings)
	}
}

func TestOtherSystemsDoNotCheckTheService(t *testing.T) {
	home(t)
	for _, goos := range []string{"darwin", "windows"} {
		f := &fakeHost{}
		r := report(t, t.TempDir(), f.host(goos))
		for _, id := range []string{"user-manager", "service", "linger"} {
			got, _ := r.Find(id)
			if got.Severity != kit.SeverityUnchecked || got.Reason == "" {
				t.Errorf("%s %s: %+v", goos, id, got)
			}
		}
		if len(f.calls) != 0 {
			t.Errorf("%s ran %v", goos, f.calls)
		}
	}
}

func TestAServiceWithoutLingeringWarns(t *testing.T) {
	home(t)
	h := (&fakeHost{}).host("linux")
	h.Installed = func(context.Context) (bool, error) { return true, nil }
	h.Output = func(context.Context, string, ...string) ([]byte, error) { return []byte("Linger=no\n"), nil }
	want(t, report(t, t.TempDir(), h), map[string]kit.Severity{"service": kit.SeverityOK, "linger": kit.SeverityWarning})
}

func TestMachineProblems(t *testing.T) {
	home(t)
	f := &fakeHost{missing: []string{"git", "docker", "podman"}}
	h := f.host("linux")
	h.Free = func(string) (uint64, error) { return 1 << 20, nil }
	h.Writable = func(string) error { return errors.New("permission denied") }
	h.UserManager = func() bool { return false }
	r := report(t, t.TempDir(), h)
	want(t, r, map[string]kit.Severity{
		"git": kit.SeverityError, "data-dir": kit.SeverityError, "disk-space": kit.SeverityWarning,
		"container": kit.SeverityInfo, "user-manager": kit.SeverityWarning, "service": kit.SeverityUnchecked,
		"remote": kit.SeverityUnchecked,
	})
}

// project adds a Git repository with the files as the project name to the data directory data.
func project(t *testing.T, data, name string, files map[string]string) (*core.Store, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	testgit.Init(t, dir)
	testgit.Commit(t, dir, "start", files)
	s, err := core.OpenStoreAt(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProject(context.Background(), dir, name); err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func watch(t *testing.T, s *core.Store, name, recipe string) {
	t.Helper()
	branches := "main"
	if _, err := s.SetWatch(context.Background(), name, core.WatchChange{Branches: &branches, Recipe: &recipe}); err != nil {
		t.Fatal(err)
	}
}

// snapshot is every path below the directories with its mode and content.
func snapshot(t *testing.T, dirs ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			var content []byte
			if info.Mode().IsRegular() {
				if content, err = os.ReadFile(path); err != nil {
					return err
				}
			}
			out[path] = info.Mode().String() + " " + string(content)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestProjects(t *testing.T) {
	h := home(t)
	data := t.TempDir()
	// Watched, with a remote that is not there, a recipe it lacks and a status command that is not there.
	s, watched := project(t, data, "Watched App", map[string]string{"Makefile": "check:\n\ttrue\n"})
	testgit.Run(t, watched, "remote", "add", "origin", "file://"+filepath.ToSlash(filepath.Join(h, "gone.git")))
	watch(t, s, "Watched App", "deploy")
	if _, err := s.SetStatusCommand(context.Background(), "Watched App", "./no-such-program"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	// Not watched: a broken remote only warns, and no remote is no problem.
	s, other := project(t, data, "other", map[string]string{"a": "a"})
	testgit.Run(t, other, "remote", "add", "origin", "file://"+filepath.ToSlash(filepath.Join(h, "gone.git")))
	s.Close()
	s, _ = project(t, data, "local", map[string]string{"justfile": "x:\n"})
	s.Close()

	f := &fakeHost{missing: []string{"just", "make", "no-such-program"}}
	fake := f.host("linux")
	lookPath := fake.LookPath
	fake.LookPath = func(name string) (string, error) {
		if strings.HasSuffix(name, "no-such-program") {
			return "", errors.New("not found")
		}
		return lookPath(name)
	}
	before := snapshot(t, data, h, watched, other)
	r := report(t, data, fake)
	if after := snapshot(t, data, h, watched, other); !same(before, after) {
		t.Errorf("the checks changed something:\n%v\n%v", before, after)
	}
	want(t, r, map[string]kit.Severity{
		"just.local": kit.SeverityError, "make.watched-app": kit.SeverityError,
		"remote.watched-app": kit.SeverityError, "remote.other": kit.SeverityWarning,
		"status-command.watched-app": kit.SeverityError, "recipes.watched-app-deploy": kit.SeverityError,
		"service": kit.SeverityWarning,
	})
	if _, found := r.Find("remote.local"); found {
		t.Error("a project without a remote has a finding")
	}

}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestOutdatedDatabaseIsNotMigrated(t *testing.T) {
	home(t)
	data := t.TempDir()
	s, err := core.OpenStoreAt(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`DELETE FROM schema_migrations WHERE version = 1`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	before := snapshot(t, data)
	f := &fakeHost{}
	r := report(t, data, f.host("linux"))
	want(t, r, map[string]kit.Severity{"state": kit.SeverityWarning, "remote": kit.SeverityUnchecked})
	if !same(before, snapshot(t, data)) {
		t.Error("the database was changed")
	}
}

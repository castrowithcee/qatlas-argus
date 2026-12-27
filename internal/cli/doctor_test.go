package cli

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
)

// hermeticDoctor is a machine that has every program and much of everything.
func hermeticDoctor() doctor.Options {
	return doctor.Options{Host: doctor.Host{
		GOOS:        "darwin",
		LookPath:    func(name string) (string, error) { return name, nil },
		Output:      func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("none") },
		UID:         func() int { return 1000 },
		CPUs:        func() int { return 1024 },
		Memory:      func() (uint64, error) { return 1 << 40, nil },
		Free:        func(string) (uint64, error) { return 1 << 40, nil },
		Writable:    func(string) error { return nil },
		UserManager: func() bool { return false },
		Installed:   func(context.Context) (bool, error) { return false, nil },
	}}
}

// doctorMachine replaces the machine of doctor with one that has no program but git, if git says so.
func doctorMachine(t *testing.T, git bool) {
	t.Helper()
	t.Setenv(core.DataDirEnv, t.TempDir())
	old := doctorOptions
	t.Cleanup(func() { doctorOptions = old })
	doctorOptions = hermeticDoctor()
	doctorOptions.Host.LookPath = func(name string) (string, error) {
		if name == "git" && git {
			return name, nil
		}
		return "", errors.New("not found")
	}
}

func TestDoctorExitCode(t *testing.T) {
	for _, c := range []struct {
		git  bool
		code int
		want string
	}{{true, 0, "ok"}, {false, 3, "error"}} {
		doctorMachine(t, c.git)
		code, out, errOut := run(t, "--output", "json", "doctor", "git")
		var got []map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("output %q: %v", out, err)
		}
		if code != c.code || len(got) != 1 || got[0]["severity"] != c.want {
			t.Errorf("code %d, output %q, stderr %q", code, out, errOut)
		}
	}
	// Warnings and notes, here a missing just and no container runtime, do not change the code.
	doctorMachine(t, true)
	if code, out, errOut := run(t, "doctor"); code != 0 {
		t.Errorf("code %d, output %q, stderr %q", code, out, errOut)
	}
	if code, _, _ := run(t, "--host", "ci", "doctor"); code != 2 {
		t.Errorf("--host: code %d, want 2", code)
	}
}

var errRefused = errors.New("refused by the test")

// fakeProvision notes the commands of the repairs and runs none; done is told each one.
type fakeProvision struct {
	did  []string
	fail error
	done func()
}

func (f *fakeProvision) runner(ask func() bool) provision.Runner {
	return provision.Runner{Ask: ask,
		Query: func(context.Context, []string) ([]byte, error) { return nil, f.fail },
		Change: func(_ context.Context, argv []string) error {
			f.did = append(f.did, strings.Join(argv, " "))
			if f.done != nil {
				f.done()
			}
			return f.fail
		}}
}

func (f *fakeProvision) use(t *testing.T) {
	t.Helper()
	old := localProvision
	t.Cleanup(func() { localProvision = old })
	localProvision = f.runner
}

// withoutGit is a Linux machine that has apt and no git until the repair installed it.
func withoutGit(t *testing.T) *fakeProvision {
	t.Helper()
	doctorMachine(t, false)
	there := []string{"apt-get", "sudo"}
	doctorOptions.Host.GOOS = "linux"
	doctorOptions.Host.LookPath = func(name string) (string, error) {
		if slices.Contains(there, name) {
			return name, nil
		}
		return "", errors.New("not found")
	}
	f := &fakeProvision{}
	f.done = func() {
		if len(f.did) == 2 {
			there = append(there, "git")
		}
	}
	f.use(t)
	return f
}

func TestDoctorRepairsOnlyWithAConfirmation(t *testing.T) {
	f := withoutGit(t)
	steps := []string{"sudo -n apt-get update", "sudo -n apt-get install -y git"}
	for _, args := range [][]string{{"doctor", "git"}, {"--agent", "doctor", "git"}, {"--output", "json", "doctor", "git"}} {
		code, out, errOut := run(t, args...)
		if code != 3 || len(f.did) != 0 || !strings.Contains(out, steps[1]) {
			t.Fatalf("%v: code %d, ran %v, out %q, err %q", args, code, f.did, out, errOut)
		}
	}
	code, out, errOut := run(t, "--output", "json", "doctor", "git", "--confirm")
	var got []map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got) != 1 || got[0]["severity"] != "ok" {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	if !slices.Equal(f.did, steps) || !strings.Contains(errOut, steps[1]) {
		t.Fatalf("ran %v, err %q", f.did, errOut)
	}
}

func TestDoctorNamesTheCommandWhereSudoCannotAsk(t *testing.T) {
	f := withoutGit(t)
	f.fail = errors.New("a password is required")
	code, _, errOut := run(t, "doctor", "git", "--confirm")
	if code != 3 || len(f.did) != 1 || !strings.Contains(errOut, "`sudo apt-get update && sudo apt-get install -y git`") {
		t.Fatalf("code %d, ran %v, err %q", code, f.did, errOut)
	}
}

func TestSudoAsksOnlyAPersonAtATerminal(t *testing.T) {
	withoutGit(t)
	old := atTerminal
	t.Cleanup(func() { atTerminal = old })
	atTerminal = func() bool { return true }
	for _, c := range []struct {
		args []string
		want string
	}{{[]string{"--output", "json", "doctor", "git"}, "sudo apt-get"}, {[]string{"--agent", "doctor", "git"}, "sudo -n apt-get"}} {
		if _, out, _ := run(t, c.args...); !strings.Contains(out, c.want) {
			t.Errorf("%v: %q is not in %q", c.args, c.want, out)
		}
	}
}

// The overview and the update check in the background, where nobody can confirm.
func TestTheBackgroundCheckNeverRepairs(t *testing.T) {
	f := withoutGit(t)
	overviewRowsOf(t)
	if code, _, errOut := run(t, "update", "migrate", "v0.1.0"); code != 0 || !strings.Contains(errOut, "git is not on the search path") {
		t.Fatalf("code %d, err %q", code, errOut)
	}
	if len(f.did) != 0 {
		t.Fatalf("ran %v", f.did)
	}
}

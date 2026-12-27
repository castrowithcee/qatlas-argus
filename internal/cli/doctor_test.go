package cli

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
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

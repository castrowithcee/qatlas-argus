package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// systemd is an invented user manager: it knows one unit, whether it runs and what was asked of it.
type systemd struct {
	gone, active, lingers bool
	// keepsLinger refuses to turn lingering on.
	keepsLinger bool
	// answers says that a service answers on the socket.
	answers bool
	// dead keeps a started service from answering.
	dead  bool
	calls []string
	// signalled is the process that was asked to restart, and deaf the failure of that.
	signalled int
	deaf      error
}

func (s *systemd) run(_ context.Context, name string, args ...string) ([]byte, error) {
	if s.gone {
		return nil, errors.New("no bus")
	}
	if name == "loginctl" {
		if slices.Contains(args, "enable-linger") {
			s.calls = append(s.calls, "enable-linger")
			if s.keepsLinger {
				return nil, errors.New("an administrator has to do that")
			}
			s.lingers = true
			return nil, nil
		}
		if s.lingers {
			return []byte("Linger=yes\n"), nil
		}
		return []byte("Linger=no\n"), nil
	}
	line := strings.Join(args, " ")
	switch {
	case line == "--user show --property=Version":
		return []byte("Version=255\n"), nil
	case strings.HasPrefix(line, "--user show"):
		unit := filepath.Join(os.Getenv("HOME"), ".config/systemd/user/qargus.service")
		state, pid, file := "inactive", "0", ""
		if _, err := os.Stat(unit); err == nil {
			file = "enabled"
		}
		if s.active {
			state, pid = "active", "4242"
		}
		return []byte("ActiveState=" + state + "\nMainPID=" + pid + "\nUnitFileState=" + file + "\n"), nil
	}
	s.calls = append(s.calls, args[1])
	switch args[1] {
	case "start", "restart":
		s.active, s.answers = true, !s.dead
	case "stop", "disable":
		s.active, s.answers = false, false
	}
	return nil, nil
}

const testPath = "/opt/tools/bin:/usr/bin"

// setup is a service on an invented systemd in a home of the test, where qargus is installed.
func setup(t *testing.T) (*Service, *systemd) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PATH", testPath)
	t.Setenv(core.DataDirEnv, "")
	exe := filepath.Join(home, ".local/bin/qargus")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	sd := &systemd{}
	s, err := New(Host{
		Run:        sd.run,
		Executable: func() (string, error) { return exe, nil },
		Ask: func(context.Context) (protocol.Message, error) {
			if !sd.answers {
				return protocol.Message{}, errors.New("nobody answers")
			}
			return protocol.Message{Version: "v9.9.9", Restarting: sd.signalled > 0}, nil
		},
		Signal: func(pid int) error { sd.signalled = pid; return sd.deaf },
		Tests:  func(pid int) (int, error) { return 3, nil },
		Wait:   time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, sd
}

func unitText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), ".config/systemd/user/qargus.service"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantStatus(t *testing.T, s *Service, want Status) {
	t.Helper()
	if st, err := s.Status(context.Background()); err != nil || st != want {
		t.Fatalf("status %+v, %v, want %+v", st, err, want)
	}
}

func TestServiceFromSetUpToRemoval(t *testing.T) {
	s, sd := setup(t)
	ctx := context.Background()
	wantStatus(t, s, Status{})
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	if u := unitText(t); !strings.Contains(u, "ExecStart=%h/.local/bin/qargus serve --path=/opt/tools/bin:/usr/bin\n") {
		t.Fatalf("unit:\n%s", u)
	}
	wantStatus(t, s, Status{Installed: true, Path: testPath})
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	sd.lingers = true
	wantStatus(t, s, Status{Installed: true, Path: testPath, Running: true, PID: 4242, Version: "v9.9.9", Linger: true, Tests: 3})
	for _, act := range []func(context.Context) error{s.Restart, s.Stop} {
		if err := act(ctx); err != nil {
			t.Fatal(err)
		}
	}
	wantStatus(t, s, Status{Installed: true, Path: testPath, Linger: true})
	if err := s.Remove(ctx); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, s, Status{Linger: true})
}

func TestAUnitChangedByHandNamesNoPath(t *testing.T) {
	s, _ := setup(t)
	if err := s.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(os.Getenv("HOME"), ".config/systemd/user/qargus.service")
	if err := os.WriteFile(unit, []byte(strings.Replace(unitText(t), " --path="+testPath, "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, s, Status{Installed: true})
}

func TestInstallTakesOverTheDataDirectory(t *testing.T) {
	s, _ := setup(t)
	t.Setenv(core.DataDirEnv, "/srv/argus-data")
	if err := s.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if u := unitText(t); !strings.Contains(u, " --data-dir=/srv/argus-data\n") {
		t.Fatalf("unit:\n%s", u)
	}
}

func TestInstallRefusesWhatTheUnitCannotCarry(t *testing.T) {
	for name, c := range map[string]struct{ key, value, want string }{
		"path":           {"PATH", "/usr/bin:/opt/my tools", `"/opt/my tools"`},
		"empty path":     {"PATH", "", "PATH is empty"},
		"data directory": {core.DataDirEnv, "/srv/100%", `"/srv/100%"`},
	} {
		t.Run(name, func(t *testing.T) {
			s, sd := setup(t)
			t.Setenv(c.key, c.value)
			wantError(t, s.Install(context.Background()), c.want)
			if len(sd.calls) != 0 {
				t.Fatalf("systemd was asked for %v", sd.calls)
			}
		})
	}
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	var derr *Error
	if !errors.As(err, &derr) || !strings.Contains(derr.Message, want) || derr.NextStep == "" {
		t.Fatalf("error %v, want %q with a next step", err, want)
	}
}

func TestInstallNamesAProgramElsewhere(t *testing.T) {
	s, _ := setup(t)
	s.h.Executable = func() (string, error) { return "/opt/qargus", nil }
	wantError(t, s.Install(context.Background()), "/opt/qargus")
}

func TestStartBesideAServiceByHandIsRefused(t *testing.T) {
	s, sd := setup(t)
	ctx := context.Background()
	if err := s.Install(ctx); err != nil {
		t.Fatal(err)
	}
	sd.answers, sd.calls = true, nil
	wantStatus(t, s, Status{Installed: true, Path: testPath, Version: "v9.9.9", ByHand: true})
	wantError(t, s.Start(ctx), "started by hand")
	wantError(t, s.Restart(ctx), "started by hand")
	if len(sd.calls) != 0 {
		t.Fatalf("systemd was asked for %v", sd.calls)
	}
}

func TestStartReportsAServiceThatDoesNotAnswer(t *testing.T) {
	s, sd := setup(t)
	if err := s.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	sd.dead = true
	wantError(t, s.Start(context.Background()), "does not answer")
}

func TestEveryActionNeedsAUserManagerAndAServiceToSteer(t *testing.T) {
	s, sd := setup(t)
	ctx := context.Background()
	for _, act := range []func(context.Context) error{s.Start, s.Stop, s.Restart} {
		wantError(t, act(ctx), "not set up")
	}
	sd.gone = true
	status := func(ctx context.Context) error { _, err := s.Status(ctx); return err }
	for _, act := range []func(context.Context) error{s.Install, s.Start, s.Stop, s.Restart, s.Remove, status} {
		wantError(t, act(ctx), "no systemd user manager")
	}
}

func TestUpdatedAsksOnlyTheRunningServiceOfSystemdToRestart(t *testing.T) {
	s, sd := setup(t)
	ctx := context.Background()
	exe, _ := s.h.Executable()
	updated := func(exe string, want Update, signalled int) {
		t.Helper()
		sd.signalled = 0
		if got, err := Updated(ctx, s.h, exe); err != nil || got != want || sd.signalled != signalled {
			t.Fatalf("%q, %v, signalled %d, want %q, %d", got, err, sd.signalled, want, signalled)
		}
	}
	updated(exe, UpdateNone, 0)
	sd.answers = true
	updated(exe, UpdateByHand, 0)
	sd.gone = true
	updated(exe, UpdateByHand, 0)
	sd.gone, sd.answers = false, false
	if err := errors.Join(s.Install(ctx), s.Start(ctx)); err != nil {
		t.Fatal(err)
	}
	updated("/opt/other/qargus", UpdateNone, 0)
	updated(exe, UpdateRestarts, 4242)
	if st, err := s.Status(ctx); err != nil || !st.Restarting {
		t.Fatalf("status %+v, %v", st, err)
	}
	sd.deaf = errors.New("no such process")
	if _, err := Updated(ctx, s.h, exe); err == nil {
		t.Fatal("a failed signal is not reported")
	}
}

func TestEnableLingerGoesThroughSudoWhereTheSystemRefuses(t *testing.T) {
	s, sd := setup(t)
	ctx := context.Background()
	if err := s.EnableLinger(ctx); err != nil || !sd.lingers {
		t.Fatalf("lingers %v, %v", sd.lingers, err)
	}
	if os.Getuid() == 0 {
		return // root needs no sudo
	}
	sd.lingers, sd.keepsLinger = false, true
	command := "sudo loginctl enable-linger " + strconv.Itoa(os.Getuid())
	var failed *provision.Failed
	if err := s.EnableLinger(ctx); !errors.As(err, &failed) || failed.ByHand != command {
		t.Fatalf("without a runner: %v", err)
	}
	var did []string
	s.h.Runner = provision.Runner{Ask: func() bool { return true }, Change: func(_ context.Context, argv []string) error {
		did = append(did, strings.Join(argv, " "))
		sd.lingers = true
		return nil
	}}
	if err := s.EnableLinger(ctx); err != nil || !slices.Equal(did, []string{command}) {
		t.Fatalf("ran %v, %v", did, err)
	}
	wantStatus(t, s, Status{Linger: true})
}

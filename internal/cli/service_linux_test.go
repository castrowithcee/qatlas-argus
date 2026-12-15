package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

// fakeSystemd replaces the machine of the service commands: a home of the test, a user manager that only notes
// what it is asked, and a service with tests. It returns the notes.
func fakeSystemd(t *testing.T, tests int) *[]string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PATH", "/usr/bin")
	t.Setenv("QARGUS_DATA_DIR", "")
	exe := filepath.Join(home, ".local/bin/qargus")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	active := false
	var did []string
	old := daemonHost
	t.Cleanup(func() { daemonHost = old })
	daemonHost = daemon.Host{
		Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
			if name == "loginctl" {
				return []byte("Linger=no\n"), nil
			}
			if args[1] == "show" {
				state, pid, file := "inactive", "0", ""
				if active {
					state, pid = "active", "4242"
				}
				if _, err := os.Stat(filepath.Join(home, ".config/systemd/user/qargus.service")); err == nil {
					file = "enabled"
				}
				return []byte("ActiveState=" + state + "\nMainPID=" + pid + "\nUnitFileState=" + file + "\n"), nil
			}
			did = append(did, args[1])
			active = args[1] == "start" || args[1] == "restart" || active && args[1] != "stop" && args[1] != "disable"
			return nil, nil
		},
		Executable: func() (string, error) { return exe, nil },
		Version: func(context.Context) (string, error) {
			if !active {
				return "", errors.New("nobody answers")
			}
			return "v9.9.9", nil
		},
		Tests: func(int) (int, error) { return tests, nil },
	}
	return &did
}

func TestServiceCommandsPrintTheState(t *testing.T) {
	fakeSystemd(t, 0)
	code, out, errOut := run(t, "--output", "json", "service", "install")
	if st := decodeService(t, out); code != 0 || st["installed"] != true || st["running"] != false || !strings.Contains(st["hint"].(string), "service start") {
		t.Fatalf("install: code %d, out %q, err %q", code, out, errOut)
	}
	code, out, errOut = run(t, "--output", "json", "service", "start")
	st := decodeService(t, out)
	if code != 0 || st["running"] != true || st["pid"] != 4242.0 || st["version"] != "v9.9.9" || st["by_hand"] != false ||
		st["linger"] != false || st["tests"] != 0.0 || !strings.Contains(st["hint"].(string), daemon.LingerCommand) {
		t.Fatalf("start: code %d, out %q, err %q", code, out, errOut)
	}
}

func TestServiceGoesWithoutAQuestionWhenNoTestRuns(t *testing.T) {
	did := fakeSystemd(t, 0)
	run(t, "service", "install")
	run(t, "service", "start")
	if code, out, _ := run(t, "service", "status"); code != 0 || !strings.Contains(out, "4242") || !strings.Contains(out, daemon.LingerCommand) {
		t.Fatalf("status: code %d, out %q", code, out)
	}
	for _, name := range []string{"restart", "stop", "remove"} {
		if code, _, errOut := run(t, "service", name); code != 0 {
			t.Fatalf("%s without tests: code %d, err %q", name, code, errOut)
		}
	}
	if _, out, _ := run(t, "--output", "json", "service", "status"); decodeService(t, out)["installed"] != false {
		t.Fatalf("state after the removal: %s", out)
	}
	if want := []string{"daemon-reload", "enable", "start", "restart", "stop", "disable", "daemon-reload"}; !slices.Equal(*did, want) {
		t.Fatalf("systemd was asked for %v, want %v", *did, want)
	}
}

func TestServiceAsksBeforeItCancelsTests(t *testing.T) {
	did := fakeSystemd(t, 2)
	run(t, "service", "install")
	run(t, "service", "start")
	for _, name := range []string{"stop", "restart", "remove"} {
		*did = nil
		code, _, errOut := run(t, "service", name)
		if code != 2 || !strings.Contains(errOut, "--yes") || len(*did) != 0 {
			t.Fatalf("%s: code %d, err %q, did %v", name, code, errOut, *did)
		}
	}
	if code, _, errOut := run(t, "service", "restart", "--yes"); code != 0 || !slices.Contains(*did, "restart") {
		t.Fatalf("restart --yes: code %d, err %q, did %v", code, errOut, *did)
	}
}

func TestServiceFailureHasANextStep(t *testing.T) {
	fakeSystemd(t, 0)
	code, _, errOut := run(t, "--output", "json", "service", "start")
	if code == 0 || !strings.Contains(errOut, "not set up") || !strings.Contains(errOut, "qargus service install") {
		t.Fatalf("code %d, err %q", code, errOut)
	}
}

func TestServeOptionsReplaceTheEnvironment(t *testing.T) {
	setup(t)
	t.Setenv("PATH", "/usr/bin")
	t.Setenv("XDG_RUNTIME_DIR", shortDir(t))
	// A file in the place of the data directory ends serve before it listens.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "serve", "--path=/opt/tools", "--data-dir="+file); code == 0 || !strings.Contains(errOut, file) {
		t.Fatalf("code %d, err %q", code, errOut)
	}
	if p := os.Getenv("PATH"); p != "/opt/tools" {
		t.Fatalf("PATH %q", p)
	}
}

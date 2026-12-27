package tui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/release"
	"github.com/castrowithcee/qatlas-argus/internal/releasefake"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

// updateProgramEnv makes the test binary act as the newly installed program: the update runs the program it just
// installed, and here that program is a copy of the test binary. The value slow makes it hold on for a while.
const updateProgramEnv = "QARGUS_TEST_AS_PROGRAM"

func TestMain(m *testing.M) {
	if mode := os.Getenv(updateProgramEnv); mode != "" {
		logStep(strings.Join(os.Args[1:], " "))
		if mode == "slow" {
			time.Sleep(testwait.Scaled(700 * time.Millisecond))
			logStep("finished")
		}
		os.Exit(0)
	}
	// The vault process of a test is this binary with the arguments of the hidden command.
	if len(os.Args) > 2 && os.Args[1] == vault.ServeCommand && os.Args[2] == vault.ServeVerb {
		dir, err := core.DataDir()
		if err == nil {
			err = vault.New(dir).Serve(context.Background(), vault.ServeOptions{Version: "v1.1.0", Keys: release.TrustedKeys()})
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	// No test may run a command that changes this machine.
	localProvision = refusingProvision
	// A started interface waits for its first ticks, so the tests keep them short.
	tickInterval, hostsInterval, vaultEvery = time.Millisecond, time.Millisecond, time.Millisecond
	os.Exit(m.Run())
}

// logStep notes a line next to the program, as the tests of the command line do.
func logStep(line string) {
	if f, err := os.OpenFile(os.Args[0]+".steps", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		_, _ = f.WriteString(line + "\n")
		_ = f.Close()
	}
}

// rig is a model with an updater that talks to a fake release server, an installed program that is a copy of the
// test binary, and a service that nobody runs. Nothing in it reaches the network, the home or systemd.
type rig struct {
	m     *model
	exe   string
	srv   *releasefake.Server
	asked atomic.Int32
	keys  []ssh.PublicKey
}

func (r *rig) steps(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(r.exe + ".steps")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(b)
}

// newRig runs version running and serves tags signed by signer, of which trusted is the key the program trusts.
func newRig(t *testing.T, running string, signer, trusted ssh.Signer, tags ...string) *rig {
	t.Helper()
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	name := "qargus"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	r := &rig{exe: filepath.Join(t.TempDir(), "bin", name), keys: []ssh.PublicKey{trusted.PublicKey()}}
	if err := os.MkdirAll(filepath.Dir(r.exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r.exe, self, 0o755); err != nil {
		t.Fatal(err)
	}
	r.srv = releasefake.New(t, signer, self, tags...)
	t.Setenv(updateProgramEnv, "1")
	r.m = newTestModel(t)
	r.m.upd.updater = r.updater(t, running, r.srv.API())
	return r
}

// updater is an updater of the rig that asks the release API at api.
func (r *rig) updater(t *testing.T, running, api string) *upgrade.Updater {
	t.Helper()
	u, err := upgrade.New(upgrade.Config{Version: running, API: func() string { return api },
		Keys:       func() []ssh.PublicKey { return r.keys },
		Executable: func() (string, error) { return r.exe, nil },
		Daemon: daemon.Host{
			Run: func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("no user manager") },
			Ask: func(context.Context) (protocol.Message, error) {
				r.asked.Add(1)
				return protocol.Message{}, nil
			},
			Signal: func(int) error { return errors.New("no service to signal") },
		}})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// hangingAPI is a release API whose requests never answer until the test ends.
func hangingAPI(t *testing.T) string {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		select {
		case <-req.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	return srv.URL + "/repos/example/qargus"
}

// runInBackground runs cmd off the test goroutine, as the program does, and returns what it sends.
func runInBackground(cmd tea.Cmd) <-chan tea.Msg {
	out := make(chan tea.Msg, 1)
	go func() { out <- cmd() }()
	return out
}

func within(t *testing.T, what string, out <-chan tea.Msg) tea.Msg {
	t.Helper()
	select {
	case msg := <-out:
		return msg
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatalf("waited for %s", what)
		return nil
	}
}

// offlineUpdater is an updater whose release server is a closed port: tests that only draw never ask it.
func offlineUpdater(t testing.TB, version string) *upgrade.Updater {
	t.Helper()
	u, err := upgrade.New(upgrade.Config{Version: version, API: func() string { return "http://127.0.0.1:1/repos/example/qargus" },
		Keys:       func() []ssh.PublicKey { return nil },
		Executable: func() (string, error) { return filepath.Join(t.TempDir(), "qargus"), nil }})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

package service_test

import (
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/release"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// TestMain lets the test binary be the vault process too.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == vault.ServeCommand && os.Args[2] == vault.ServeVerb {
		dir, err := core.DataDir()
		if err == nil {
			err = vault.New(dir).Serve(context.Background(), vault.ServeOptions{Version: "v1.1.0", Keys: release.TrustedKeys()})
		}
		if err != nil {
			println(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestAWaitForTheVaultHoldsUpNoRestart restarts the service for an update and then stops it, both while a run waits for
// the vault: neither waits for the vault, and each next service tests the commit.
func TestAWaitForTheVaultHoldsUpNoRestart(t *testing.T) {
	s, w := watchSetup(t)
	ctx := context.Background()
	lib, err := s.FindProject(ctx, "lib")
	if err != nil {
		t.Fatal(err)
	}
	v := vault.New(s.Dir())
	made, err := v.Create(ctx, []byte("invented-passphrase"), vault.Details{Name: "key", Variable: "TEST_KEY", Projects: []string{lib.ID}}, []byte("invented-value"), false)
	t.Cleanup(func() { _ = v.Lock(ctx) })
	if err := errors.Join(err, made.OpenErr, v.Lock(ctx)); err != nil {
		t.Fatal(err)
	}
	restart := make(chan os.Signal, 1)
	_, over := serveUntil(t, restart)
	seeded(t, s)
	id := w.push(t, "two", "main")
	waitForVaultWait(t, s, id, 1)
	restart <- syscall.SIGUSR1
	if err := receive(t, over, "the service to end"); !errors.Is(err, service.ErrRestart) {
		t.Fatalf("the service ended with %v", err)
	}
	stop := serve(t)
	waitForVaultWait(t, s, id, 2)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	serve(t)
	waitForVaultWait(t, s, id, 3)
}

// waitForVaultWait waits until the nth run of lib is on the commit and waits for the vault, with every one before it
// ended by its service.
func waitForVaultWait(t *testing.T, s *core.Store, commit string, n int) {
	t.Helper()
	var list []runs.Run
	testwait.Until(t, 20*time.Second, "a run that waits for the vault", func() bool {
		list = pollRuns(t, s, "lib")
		return len(list) == n
	})
	if r := list[0]; r.Commit != commit || r.State != runs.Queued || r.Reason != runs.ReasonVaultLocked {
		t.Fatalf("run %+v", r)
	}
	for _, r := range list[1:] {
		if r.Commit != commit || r.State != runs.Cancelled || r.Reason != runs.ReasonServiceStopped {
			t.Fatalf("run %+v", r)
		}
	}
}

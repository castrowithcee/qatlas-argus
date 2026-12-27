package vault

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-kit/background"
	"github.com/castrowithcee/qatlas-kit/selfupdate"
	kitvault "github.com/castrowithcee/qatlas-kit/vault"
	"github.com/castrowithcee/qatlas-kit/vaultproc"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/release"
)

func TestOnlyAVaultKeptUnlockedOpensItself(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, false)
	endProcess(t, v)
	if open, err := v.Open(ctx); open || err != nil {
		t.Fatalf("open %v, %v without the option", open, err)
	}
	wantState(t, v, StateLocked)

	ok(t, v.SetKeepUnlocked(ctx, pass(), true))
	endProcess(t, v)
	st := wantState(t, v, StateUnlocked)
	if !st.KeepUnlocked || !st.LocksAt.IsZero() {
		t.Fatalf("status %+v", st)
	}
	endProcess(t, v)
	if open, err := v.Open(ctx); !open || err != nil {
		t.Fatalf("open %v, %v with the option", open, err)
	}
	if info, err := os.Stat(v.MachineKeyPath()); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatal(info, err)
	}
}

func TestSwitchingOffRemovesTheMachineKey(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, true)
	copied, err := os.ReadFile(v.MachineKeyPath())
	ok(t, err)
	ok(t, v.SetKeepUnlocked(ctx, pass(), false))
	if v.hasMachineKey() || wantState(t, v, StateLocked).KeepUnlocked {
		t.Fatal("the option is still on")
	}
	// A copy of the machine key opens nothing any more.
	ok(t, os.WriteFile(v.MachineKeyPath(), copied, 0o600))
	if open, err := v.Open(ctx); open || err == nil {
		t.Fatalf("open %v, %v with an old machine key", open, err)
	}
}

func TestLockByHandHoldsUntilTheNextUnlock(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, true)
	ok(t, v.Lock(ctx))
	if v.hasMachineKey() {
		t.Fatal("the machine key is still there")
	}
	if st := wantState(t, v, StateLocked); !st.KeepUnlocked {
		t.Fatalf("status %+v", st)
	}
	ok(t, v.Unlock(ctx, pass()))
	endProcess(t, v)
	wantState(t, v, StateUnlocked)
}

func TestCallsAtOnceStartOneProcess(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, true)
	endProcess(t, v)
	var starts atomic.Int32
	startProcess = func(ctx context.Context, c *vaultproc.Client, cmd background.Command, snap kitvault.Snapshot, o background.Options) (vaultproc.Status, error) {
		starts.Add(1)
		return vaultproc.Start(ctx, c, cmd, snap, o)
	}
	t.Cleanup(func() { startProcess = vaultproc.Start })
	pids := make([]int, 8)
	var wg sync.WaitGroup
	for i := range pids {
		wg.Go(func() {
			// A value of its own, as another process has.
			st, open, err := New(v.data).open(ctx)
			if !open || err != nil {
				t.Errorf("open %v, %v", open, err)
			}
			pids[i] = st.PID
		})
	}
	wg.Wait()
	if slices.Sort(pids); starts.Load() != 1 || pids[0] == 0 || pids[0] != pids[len(pids)-1] {
		t.Fatalf("%d starts, processes %v", starts.Load(), pids)
	}
}

func TestALockIsNotUndoneByACallAtTheSameTime(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, true)
	endProcess(t, v)
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() { _, _ = New(v.data).Open(ctx) })
	}
	ok(t, v.Lock(ctx))
	wantState(t, v, StateLocked)
	wg.Wait()
	wantState(t, v, StateLocked)
}

// A change reaches the running process, which stays the same. What a process holds after a reload is seen in a server of
// this test alone, because no operation of the real one returns a value.
func TestReloadTakesTheStoredDocument(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, false)
	first, running, err := v.processStatus(ctx)
	if !running || err != nil {
		t.Fatal(running, err)
	}
	if _, err := v.Add(ctx, pass(), forProjects("shop", "SHOP_KEY", "p1"), secret("shop")); err != nil {
		t.Fatal(err)
	}
	second, running, err := v.processStatus(ctx)
	if !running || err != nil || second.PID != first.PID {
		t.Fatalf("process %d became %d, %v", first.PID, second.PID, err)
	}

	kv, err := v.kit()
	ok(t, err)
	defer kv.Forget()
	if _, err := kv.UnlockVerifiedBytes(pass()); err != nil {
		t.Fatal(err)
	}
	key, err := kv.Identity()
	ok(t, err)
	config, err := v.processConfig(key, ServeOptions{Version: testVersion, Keys: release.TrustedKeys()})
	ok(t, err)
	// The hook runs at the end of the server and has the vault as a handler has it.
	var held []byte
	reload := config.Handlers[opReload]
	config.OnLock = func(h *vaultproc.Held, _ vaultproc.LockEvent) error {
		if _, err := reload(ctx, h, json.RawMessage(nil)); err != nil {
			return err
		}
		held = slices.Clone(h.Document())
		return nil
	}
	config.Endpoint.SocketBase += "-t"
	server, err := vaultproc.NewServer(config, vaultproc.State{Identity: key, Document: []byte(`{"schema":1}`)}, false)
	ok(t, err)
	listener, err := config.Endpoint.Listen()
	ok(t, err)
	_ = server.Close()
	ok(t, server.Serve(listener))
	doc, err := decodeDocument(held)
	if err != nil || len(doc.Entries) != 2 || string(doc.Entries[1].Value) != string(secret("shop")) {
		t.Fatalf("the process does not hold the stored document: %v", err)
	}
}

func TestLockAfter(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, false)
	for _, d := range []time.Duration{0, -time.Hour, time.Second, 2 * MaxLockAfter} {
		wantIs(t, v.SetLockAfter(ctx, pass(), d), core.ErrInvalid)
	}
	ok(t, v.SetLockAfter(ctx, pass(), time.Hour))
	st := wantState(t, v, StateUnlocked)
	if st.LockAfter != time.Hour || time.Until(st.LocksAt) > time.Hour {
		t.Fatalf("status %+v", st)
	}
	endProcess(t, v)
	ok(t, v.SetLockAfter(ctx, pass(), 2*time.Hour))
	wantState(t, v, StateLocked)
}

// A process that holds another key, as after the vault was deleted by hand, does not stand in the way of a new vault.
func TestCreateEndsTheProcessOfADeletedVault(t *testing.T) {
	v := newVault(t)
	create(t, v, true)
	ok(t, os.RemoveAll(v.Dir()))
	wantState(t, v, StateAbsent)
	create(t, v, false)
	wantState(t, v, StateUnlocked)
	if v.hasMachineKey() {
		t.Fatal("the machine key of the deleted vault is still there")
	}
}

func TestTheVaultProcessGetsNothingElseOfTheEnvironment(t *testing.T) {
	v := newVault(t)
	t.Setenv("SOME_TEST_TOKEN", "not-a-real-value")
	for _, kv := range v.processEnv() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains([]string{core.DataDirEnv, "XDG_RUNTIME_DIR", "TMPDIR", "HOME", "USERPROFILE", "SYSTEMROOT"}, name) {
			t.Errorf("the vault process gets %s", name)
		}
	}
}

// Serve tells a start by hand by the first descriptors of its process. Those of a test may be anything, so the command
// runs in a process of its own with files there.
func TestServeByHandDoesNothing(t *testing.T) {
	v := newVault(t)
	cmd := exec.CommandContext(testContext(t), os.Args[0], serveArgs(false)...)
	cmd.Env = append(os.Environ(), core.DataDirEnv+"="+v.data)
	if runtime.GOOS != "windows" {
		file, err := os.Open(os.Args[0])
		ok(t, err)
		defer file.Close()
		cmd.ExtraFiles = []*os.File{file, file, file}
	}
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 || !strings.Contains(string(out), vaultproc.ErrNotStarted.Error()) {
		t.Fatalf("%v: %s", err, out)
	}
	wantState(t, v, StateAbsent)
}

func TestAnUpdateToAnOlderReleaseLocks(t *testing.T) {
	v := newVault(t)
	ctx := testContext(t)
	create(t, v, true)
	u := v.NewUpdate()
	ok(t, u.BeforeReplace(ctx, selfupdate.ReleaseFiles{Rollback: true}))
	if out, err := u.Finish(); out != UpdateLocked || err != nil {
		t.Fatal(out, err)
	}
	wantState(t, v, StateLocked)
}

// A release that does not verify never gets the vault. A vault kept unlocked opens again with the machine key, as it
// does on Windows after every update.
func TestAnUpdateWithoutAHandover(t *testing.T) {
	for _, c := range []struct {
		keep bool
		want UpdateOutcome
		then State
	}{{false, UpdateLocked, StateLocked}, {true, UpdateReopens, StateUnlocked}} {
		t.Run(string(c.want), func(t *testing.T) {
			v := newVault(t)
			ctx := testContext(t)
			create(t, v, c.keep)
			u := v.NewUpdate()
			ok(t, u.BeforeReplace(ctx, selfupdate.ReleaseFiles{}))
			if out, err := u.Finish(); out != c.want {
				t.Fatal(out, err)
			}
			wantState(t, v, c.then)
		})
	}
}

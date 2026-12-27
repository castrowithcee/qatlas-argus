package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// farHost runs a service with the project "shop" on a data directory of its own and registers it as host "ci" of the
// data directory the commands use from then on. It returns the function that turns the host off.
func farHost(t *testing.T, recipes ...string) (off func()) {
	t.Helper()
	dir := makeProject(t)
	// The service reads the Makefile at every start, so recipes added now are there.
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte(testMakefile+strings.Join(recipes, "")), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", shortDir(t))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = service.Serve(ctx, "test", io.Discard, nil, nil) }()
	off = func() { cancel(); <-done }
	t.Cleanup(off)
	sock, err := protocol.SocketPath()
	if err != nil {
		t.Fatal(err)
	}
	testwait.Until(t, 10*time.Second, "the service to listen", func() bool {
		c, err := net.Dial("unix", sock)
		if err == nil {
			_ = c.Close()
		}
		return err == nil
	})
	t.Setenv(core.DataDirEnv, filepath.Join(t.TempDir(), "near"))
	if code, _, errOut := run(t, "host", "add", "ci", sock); code != 0 {
		t.Fatalf("host add: %s", errOut)
	}
	return off
}

func history(t *testing.T, args ...string) []map[string]any {
	t.Helper()
	code, out, errOut := run(t, append([]string{"--output", "json", "test", "history"}, args...)...)
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); err != nil || code != 0 {
		t.Fatalf("history: %d, %q, %q", code, out, errOut)
	}
	return list
}

func TestRunOnAHostStaysHereWhenTheHostIsOff(t *testing.T) {
	off := farHost(t)
	id, sent := redOnHost(t)
	off()
	list := history(t, "shop")
	if len(list) != 1 || list[0]["id"] != id || list[0]["host"] != "ci" || list[0]["state"] != "failed" || list[0]["log"] == sent["log"] {
		t.Fatalf("history %v", list)
	}
	if code, out, _ := run(t, "test", "log", id); code != 0 || !strings.Contains(out, "broken") {
		t.Fatalf("log: %d, %q", code, out)
	}
	code, out, _ := run(t, "--output", "json", "test", "result", id)
	if r := decodeRun(t, out); code != 0 || r["host"] != "ci" || r["host_run"] != sent["id"] || r["state"] != "failed" {
		t.Fatalf("result: %d, %q", code, out)
	}
}

// redOnHost runs the recipe "red" on the host and returns its ID here and what the command printed.
func redOnHost(t *testing.T) (string, map[string]any) {
	t.Helper()
	code, out, errOut := run(t, "--host", "ci", "--output", "json", "test", "run", "shop", "red", "--", "V=a b")
	sent := decodeRun(t, out)
	id, _ := sent["local_id"].(string)
	if code != 2 || sent["host"] != "ci" || id == "" || id == sent["id"] || !strings.Contains(errOut, "as run "+id) {
		t.Fatalf("run: %d, %q, %q", code, out, errOut)
	}
	return id, sent
}

func TestEndedRunOnAHostInTheViews(t *testing.T) {
	farHost(t)
	id, _ := redOnHost(t)
	if _, out, _ := run(t, "test", "history"); !strings.Contains(out, "HOST") {
		t.Fatalf("history as text: %q", out)
	}
	if code, out, _ := run(t, "--output", "json", "overview"); code != 0 || !strings.Contains(out, `"section":"failed","id":"`+id) || !strings.Contains(out, `"host":"ci"`) {
		t.Fatalf("overview: %d, %q", code, out)
	}
	if code, _, errOut := run(t, "test", "cancel", id); code == 0 || !strings.Contains(errOut, "already ended") {
		t.Fatalf("cancel: %d, %q", code, errOut)
	}
}

func TestCancelWithTheIDOfThisMachine(t *testing.T) {
	farHost(t)
	done := make(chan int, 1)
	go func() { done <- Run([]string{"--host", "ci", "test", "run", "shop", "slow"}, io.Discard, io.Discard) }()
	var id string
	testwait.Until(t, 20*time.Second, "the run to show as running", func() bool {
		_, out, _ := run(t, "--output", "json", "test", "status")
		var list []map[string]any
		if json.Unmarshal([]byte(out), &list) != nil || len(list) != 1 || list[0]["host"] != "ci" || list[0]["state"] != "running" {
			return false
		}
		id, _ = list[0]["id"].(string)
		return true
	})
	code, out, errOut := run(t, "--output", "json", "test", "cancel", id)
	if code != 0 || decodeRun(t, out)["state"] != "cancelled" || decodeRun(t, out)["id"] != id {
		t.Fatalf("cancel: %d, %q, %q", code, out, errOut)
	}
	if code := waitExit(t, done); code != exitCancelled {
		t.Fatalf("the run exited %d", code)
	}
	if list := history(t); len(list) != 1 || list[0]["state"] != "cancelled" {
		t.Fatalf("history %v", list)
	}
}

// TestResultIsFetchedAfterTheClientEnded ends the connection of a client while the run goes on.
func TestResultIsFetchedAfterTheClientEnded(t *testing.T) {
	farHost(t)
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h, err := s.FindHost(context.Background(), "ci")
	if err != nil {
		t.Fatal(err)
	}
	ctx, end := context.WithCancel(context.Background())
	got, err := client.RunOnHost(ctx, s, h, runs.Request{Project: "shop", Recipe: "slow"}, func(m protocol.Message, _ runs.Run) {
		if m.Type == protocol.TypeStarted {
			end()
		}
	})
	if !errors.Is(err, context.Canceled) || got.Local.State != runs.Pending {
		t.Fatalf("%+v, %v", got, err)
	}
	if list := history(t); len(list) != 1 || list[0]["state"] != "pending" {
		t.Fatalf("history %v", list)
	}
	if code, out, errOut := run(t, "--output", "json", "test", "result", got.Local.ID); code != 0 || decodeRun(t, out)["state"] != "pending" || !strings.Contains(errOut, "has not ended") {
		t.Fatalf("result of a run that goes on: %d, %q, %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "--host", "ci", "test", "cancel", got.Local.HostRun); code != 0 {
		t.Fatalf("cancel: %q", errOut)
	}
	testwait.Until(t, 20*time.Second, "a later command to fetch the result", func() bool {
		run(t, "host", "list")
		list := history(t)
		return len(list) == 1 && list[0]["state"] == "cancelled"
	})
	if _, err := os.Stat(got.Local.Log); err != nil {
		t.Fatal(err)
	}
}

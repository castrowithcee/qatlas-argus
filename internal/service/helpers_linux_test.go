package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

const makefile = "green:\n\t@echo all good\n\nslow:\n\t@sleep 60\n\n" +
	"brief:\n\t@sleep 1\n\n" +
	"tick:\n\t@while true; do echo tick; sleep 0.1; done\n"

// setup gives the test a data directory with the project "shop" and a runtime directory, and only one run a
// time; it skips the test without make and sleep.
func setup(t *testing.T) *core.Store {
	t.Helper()
	for _, tool := range []string{"make", "sleep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	t.Setenv(core.DataDirEnv, filepath.Join(t.TempDir(), "data"))
	// Short, as a socket path has at most 107 bytes and the directory of t.TempDir may be longer.
	rt, err := os.MkdirTemp("", "qargus")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(rt) })
	t.Setenv("XDG_RUNTIME_DIR", rt)
	dir := filepath.Join(t.TempDir(), "shop")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte(makefile), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if _, err := s.AddProject(context.Background(), dir, "shop"); err != nil {
		t.Fatal(err)
	}
	if _, err := runs.SetBudget(context.Background(), s, map[string]string{runs.SettingRuns: "1"}); err != nil {
		t.Fatal(err)
	}
	return s
}

// serve starts the service and returns the function that stops it and returns what Serve returned; the test
// stops it at its end at the latest.
func serve(t *testing.T) func() error {
	t.Helper()
	stop, _ := serveUntil(t, nil)
	return stop
}

// serveUntil is serve with the channel that asks for a restart; the second result gets what Serve returned.
func serveUntil(t *testing.T, restart <-chan os.Signal) (func() error, <-chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done, ended := make(chan error, 1), make(chan error, 1)
	go func() {
		err := service.Serve(ctx, "test", io.Discard, restart, nil)
		done <- err
		ended <- err
	}()
	path, err := protocol.SocketPath()
	if err != nil {
		t.Fatal(err)
	}
	testwait.Until(t, 10*time.Second, "the service to listen", func() bool {
		select {
		case err := <-done:
			t.Fatalf("the service ended: %v", err)
		default:
		}
		c, err := net.Dial("unix", path)
		if err == nil {
			_ = c.Close()
		}
		return err == nil
	})
	var once sync.Once
	var serveErr error
	stop := func() error {
		once.Do(func() {
			cancel()
			serveErr = receive(t, done, "the service to stop")
		})
		return serveErr
	}
	t.Cleanup(func() { _ = stop() })
	return stop, ended
}

func dial(t *testing.T) *client.Client {
	t.Helper()
	c, err := client.Dial(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func receive[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testwait.Scaled(30 * time.Second)):
		t.Fatalf("waited for %s", what)
	}
	panic("unreachable")
}

// ended is what a test.run in its own goroutine returned, with the messages before the end.
type ended struct {
	run    json.RawMessage
	events []protocol.Message
	err    error
}

// runAsync starts the recipe through c and sends the run to started once it starts and to queued if it queues.
func runAsync(c *client.Client, recipe string, started, queued chan<- string) <-chan ended {
	out := make(chan ended, 1)
	go func() {
		var events []protocol.Message
		raw, err := c.Run(context.Background(), runs.Request{Project: "shop", Recipe: recipe}, func(m protocol.Message) {
			events = append(events, m)
			switch {
			case m.Type == protocol.TypeStarted && started != nil:
				started <- field(m.Run, "id")
			case m.Type == protocol.TypeQueued && queued != nil:
				queued <- field(m.Run, "id")
			}
		})
		out <- ended{raw, events, err}
	}()
	return out
}

func field(raw json.RawMessage, name string) string {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	s, _ := m[name].(string)
	return s
}

func decode(t *testing.T, raw []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%q: %v", raw, err)
	}
	return v
}

// cliJSON is the JSON the command line prints for r.
func cliJSON(t *testing.T, r output.Result) any {
	t.Helper()
	var b bytes.Buffer
	if err := output.Encode(&b, output.FormatJSON, r); err != nil {
		t.Fatal(err)
	}
	return decode(t, b.Bytes())
}

// summary is the run as `qargus test run --output json` prints it at its end.
func summary(t *testing.T, s *core.Store, id string) any {
	t.Helper()
	ctx := context.Background()
	r, err := runs.Get(ctx, s, id)
	if err != nil {
		t.Fatal(err)
	}
	res, err := runs.Result(ctx, s, id)
	if err != nil {
		t.Fatal(err)
	}
	return cliJSON(t, runs.Summary(r, res, runs.FileList{}, time.Now(), false))
}

//go:build linux

package tui

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// hostFake is an invented service on a socket of the test: it answers the commands the source sends and notes
// them. A run it starts ends only when hold is closed.
type hostFake struct {
	path string
	hold chan struct{}
	// files are what an ended run left on the fake; it ends none before release is closed, if set.
	files   map[string]string
	release chan struct{}

	mu       sync.Mutex
	commands []string
}

func (f *hostFake) saw(command string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.commands {
		if c == command {
			return true
		}
	}
	return false
}

const (
	runningID = "aaaaaaaaaaaa"
	queuedID  = "bbbbbbbbbbbb"
	// endedRun is the answer to a run that has ended on the fake.
	endedRun   = `{"id":"` + runningID + `","project":"shop","recipe":"check","state":"passed","exit_code":0,"passed":2,"started":"2026-01-02T03:04:05Z","ended":"2026-01-02T03:05:05Z"}`
	fakeRun    = `{"id":"` + runningID + `","project":"shop","recipe":"check","runner":"just","state":"running","started":"2026-01-02T03:04:05Z","log":"/x/r1.log"}`
	fakeQueued = `{"position":1,"id":"` + queuedID + `","project":"blog","recipe":"build","state":"queued","since":"2026-01-02T03:04:06Z"}`
)

func startHostFake(t *testing.T) *hostFake {
	t.Helper()
	dir, err := os.MkdirTemp("", "qh")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	f := &hostFake{path: filepath.Join(dir, "s"), hold: make(chan struct{})}
	l, err := net.Listen("unix", f.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go f.serve(c)
		}
	}()
	return f
}

func (f *hostFake) serve(c net.Conn) {
	defer c.Close()
	in := bufio.NewScanner(c)
	say := func(format string, args ...any) { _, _ = c.Write([]byte(sprintLine(format, args...))) }
	for in.Scan() {
		var req protocol.Request
		if json.Unmarshal(in.Bytes(), &req) != nil {
			return
		}
		f.mu.Lock()
		f.commands = append(f.commands, req.Command)
		f.mu.Unlock()
		switch req.Command {
		case protocol.CmdHello:
			say(`{"type":"hello","min":1,"max":5,"version":"9.9.9","instance":"0123456789abcdef0123456789abcdef"}`)
		case protocol.CmdFind:
			say(`{"type":"done"}`)
		case protocol.CmdStatus:
			say(`{"type":"runs","runs":[%s]}`, fakeRun)
		case protocol.CmdQueue:
			say(`{"type":"runs","runs":[%s,%s]}`, fakeRun, fakeQueued)
		case protocol.CmdLog:
			say(`{"type":"log","text":"compiling\n"}`)
			say(`{"type":"log","text":"tests pass\n"}`)
			say(`{"type":"done"}`)
		case protocol.CmdCancel:
			say(`{"type":"run","run":%s}`, strings.Replace(endedRun, `"passed","exit_code":0`, `"cancelled"`, 1))
		case protocol.CmdShow:
			say(`{"type":"run","run":%s}`, f.ended())
		case protocol.CmdFiles:
			for name, data := range f.files {
				say(`{"type":"files","files":[{"name":%q,"bytes":%d}]}`, name, len(data))
			}
			say(`{"type":"done"}`)
		case protocol.CmdFetch:
			data := f.files[req.File]
			say(`{"type":"data","data":%q}`, base64.StdEncoding.EncodeToString([]byte(data)))
			if f.release != nil {
				<-f.release
			}
			say(`{"type":"done","size":%d,"sum":"%x"}`, len(data), sha256.Sum256([]byte(data)))
		case protocol.CmdRun:
			say(`{"type":"queued","run":%s}`, strings.Replace(fakeRun, `"running"`, `"queued"`, 1))
			say(`{"type":"started","run":%s}`, fakeRun)
			<-f.hold
			say(`{"type":"ended","run":%s}`, endedRun)
		}
	}
}

// ended is the ended run with what it left in its folder.
func (f *hostFake) ended() string {
	if len(f.files) == 0 {
		return endedRun
	}
	size := 0
	for _, data := range f.files {
		size += len(data)
	}
	return strings.TrimSuffix(endedRun, "}") + fmt.Sprintf(`,"files_count":%d,"files_bytes":%d}`, len(f.files), size)
}

func sprintLine(format string, args ...any) string { return fmt.Sprintf(format, args...) + "\n" }

// read runs the command a source returns and checks that it ends the read.
func read(t *testing.T, s testSource) {
	t.Helper()
	cmd := s.(hostSource).Refresh()
	if cmd == nil {
		t.Fatal("no read started")
	}
	if _, ok := cmd().(sourceReadMsg); !ok {
		t.Fatal("the read did not end with its message")
	}
}

func TestRemoteSourceReadsRunsAndLogsOfAHost(t *testing.T) {
	f := startHostFake(t)
	s := testRemote(t, core.Host{Name: "build1", Address: f.path})
	ctx := context.Background()
	r := runs.Run{ID: runningID}
	if _, err := s.Tail(ctx, r, 10); err != nil {
		t.Fatal(err)
	}
	read(t, s)
	active, err := s.Active(ctx)
	if err != nil || len(active) != 1 || active[0].Recipe != "check" || active[0].State != runs.Running {
		t.Fatalf("active %+v, %v", active, err)
	}
	queue, _ := s.Queue(ctx)
	if pos, err := s.Position(ctx, queuedID); err != nil || pos != 1 || len(queue) != 2 {
		t.Fatalf("position %d, %v, queue %+v", pos, err, queue)
	}
	if lines, _ := s.Tail(ctx, r, 10); len(lines) != 2 || lines[1] != "tests pass" {
		t.Fatalf("log %q", lines)
	}
	if lines, _ := s.Tail(ctx, r, 1); len(lines) != 1 || lines[0] != "tests pass" {
		t.Fatalf("last line %q", lines)
	}
	if got := s.Caps(); got != (sourceCaps{History: true, Results: true}) {
		t.Fatalf("caps %+v", got)
	}
}

func TestRemoteSourceNamesAHostThatDoesNotAnswer(t *testing.T) {
	s := testRemote(t, core.Host{Name: "gone", Address: filepath.Join(t.TempDir(), "none")})
	read(t, s)
	if _, err := s.Active(context.Background()); err == nil {
		t.Fatal("no error for a host that is not there")
	}
}

func TestRemoteRunBelongsToTheHostAndCancelGoesThroughTheProtocol(t *testing.T) {
	f := startHostFake(t)
	s := testRemote(t, core.Host{Name: "build1", Address: f.path})
	h, err := s.Start(context.Background(), runs.Request{Project: "shop", Recipe: "check"})
	if err != nil {
		t.Fatal(err)
	}
	if h.Run().State != runs.Queued {
		t.Fatalf("run %+v", h.Run())
	}
	testwait.Until(t, 10*time.Second, "the run to start on the host", func() bool { return h.Run().State == runs.Running })

	// Leaving the interface closes the connection and cancels nothing.
	h.(detacher).Detach()
	<-h.Done()
	if f.saw(protocol.CmdCancel) {
		t.Fatal("detaching cancelled the run of the host")
	}

	if msg, ok := s.(hostSource).CancelRun(runningID)().(hostActionMsg); !ok || msg.err != nil || !f.saw(protocol.CmdCancel) {
		t.Fatalf("cancel: %+v %v", msg, f.commands)
	}
}

func TestRemoteHandleFollowsTheRunToItsEnd(t *testing.T) {
	f := startHostFake(t)
	close(f.hold)
	s := testRemote(t, core.Host{Name: "build1", Address: f.path})
	h, _ := s.Start(context.Background(), runs.Request{Project: "shop", Recipe: "check"})
	run, err := h.Wait()
	if err != nil || run.State != runs.Passed || *run.ExitCode != 0 {
		t.Fatalf("run %+v, %v", run, err)
	}
}

// testRemote is a source on a host over a store of its own.
func testRemote(t *testing.T, h core.Host) testSource {
	t.Helper()
	m := newStartModel(t)
	return m.connect(h)
}

// onFake registers the fake as the host build1 of a model and starts a run there, which it leaves going.
func onFake(t *testing.T) (*model, *hostFake, core.Host, runs.Run) {
	t.Helper()
	f, m := startHostFake(t), newStartModel(t)
	h, err := m.store.AddHost(context.Background(), "build1", f.path)
	if err != nil {
		t.Fatal(err)
	}
	run, err := m.connect(h).Start(context.Background(), runs.Request{Project: "shop", Recipe: "check"})
	if err != nil {
		t.Fatal(err)
	}
	testwait.Until(t, 10*time.Second, "the run to start on the host", func() bool {
		list, err := runs.FollowedOnHosts(context.Background(), m.store)
		return err == nil && len(list) == 1 && list[0].State == runs.Running
	})
	run.(detacher).Detach()
	<-run.Done()
	list, err := runs.History(context.Background(), m.store, runs.Filter{})
	if err != nil || len(list) != 1 || list[0].Host != "build1" || list[0].State != runs.Pending {
		t.Fatalf("history %+v, %v", list, err)
	}
	return m, f, h, list[0]
}

func TestRunStartedOnAHostIsKeptAndCaughtUp(t *testing.T) {
	m, _, h, r := onFake(t)
	settle(m, m.startCatchUp(h))
	ctx := context.Background()
	s := m.connect(h)
	past, err := s.History(ctx, 10)
	if err != nil || len(past) != 1 || past[0].ID != r.ID || past[0].State != runs.Passed {
		t.Fatalf("history of the host %+v, %v", past, err)
	}
	if res, err := s.Result(ctx, r.ID); err != nil || res == nil || res.Passed != 2 {
		t.Fatalf("result %+v, %v", res, err)
	}
	if lines, err := s.Tail(ctx, past[0], 10); err != nil || !slices.Contains(lines, "tests pass") {
		t.Fatalf("log %q, %v", lines, err)
	}
}

func TestCancelOfAKeptRunGoesToItsHost(t *testing.T) {
	m, f, _, r := onFake(t)
	msg, ok := m.cancelOnHost(r.ID)().(hostActionMsg)
	if !ok || msg.err != nil || !f.saw(protocol.CmdCancel) {
		t.Fatalf("cancel: %+v %v", msg, f.commands)
	}
	if got, err := runs.Get(context.Background(), m.store, r.ID); err != nil || got.State != runs.Cancelled {
		t.Fatalf("run %+v, %v", got, err)
	}
}

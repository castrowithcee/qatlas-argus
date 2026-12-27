package client

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

const (
	oneInstance   = "11111111111111111111111111111111"
	otherInstance = "22222222222222222222222222222222"
	theRun        = "aaaaaaaaaaaa"
)

// host is a service that a test scripts.
type host struct {
	mu       sync.Mutex
	max      int
	instance string
	// breaks ends the connection of a test.run after its first log line.
	breaks bool
	// restarting and refuses change the answers to hello and test.run; silent ends test.run without an answer.
	restarting, silent bool
	// noProject answers project.find with not-found, and mute not at all.
	noProject, mute bool
	refuses         *protocol.Error
	// state is what the host answers for theRun: empty means it does not know the run.
	state string
	log   string
	asked []string
	// files are those of theRun; extra is sent after each, and cut ends the connection within one.
	files map[string]string
	extra string
	cut   bool
}

func (h *host) set(f func()) { h.mu.Lock(); defer h.mu.Unlock(); f() }

func (h *host) commands() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return strings.Join(h.asked, " ")
}

// serve lets the host listen and registers it under name.
func (h *host) serve(t *testing.T, s *core.Store, name string) core.Host {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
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
			go h.answer(c)
		}
	}()
	reg, err := s.AddHost(context.Background(), name, l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func runOf(state string, fields ...string) json.RawMessage {
	files := strings.Join(fields, "")
	return json.RawMessage(fmt.Sprintf(`{"id":%q,"project":"shop","recipe":"check","runner":"make","state":%q,"exit_code":3,"log":"/etc/passwd",
		"started":"2026-01-01T10:00:00Z","ended":"2026-01-01T10:00:02Z","duration_ms":1500,"passed":2,"failed":1,"skipped":0,"format":"junit"%s}`, theRun, state, files))
}

func (h *host) answer(c net.Conn) {
	defer c.Close()
	in, out := bufio.NewScanner(c), json.NewEncoder(c)
	for in.Scan() {
		var req protocol.Request
		_ = json.Unmarshal(in.Bytes(), &req)
		h.mu.Lock()
		send := func(m protocol.Message) { _ = out.Encode(m) }
		var more bool
		if h.serves(req) {
			more = h.fileAnswer(req, send)
		} else {
			more = h.one(req, send)
		}
		h.mu.Unlock()
		if !more {
			return
		}
	}
}

func (h *host) filesFields() string {
	if len(h.files) == 0 {
		return ""
	}
	n := 0
	for _, data := range h.files {
		n += len(data)
	}
	return fmt.Sprintf(`,"files_count":%d,"files_bytes":%d`, len(h.files), n)
}

func (h *host) one(req protocol.Request, send func(protocol.Message)) bool {
	failures := []results.Failure{{Suite: "suite", Name: "broken"}}
	if req.Command != protocol.CmdHello {
		h.asked = append(h.asked, req.Command)
	}
	unknown := req.Run != "" && (req.Run != theRun || h.state == "")
	switch {
	case req.Command == protocol.CmdHello && req.Protocol > h.max:
		send(protocol.Message{Type: protocol.TypeError, Min: 1, Max: h.max, Error: &protocol.Error{Code: protocol.CodeIncompatible}})
		return false
	case req.Command == protocol.CmdHello:
		m := protocol.Message{Type: protocol.TypeHello, Min: 1, Max: h.max, Version: "1", Restarting: h.restarting}
		if h.max >= 5 {
			m.Instance = h.instance
		}
		send(m)
	case unknown:
		send(protocol.Message{Type: protocol.TypeError, Error: &protocol.Error{Code: "not-found", Message: "no run"}})
	case req.Command == protocol.CmdFind:
		h.find(req, send)
	case req.Command == protocol.CmdRun:
		return h.run(send, failures)
	case req.Command == protocol.CmdLog:
		send(protocol.Message{Type: protocol.TypeLog, Text: h.log})
		send(protocol.Message{Type: protocol.TypeDone})
	case req.Command == protocol.CmdShow && h.max >= 5:
		send(protocol.Message{Type: protocol.TypeRun, Run: runOf(h.state), Open: h.state == "running", Failures: failures})
	case req.Command == protocol.CmdCancel:
		h.state = "cancelled"
		send(protocol.Message{Type: protocol.TypeRun, Run: runOf(h.state)})
	default:
		send(protocol.Message{Type: protocol.TypeRuns, Runs: json.RawMessage(`[]`)})
	}
	return true
}

// find answers project.find.
func (h *host) find(req protocol.Request, send func(protocol.Message)) {
	switch {
	case h.mute:
	case h.noProject:
		send(protocol.Message{Type: protocol.TypeError, Error: &protocol.Error{Code: "not-found", Message: core.UnknownProject(req.Project)}})
	default:
		send(protocol.Message{Type: protocol.TypeDone})
	}
}

// run answers test.run.
func (h *host) run(send func(protocol.Message), failures []results.Failure) bool {
	switch {
	case h.silent:
		return false
	case h.refuses != nil:
		send(protocol.Message{Type: protocol.TypeError, Error: h.refuses})
		return true
	}
	send(protocol.Message{Type: protocol.TypeStarted, Run: json.RawMessage(strings.Replace(string(runOf("running")), `"ended":"2026-01-01T10:00:02Z"`, `"ended":null`, 1))})
	send(protocol.Message{Type: protocol.TypeLog, Text: "one\n"})
	if h.breaks {
		return false
	}
	send(protocol.Message{Type: protocol.TypeLog, Text: "two\n"})
	send(protocol.Message{Type: protocol.TypeEnded, Run: runOf("failed", h.filesFields()), Failures: failures})
	return true
}

func openStore(t *testing.T) *core.Store {
	t.Helper()
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

var check = runs.Request{Project: "shop", Recipe: "check"}

// broken starts a run whose connection ends early and returns its entry.
func broken(t *testing.T, s *core.Store, reg core.Host) runs.Run {
	t.Helper()
	got, err := RunOnHost(context.Background(), s, reg, check, nil)
	if err == nil || got.HistoryErr != nil || got.Local.State != runs.Pending || got.Local.Host != reg.Name || got.Local.HostRun != theRun {
		t.Fatalf("%+v, %v", got, err)
	}
	return got.Local
}

func catchUp(t *testing.T, s *core.Store, reg core.Host) {
	t.Helper()
	c, err := DialAddress(context.Background(), reg.Address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.CatchUp(context.Background(), s); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, s *core.Store, id string) (runs.Run, string) {
	t.Helper()
	r, err := runs.Get(context.Background(), s, id)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(r.Log)
	return r, string(b)
}

func wantFetched(t *testing.T, s *core.Store, id string) {
	t.Helper()
	r, log := get(t, s, id)
	res, err := runs.Result(context.Background(), s, id)
	if r.State != runs.Failed || r.ExitCode == nil || *r.ExitCode != 3 || r.Due() || log != "one\ntwo\nthree\n" || err != nil || res == nil ||
		res.Failed != 1 || len(res.Failures) != 1 || res.Failures[0].Name != "broken" {
		t.Fatalf("%+v, log %q, result %+v, %v", r, log, res, err)
	}
}

func TestRunOnHostIsKeptAsItComes(t *testing.T) {
	s := openStore(t)
	reg := (&host{max: 5, instance: oneInstance}).serve(t, s, "ci")
	var seen []string
	got, err := RunOnHost(context.Background(), s, reg, check, func(m protocol.Message, r runs.Run) {
		seen = append(seen, fmt.Sprint(m.Type, " ", r.State))
	})
	if err != nil || got.HistoryErr != nil || field(got.Raw, "id") != theRun || strings.Join(seen, ", ") != "started running, log running, log running" {
		t.Fatalf("%+v, %v, %v", got, seen, err)
	}
	r, log := get(t, s, got.Local.ID)
	res, _ := runs.Result(context.Background(), s, r.ID)
	if r.State != runs.Failed || r.Due() || log != "one\ntwo\n" || res == nil || len(res.Failures) != 1 || r.HostInstance != oneInstance ||
		!strings.HasPrefix(r.Log, s.Dir()) {
		t.Fatalf("%+v, %q, %+v", r, log, res)
	}
}

func field(raw json.RawMessage, name string) any {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	return m[name]
}

func TestNextContactFetchesTheResult(t *testing.T) {
	s, h := openStore(t), &host{max: 5, instance: oneInstance, breaks: true}
	reg := h.serve(t, s, "ci")
	id := broken(t, s, reg).ID
	if asked := h.commands(); asked != "test.run" {
		t.Fatalf("the run asked for itself: %s", asked)
	}
	h.set(func() { h.state = "running" })
	catchUp(t, s, reg)
	if r, log := get(t, s, id); r.State != runs.Pending || log != "one\n" {
		t.Fatalf("a run that goes on: %+v, %q", r, log)
	}
	if _, err := Settle(context.Background(), s, mustGet(t, s, id)); !errors.Is(err, ErrStillOpen) {
		t.Fatalf("a run that goes on: %v", err)
	}
	h.set(func() { h.state, h.log = "failed", "one\ntwo\nthree\n" })
	catchUp(t, s, reg)
	wantFetched(t, s, id)
	before := h.commands()
	catchUp(t, s, reg)
	if h.commands() != before {
		t.Fatalf("asked again: %s", h.commands())
	}
}

func mustGet(t *testing.T, s *core.Store, id string) runs.Run {
	r, _ := get(t, s, id)
	return r
}

func TestNextRunFetchesTheResultOfTheLast(t *testing.T) {
	s, h := openStore(t), &host{max: 5, instance: oneInstance, breaks: true}
	reg := h.serve(t, s, "ci")
	id := broken(t, s, reg).ID
	h.set(func() { h.state, h.log = "failed", "one\ntwo\nthree\n" })
	broken(t, s, reg)
	catchUp(t, s, reg) // for what the grace of a loaded machine left
	wantFetched(t, s, id)
}

func TestManyContactsAtOnceFetchOnce(t *testing.T) {
	s, h := openStore(t), &host{max: 5, instance: oneInstance, breaks: true}
	reg := h.serve(t, s, "ci")
	id := broken(t, s, reg).ID
	h.set(func() { h.state, h.log = "failed", "one\ntwo\nthree\n" })
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() { catchUp(t, s, reg) })
	}
	wg.Wait()
	wantFetched(t, s, id)
}

func TestRunItsHostForgotIsLost(t *testing.T) {
	s, h := openStore(t), &host{max: 5, instance: oneInstance, breaks: true}
	reg := h.serve(t, s, "ci")
	id := broken(t, s, reg).ID
	catchUp(t, s, reg)
	if r, log := get(t, s, id); r.State != runs.Lost || r.Reason != runs.ReasonUnknownOnHost || r.Due() || !strings.HasPrefix(log, "one\nqargus: the host no longer knows") {
		t.Fatalf("%+v, %q", r, log)
	}
}

// TestOnlyTheHostOfTheRunSettlesIt has another host under the name and, after the first is gone, at the address.
func TestOnlyTheHostOfTheRunSettlesIt(t *testing.T) {
	ctx, s, h := context.Background(), openStore(t), &host{max: 5, instance: oneInstance, breaks: true}
	reg := h.serve(t, s, "ci")
	id := broken(t, s, reg).ID
	if _, _, err := s.RemoveHost(ctx, "ci"); err != nil {
		t.Fatal(err)
	}
	if _, err := Settle(ctx, s, mustGet(t, s, id)); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("a removed host: %v", err)
	}
	other := &host{max: 5, instance: otherInstance, state: "passed", log: "foreign\n"}
	reg2 := other.serve(t, s, "ci")
	catchUp(t, s, reg2)
	if _, err := Settle(ctx, s, mustGet(t, s, id)); !errors.Is(err, ErrOtherHost) {
		t.Fatalf("another host of the name: %v", err)
	}
	if _, err := CancelOnHost(ctx, s, mustGet(t, s, id)); !errors.Is(err, ErrOtherHost) {
		t.Fatalf("a cancel on another host: %v", err)
	}
	// The address of the first host now leads to another machine, which has a run of the same ID or none.
	if _, err := s.AddHost(ctx, "first", reg.Address); err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"passed", ""} {
		h.set(func() { h.instance, h.state = otherInstance, state })
		catchUp(t, s, reg)
		if _, err := Settle(ctx, s, mustGet(t, s, id)); !errors.Is(err, ErrOtherHost) {
			t.Fatalf("another host at the address: %v", err)
		}
	}
	if r, log := get(t, s, id); r.State != runs.Pending || log != "one\n" || strings.Contains(other.commands(), "test.") {
		t.Fatalf("%+v, %q, asked %s", r, log, other.commands())
	}
	// The host of the run, under a name of its own at the address of old.
	h.set(func() { h.instance, h.state, h.log = oneInstance, "failed", "one\ntwo\nthree\n" })
	if _, err := Settle(ctx, s, mustGet(t, s, id)); err != nil {
		t.Fatal(err)
	}
	wantFetched(t, s, id)
}

func TestHostWithProtocol2StaysUsable(t *testing.T) {
	ctx, s, h := context.Background(), openStore(t), &host{max: 2, breaks: true}
	reg := h.serve(t, s, "old")
	id := broken(t, s, reg).ID
	h.set(func() { h.breaks, h.state = false, "failed" })
	got, err := RunOnHost(ctx, s, reg, check, nil)
	if err != nil || got.Local.State != runs.Failed || got.Local.Due() {
		t.Fatalf("a whole run: %+v, %v", got, err)
	}
	catchUp(t, s, reg)
	if _, err := Settle(ctx, s, mustGet(t, s, id)); err == nil || !strings.Contains(err.Error(), "protocol") {
		t.Fatalf("%v", err)
	}
	if h.commands() != "test.run test.run" {
		t.Fatalf("asked %s", h.commands())
	}
	// Once the host is updated the run could be one of another machine, so it stays due.
	h.set(func() { h.max, h.instance, h.state = 5, oneInstance, "" })
	catchUp(t, s, reg)
	if r, _ := get(t, s, id); r.State != runs.Pending {
		t.Fatalf("%+v", r)
	}
	h.set(func() { h.max, h.state, h.log = 2, "running", "one\ntwo\n" })
	r, err := CancelOnHost(ctx, s, mustGet(t, s, id))
	if err != nil || r.State != runs.Cancelled {
		t.Fatalf("cancel: %+v, %v", r, err)
	}
	if _, log := get(t, s, id); log != "one\ntwo\n" {
		t.Fatalf("log %q", log)
	}
	if _, err := CancelOnHost(ctx, s, r); !errors.Is(err, runs.ErrNotRunning) {
		t.Fatalf("a second cancel: %v", err)
	}
}

// TestLogBeforeTheRunIsKept is a run whose commit does not merge: its log comes before anything names it.
func TestLogBeforeTheRunIsKept(t *testing.T) {
	s := openStore(t)
	f := &follower{ctx: context.Background(), s: s, req: check, target: runs.HostTarget{Name: "ci", Instance: oneInstance}}
	f.take(protocol.Message{Type: protocol.TypeLog, Text: "conflict\n"})
	f.end(protocol.Message{Type: protocol.TypeEnded, Run: runOf("failed")})
	if r, log := get(t, s, f.local().ID); f.err != nil || r.State != runs.Failed || log != "conflict\n" || r.Due() {
		t.Fatalf("%+v, %q, %v", r, log, f.err)
	}
}

func TestHistoryThatCannotBeWrittenDoesNotFailTheRun(t *testing.T) {
	s := openStore(t)
	reg := (&host{max: 5, instance: oneInstance}).serve(t, s, "ci")
	if err := os.WriteFile(filepath.Join(s.Dir(), "logs"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := RunOnHost(context.Background(), s, reg, check, nil)
	if err != nil || got.HistoryErr == nil || got.Local.ID != "" || field(got.Raw, "state") != "failed" {
		t.Fatalf("%+v, %v", got, err)
	}
}

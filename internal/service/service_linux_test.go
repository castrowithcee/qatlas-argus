package service_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"reflect"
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

func TestRunQueuesStartsLogsAndEnds(t *testing.T) {
	s := setup(t)
	serve(t)
	ctx := context.Background()
	slowStarted := make(chan string, 1)
	slowEnded := runAsync(dial(t), "slow", slowStarted, nil)
	slow := receive(t, slowStarted, "the slow run to start")
	greenQueued := make(chan string, 1)
	greenEnded := runAsync(dial(t), "green", nil, greenQueued)
	green := receive(t, greenQueued, "the green run to queue")

	c := dial(t)
	cancelled, err := c.Cancel(ctx, slow)
	if err != nil || field(cancelled, "state") != "cancelled" || !reflect.DeepEqual(decode(t, cancelled), summary(t, s, slow)) {
		t.Fatalf("cancel: %s, err %v", cancelled, err)
	}
	if e := receive(t, slowEnded, "the slow run to end"); e.err != nil || field(e.run, "state") != "cancelled" {
		t.Fatalf("slow run: %s, err %v", e.run, e.err)
	}
	e := receive(t, greenEnded, "the green run to end")
	if e.err != nil || !reflect.DeepEqual(decode(t, e.run), summary(t, s, green)) || field(e.run, "state") != "passed" {
		t.Fatalf("green run: %s, err %v", e.run, e.err)
	}
	checkEvents(t, e.events)
	var log bytes.Buffer
	if err := c.Log(ctx, green, 0, false, &log); err != nil || log.String() != "all good\n" {
		t.Fatalf("log %q, err %v", log.String(), err)
	}
}

// checkEvents checks the messages of the green run before its end: queued first, at position 1.
func checkEvents(t *testing.T, events []protocol.Message) {
	t.Helper()
	var types, text []string
	for _, m := range events {
		types, text = append(types, m.Type), append(text, m.Text)
	}
	if strings.Join(types, ",") != "queued,started,log" || text[2] != "all good\n" ||
		decode(t, events[0].Run).(map[string]any)["position"] != 1.0 || field(events[1].Run, "state") != "running" {
		t.Fatalf("events %v, text %q", types, text)
	}
}

func TestStatusQueueAndLogAsTheCommandLine(t *testing.T) {
	s := setup(t)
	serve(t)
	ctx := context.Background()
	started, queued := make(chan string, 1), make(chan string, 1)
	tickEnded := runAsync(dial(t), "tick", started, nil)
	tick := receive(t, started, "the tick run to start")
	slowEnded := runAsync(dial(t), "slow", nil, queued)
	slow := receive(t, queued, "the slow run to queue")
	c := dial(t)

	checkLists(t, s, c)

	followed := make(chan string, 1)
	follower := dial(t)
	go func() {
		var b bytes.Buffer
		err := follower.Log(ctx, tick, 0, true, &b)
		if err != nil {
			b.WriteString("error: " + err.Error())
		}
		followed <- b.String()
	}()
	for _, id := range []string{slow, tick} {
		if r, err := c.Cancel(ctx, id); err != nil || !reflect.DeepEqual(decode(t, r), summary(t, s, id)) {
			t.Fatalf("cancel %s: %s, err %v", id, r, err)
		}
	}
	receive(t, tickEnded, "the tick run to end")
	receive(t, slowEnded, "the slow run to end")
	got := receive(t, followed, "the follow to end")
	if want := cliLog(t, s, tick, 0); got != want || !strings.HasPrefix(got, "tick\n") {
		t.Fatalf("followed %q, want %q", got, want)
	}
	for _, tail := range []int{0, 2} {
		var log bytes.Buffer
		if err := c.Log(ctx, tick, tail, false, &log); err != nil || log.String() != cliLog(t, s, tick, tail) {
			t.Fatalf("tail %d: %q, err %v", tail, log.String(), err)
		}
	}
	if err := c.Log(ctx, "nope", 0, false, io.Discard); !isCode(err, "not-found") {
		t.Fatalf("unknown run: %v", err)
	}
}

// checkLists compares test.status and test.queue with the lists of the command line, while one run runs and
// one waits; the duration of a running run grows between the two.
func checkLists(t *testing.T, s *core.Store, c *client.Client) {
	t.Helper()
	ctx := context.Background()
	status, err := c.Status(ctx)
	active, aerr := runs.Active(ctx, s)
	if err != nil || aerr != nil || !reflect.DeepEqual(withoutDuration(decode(t, status)), withoutDuration(cliJSON(t, runs.List(active, time.Now(), false)))) {
		t.Fatalf("status %s, err %v %v", status, err, aerr)
	}
	queue, err := c.Queue(ctx)
	list, qerr := runs.Queue(ctx, s)
	if err != nil || qerr != nil || len(list) != 2 || !reflect.DeepEqual(decode(t, queue), cliJSON(t, runs.QueueList(list, false))) {
		t.Fatalf("queue %s, err %v %v", queue, err, qerr)
	}
}

// cliLog is the log as the command line prints it with --tail.
func cliLog(t *testing.T, s *core.Store, id string, tail int) string {
	t.Helper()
	var b bytes.Buffer
	if err := runs.WriteLog(context.Background(), s, id, tail, false, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func withoutDuration(v any) any {
	for _, row := range v.([]any) {
		delete(row.(map[string]any), "duration_ms")
	}
	return v
}

func isCode(err error, code string) bool {
	var e *protocol.Error
	return errors.As(err, &e) && e.Code == code && e.NextStep != ""
}

// wire is a connection that speaks the protocol by hand.
type wire struct {
	t    *testing.T
	conn net.Conn
	in   *bufio.Reader
}

func connect(t *testing.T) *wire {
	t.Helper()
	path, err := protocol.SocketPath()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	_ = conn.SetDeadline(time.Now().Add(testwait.Scaled(20 * time.Second)))
	return &wire{t, conn, bufio.NewReader(conn)}
}

// ask sends the line and returns the answer.
func (w *wire) ask(line string) protocol.Message {
	w.t.Helper()
	if _, err := io.WriteString(w.conn, line+"\n"); err != nil {
		w.t.Fatal(err)
	}
	b, err := w.in.ReadBytes('\n')
	if err != nil {
		w.t.Fatalf("answer to %.40q: %v", line, err)
	}
	var m protocol.Message
	if err := json.Unmarshal(b, &m); err != nil {
		w.t.Fatal(err)
	}
	return m
}

// closed reports whether the service closed the connection; Linux may report that as a reset when the service
// left a part of a long line unread.
func (w *wire) closed() bool {
	_, err := w.in.ReadByte()
	return err != nil && !os.IsTimeout(err)
}

func refused(m protocol.Message, code, text string) bool {
	return m.Type == protocol.TypeError && m.Error != nil && m.Error.Code == code &&
		strings.Contains(m.Error.Message, text) && m.Error.NextStep != ""
}

func TestHandshakeAndRefusals(t *testing.T) {
	setup(t)
	serve(t)
	w := connect(t)
	if m := w.ask(`{"command":"hello","protocol":5}`); !refused(m, "incompatible", "protocol 1 to 4") ||
		m.Min != 1 || m.Max != 4 || m.Version != "test" || !w.closed() {
		t.Fatalf("newer client: %+v", m)
	}
	w = connect(t)
	if m := w.ask(`{"command":"test.status"}`); !refused(m, "invalid-request", "first request") || !w.closed() {
		t.Fatalf("no handshake: %+v", m)
	}
	w = connect(t)
	if m := w.ask(`{"command":"hello","protocol":1}`); m.Type != protocol.TypeHello || m.Min != 1 || m.Max != 4 || m.Version != "test" {
		t.Fatalf("hello: %+v", m)
	}
	checkRefusals(t, w)
	if m := w.ask(strings.Repeat("x", protocol.MaxRequest)); !refused(m, "invalid-request", "longer than") || !w.closed() {
		t.Fatalf("long line: %+v", m)
	}
}

// checkRefusals sends requests the service must refuse after the handshake, and then one it answers.
func checkRefusals(t *testing.T, w *wire) {
	t.Helper()
	for line, text := range map[string]string{
		`{"command":"test.deploy"}`:                                          "unknown command",
		`{"command":"test.status","run":"x"}`:                                `unknown field "run"`,
		`{"command":"test.run","project":"shop","recipe":"green","env":"x"}`: `unknown field "env"`,
		`{"command":"test.run","Project":"shop","recipe":"green"}`:           `unknown field "Project"`,
		`{"command":"test.log","run":"x","tail":-1}`:                         "not negative",
		`{"command":"test.run","project":"shop","recipe":"deploy"}`:          "no recipe",
		`not json`: "JSON object",
	} {
		code := "invalid-request"
		if text == "no recipe" {
			code = "not-found"
		}
		if m := w.ask(line); !refused(m, code, text) {
			t.Errorf("%s: %+v", line, m.Error)
		}
	}
	if m := w.ask(`{"command":"test.status"}`); m.Type != protocol.TypeRuns || string(m.Runs) != "[]" {
		t.Fatalf("status after refusals: %+v", m)
	}
}

func TestSocketIsPrivateAndOneServiceRuns(t *testing.T) {
	setup(t)
	serve(t)
	dir, err := protocol.Dir()
	if err != nil {
		t.Fatal(err)
	}
	path, err := protocol.SocketPath()
	if err != nil {
		t.Fatal(err)
	}
	d, derr := os.Stat(dir)
	f, ferr := os.Lstat(path)
	if derr != nil || ferr != nil || d.Mode().Perm() != 0o700 || f.Mode()&fs.ModeSocket == 0 || f.Mode().Perm() != 0o600 {
		t.Fatalf("directory %v %v, socket %v %v", d.Mode(), derr, f.Mode(), ferr)
	}
	if err := service.Serve(context.Background(), "test", io.Discard, nil, nil); !errors.Is(err, service.ErrRunning) {
		t.Fatalf("second service: %v", err)
	}
}

func TestRunOutlivesItsClientAndEndsWhenTheServiceStops(t *testing.T) {
	s := setup(t)
	stop := serve(t)
	ctx := context.Background()
	started, queued := make(chan string, 1), make(chan string, 1)
	c := dial(t)
	runAsync(c, "tick", started, nil)
	tick := receive(t, started, "the tick run to start")
	_ = c.Close()
	r, err := runs.Get(ctx, s, tick)
	if err != nil {
		t.Fatal(err)
	}
	// The service keeps sending ticks to the gone client, so it has noticed by the time a few more are logged.
	lines := func() int { b, _ := os.ReadFile(r.Log); return bytes.Count(b, []byte("\n")) }
	from := lines()
	testwait.Until(t, 10*time.Second, "the run to log on without its client", func() bool { return lines() >= from+5 })
	if r, err := runs.Get(ctx, s, tick); err != nil || r.State != runs.Running {
		t.Fatalf("run without its client: %+v, err %v", r, err)
	}
	waiting := runAsync(dial(t), "green", nil, queued)
	green := receive(t, queued, "the green run to queue")

	if err := stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	for _, id := range []string{tick, green} {
		if r, err := runs.Get(ctx, s, id); err != nil || r.State != runs.Cancelled || r.Reason != runs.ReasonServiceStopped {
			t.Fatalf("run %s after the stop: %+v, err %v", id, r, err)
		}
	}
	if e := receive(t, waiting, "the end of the waiting run"); e.err != nil || field(e.run, "reason") != runs.ReasonServiceStopped {
		t.Fatalf("waiting client: %s, err %v", e.run, e.err)
	}
	if _, err := client.Dial(ctx); err == nil {
		t.Fatal("a stopped service took a connection")
	}
}

// TestServiceStartCleansUpARunItsPredecessorLost has a run that stands as running although its owner is gone, as
// after a crash of the service: starting the service marks it lost and cleans up after it once.
func TestServiceStartCleansUpARunItsPredecessorLost(t *testing.T) {
	s := setup(t)
	ctx := context.Background()
	ps, err := s.Projects(ctx)
	if err != nil || len(ps) != 1 {
		t.Fatalf("projects %v, %v", ps, err)
	}
	p := ps[0]
	mk := filepath.Join(p.Path, "Makefile")
	old, _ := os.ReadFile(mk)
	if err := os.WriteFile(mk, append(old, []byte("\ndown:\n\t@echo $(QARGUS_RUN) >> cleanup.out\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetCleanupRecipe(ctx, "shop", "down"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES ('crashed', ?, 'green', 'make', '2026-01-02T03:04:05Z', 'running', ?)`, p.ID, filepath.Join(t.TempDir(), "x.log")); err != nil {
		t.Fatal(err)
	}
	stop := serve(t)
	out := filepath.Join(p.Path, "cleanup.out")
	testwait.Until(t, 10*time.Second, "the cleanup of the lost run", func() bool { _, err := os.Stat(out); return err == nil })
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); strings.TrimSpace(string(b)) != "crashed" {
		t.Fatalf("cleanup.out %q", b)
	}
}

package cli

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// hostSetup gives the project "shop", starts the service on a socket of the test and registers it as host "ci".
func hostSetup(t *testing.T) {
	t.Helper()
	makeProject(t)
	serveHost(t)
}

// serveHost starts the service on a socket of the test and registers it as host "ci".
func serveHost(t *testing.T) {
	t.Helper()
	rt := shortDir(t)
	t.Setenv("XDG_RUNTIME_DIR", rt)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- service.Serve(ctx, "test", io.Discard, nil, nil) }()
	t.Cleanup(func() { cancel(); <-done })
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
	if code, _, errOut := run(t, "host", "add", "ci", sock); code != 0 {
		t.Fatalf("host add: %s", errOut)
	}
}

var (
	volatileJSON = regexp.MustCompile(`"(id|started|ended|duration_ms|log|since)":("[^"]*"|[0-9]+)`)
	// hostFields are where a run was started; they tell a run on a host from one of this machine.
	hostFields = regexp.MustCompile(`(?im)[,;|]?"?\b(host|host_run|local_id)\b"?[ :=]+("[^"]*"|\w+)`)
	digits     = regexp.MustCompile(`"[0-9a-f]{12}"|[0-9a-f]{12}|[0-9]+|\s+`)
)

// mask drops what differs between two runs of the same recipe: ids, times, durations and log paths. Other
// formats lose all numbers and the width of the columns, JSON keeps the exit code. The fields of the host go too.
func mask(format, out string) string {
	out = hostFields.ReplaceAllString(out, "")
	if format == "json" {
		return volatileJSON.ReplaceAllString(out, "$1")
	}
	return digits.ReplaceAllString(out, " ")
}

// TestMaskHidesQuotedIDs uses ids that look like a number, which toon puts in quotes.
func TestMaskHidesQuotedIDs(t *testing.T) {
	want := mask("toon", "id: 2238a4b39f3c\nstate: passed")
	for _, id := range []string{`"8883039e6626"`, `"123456789012"`} {
		if got := mask("toon", "id: "+id+"\nstate: passed"); got != want {
			t.Errorf("id %s: got %q, want %q", id, got, want)
		}
	}
}

// same runs the command locally and on the host in all formats and expects the same exit code and, apart from
// what differs per run, the same output.
func same(t *testing.T, args ...string) {
	t.Helper()
	for _, format := range []string{"table", "json", "compact", "toon"} {
		full := append([]string{"--output", format}, args...)
		lc, lo, _ := run(t, full...)
		hc, ho, he := run(t, append([]string{"--host", "ci"}, full...)...)
		if lc != hc || mask(format, lo) != mask(format, ho) {
			t.Fatalf("%s %v: local %d %q, host %d %q (%s)", format, args, lc, lo, hc, ho, he)
		}
	}
}

// slowOnHost starts the slow recipe on the host without a signal handler of the test binary, and returns its id.
func slowOnHost(t *testing.T) string {
	t.Helper()
	sock, _ := protocol.SocketPath()
	cl, err := client.DialAddress(t.Context(), sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cl.Close() })
	id := make(chan string, 1)
	go func() {
		_, _ = cl.Run(context.Background(), runs.Request{Project: "shop", Recipe: "slow"}, func(m protocol.Message) {
			if m.Type == protocol.TypeStarted {
				var r struct{ ID string }
				_ = json.Unmarshal(m.Run, &r)
				id <- r.ID
			}
		})
	}()
	select {
	case v := <-id:
		return v
	case <-time.After(testwait.Scaled(20 * time.Second)):
		t.Fatal("the slow run did not start")
	}
	return ""
}

func TestHostCommandsMatchLocal(t *testing.T) {
	hostSetup(t)
	same(t, "test", "run", "shop", "green")
	same(t, "test", "run", "shop", "red")
	same(t, "test", "run", "shop", "green", "--", "V=a b")
	same(t, "test", "status")
	same(t, "test", "queue")
	id := slowOnHost(t)
	same(t, "test", "status")
	same(t, "test", "queue")
	if code, out, _ := run(t, "--host", "ci", "--output", "json", "test", "cancel", id); code != 0 || !strings.Contains(out, `"cancelled"`) {
		t.Fatalf("cancel: code %d, out %q", code, out)
	}
	_, out, _ := run(t, "--output", "json", "test", "history", "shop", "--recipe", "green", "--limit", "1")
	var list []struct{ ID string }
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) != 1 {
		t.Fatalf("history %q: %v", out, err)
	}
	for _, args := range [][]string{{"test", "log", list[0].ID}, {"test", "log", "--tail", "1", list[0].ID}} {
		lc, lo, _ := run(t, args...)
		hc, ho, _ := run(t, append([]string{"--host", "ci"}, args...)...)
		if lc != hc || lo != ho || lo != "all good\n" {
			t.Fatalf("%v: local %d %q, host %d %q", args, lc, lo, hc, ho)
		}
	}
	if code, out, _ := run(t, "--host", "ci", "--output", "json", "test", "run", "shop", "green", "--commit", strings.Repeat("a", 40)); code == 0 {
		t.Fatalf("a commit of no remote ran: %q", out)
	}
}

func TestHostTargetRunMatchesLocal(t *testing.T) {
	feature, _ := targetProject(t)
	serveHost(t)
	same(t, "test", "run", "shop", "show", "--commit", feature, "--target", "main")
}

func TestHostRunCancelsOnInterrupt(t *testing.T) {
	hostSetup(t)
	done := make(chan int, 1)
	go func() { done <- Run([]string{"--host", "ci", "test", "run", "shop", "slow"}, io.Discard, io.Discard) }()
	testwait.Until(t, 10*time.Second, "the run to start", func() bool {
		_, out, _ := run(t, "--output", "json", "test", "status")
		return strings.Contains(out, `"slow"`)
	})
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if code := waitExit(t, done); code != exitCancelled {
		t.Fatalf("run exited %d, want %d", code, exitCancelled)
	}
	if _, out, _ := run(t, "--output", "json", "test", "history", "shop"); !strings.Contains(out, `"cancelled"`) {
		t.Fatalf("the run did not end as cancelled: %q", out)
	}
}

func TestHostLogFollowEndsOnInterrupt(t *testing.T) {
	hostSetup(t)
	id := slowOnHost(t)
	done := make(chan int, 1)
	go func() { done <- Run([]string{"--host", "ci", "test", "log", "--follow", id}, io.Discard, io.Discard) }()
	time.Sleep(testwait.Scaled(300 * time.Millisecond))
	self, _ := os.FindProcess(os.Getpid())
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if code := waitExit(t, done); code != 0 {
		t.Fatalf("log exited %d", code)
	}
	if _, out, _ := run(t, "--output", "json", "test", "status"); !strings.Contains(out, id) {
		t.Fatalf("the run ended with the following: %q", out)
	}
	run(t, "--host", "ci", "test", "cancel", id)
}

func TestHostFailures(t *testing.T) {
	makeProject(t)
	shortSock := filepath.Join(shortDir(t), "s.sock")
	fakeService(t, "unix", shortSock, `{"type":"error","error":{"code":"incompatible","message":"no common protocol"}}`)
	run(t, "host", "add", "old", shortSock)
	run(t, "host", "add", "gone", filepath.Join(shortDir(t), "none.sock"))
	for host, want := range map[string][2]string{
		"nope": {"not-found", "qargus host list"},
		"gone": {"unreachable", "Relay client or the SSH tunnel"},
		"old":  {"incompatible", "Update qargus"},
	} {
		for _, args := range [][]string{{"test", "status"}, {"test", "run", "shop", "green"}, {"test", "log", "x"}} {
			code, _, errOut := run(t, append([]string{"--host", host}, args...)...)
			if code == 0 || !strings.Contains(errOut, want[0]) || !strings.Contains(errOut, want[1]) {
				t.Errorf("%s %v: code %d, err %q", host, args, code, errOut)
			}
		}
	}
}

func TestHostIsRefusedByOtherCommands(t *testing.T) {
	makeProject(t)
	for _, args := range [][]string{{"project", "list"}, {"test", "history"}, {"test", "recipes", "shop"}, {"host", "list"}, {"version"}} {
		code, _, errOut := run(t, append([]string{"--host", "ci"}, args...)...)
		if code != 2 || !strings.Contains(errOut, "invalid-request") || !strings.Contains(errOut, "--host") {
			t.Errorf("%v: code %d, err %q", args, code, errOut)
		}
	}
}

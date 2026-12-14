package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/cli"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// fakeService answers the hello of every connection with answer and closes it; it listens on a port or socket
// the system picks.
func fakeService(t *testing.T, network, addr, answer string) string {
	t.Helper()
	l, err := net.Listen(network, addr)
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
			go func() {
				defer c.Close()
				if _, err := bufio.NewReader(c).ReadString('\n'); err == nil {
					_, _ = c.Write([]byte(answer + "\n"))
				}
			}()
		}
	}()
	return l.Addr().String()
}

const helloAnswer = `{"type":"hello","min":1,"max":2,"version":"9.9.9-test"}`

func hostList(t *testing.T) map[string]map[string]string {
	t.Helper()
	code, out, errOut := run(t, "--output", "json", "host", "list")
	var list []map[string]string
	if err := json.Unmarshal([]byte(out), &list); code != 0 || err != nil {
		t.Fatalf("list: code %d, out %q, err %q, %v", code, out, errOut, err)
	}
	byName := map[string]map[string]string{}
	for _, h := range list {
		byName[h["name"]] = h
	}
	return byName
}

// freePort returns a loopback address nobody listens on: a port bound and freed again.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func TestHostAddListRemove(t *testing.T) {
	setup(t)
	tcp := fakeService(t, "tcp", "127.0.0.1:0", helloAnswer)
	if code, out, errOut := run(t, "--output", "json", "host", "add", "ci", tcp); code != 0 || !strings.Contains(out, `"ci"`) {
		t.Fatalf("add: code %d, out %q, err %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "host", "add", "gone", freePort(t)); code != 0 {
		t.Fatalf("add gone: code %d, err %q", code, errOut)
	}
	got := hostList(t)
	if h := got["ci"]; h["status"] != "reachable" || h["version"] != "9.9.9-test" || h["address"] != tcp {
		t.Errorf("ci: %v", h)
	}
	if h := got["gone"]; h["status"] != "unreachable" || h["version"] != "" {
		t.Errorf("gone: %v", h)
	}
	if code, _, errOut := run(t, "host", "remove", "ci"); code != 2 || !strings.Contains(errOut, "--yes") {
		t.Fatalf("remove without answer: code %d, err %q", code, errOut)
	}
	if code, out, _ := run(t, "--output", "json", "host", "remove", "ci", "--yes"); code != 0 || !strings.Contains(out, "ci") {
		t.Fatalf("remove: code %d, out %q", code, out)
	}
	if _, ok := hostList(t)["ci"]; ok {
		t.Error("ci is still listed")
	}
}

func TestHostListShowsAnIncompatibleHostOverASocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix sockets are not used here on Windows")
	}
	setup(t)
	sock := filepath.Join(shortDir(t), "s.sock")
	fakeService(t, "unix", sock, `{"type":"error","error":{"code":"incompatible","message":"no common protocol"}}`)
	if code, _, errOut := run(t, "host", "add", "old", sock); code != 0 {
		t.Fatalf("add: code %d, err %q", code, errOut)
	}
	if h := hostList(t)["old"]; h["status"] != "incompatible" || h["version"] != "" {
		t.Errorf("old: %v", h)
	}
}

func TestHostRefusesWhatIsNotLocal(t *testing.T) {
	setup(t)
	for _, addr := range []string{"192.0.2.1:1234", "example.invalid:80"} {
		code, _, errOut := run(t, "--output", "json", "host", "add", "far", addr)
		if code == 0 || !strings.Contains(errOut, "invalid-request") {
			t.Errorf("%s: code %d, err %q", addr, code, errOut)
		}
	}
	if n := len(hostList(t)); n != 0 {
		t.Errorf("%d hosts were added", n)
	}
}

func TestUnknownHostIsNotFound(t *testing.T) {
	setup(t)
	code, _, errOut := run(t, "--output", "json", "host", "remove", "nope", "--yes")
	if code == 0 || !strings.Contains(errOut, "not-found") {
		t.Fatalf("code %d, err %q", code, errOut)
	}
	var f *cli.Failure
	if !errors.As(hostFailure("nope", core.ErrNotFound), &f) || f.Code != "not-found" {
		t.Fatalf("failure %v", f)
	}
}

func TestHostFailuresHaveANextStep(t *testing.T) {
	unreachable, err := client.DialAddress(t.Context(), filepath.Join(t.TempDir(), "none.sock"))
	if err == nil {
		_ = unreachable.Close()
		t.Fatal("dial of a missing socket succeeded")
	}
	for err, want := range map[error][2]string{
		err: {"unreachable", "Relay client or the SSH tunnel"},
		&protocol.Error{Code: protocol.CodeIncompatible, Message: "x"}: {"incompatible", "Update qargus"},
	} {
		var f *cli.Failure
		if !errors.As(hostFailure("ci", err), &f) || string(f.Code) != want[0] || !strings.Contains(f.NextStep, want[1]) {
			t.Errorf("%v: %#v", err, f)
		}
	}
}

// shortDir is a directory with a path short enough for a Unix socket.
func shortDir(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("", "qargus")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(d) })
	return d
}

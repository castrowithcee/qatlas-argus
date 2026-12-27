package cli

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

func TestTestRunOffloadsToAHost(t *testing.T) {
	dir := pushedProject(t)
	serveHost(t)
	ok(t, "host", "add", "gone", freePort(t))
	ok(t, "offload", "set", "--recipes", "green,red,slow", "--order", "gone,ci")

	code, out, errOut := run(t, "--output", "json", "test", "run", "shop", "green")
	if got := decodeRun(t, out); code != 0 || got["host"] != "ci" || got["commit"] != testgit.Head(t, dir) || got["local_id"] == nil {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	left, to, started := strings.Index(errOut, "host gone left out"), strings.Index(errOut, "starting it on host ci"), strings.Index(errOut, " started, log ")
	if left < 0 || to < left || started < to {
		t.Errorf("order of the messages: %q", errOut)
	}
	if code, out, _ := run(t, "--output", "json", "test", "run", "shop", "red"); code != 2 || decodeRun(t, out)["host"] != "ci" {
		t.Errorf("red: code %d, out %q", code, out)
	}
	if code, out, _ := run(t, "--output", "json", "test", "run", "shop", "green", "--local"); code != 0 || decodeRun(t, out)["host"] != nil {
		t.Errorf("--local: code %d, out %q", code, out)
	}

	done := make(chan int, 1)
	go func() { done <- Run([]string{"test", "run", "shop", "slow"}, io.Discard, io.Discard) }()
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
}

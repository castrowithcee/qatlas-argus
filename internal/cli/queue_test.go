package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

func TestBudgetShowAndSet(t *testing.T) {
	setup(t)
	code, out, errOut := run(t, "--output", "json", "test", "budget", "show")
	r := decodeRun(t, out)
	if code != 0 || r["max_runs"].(float64) < 1 || r["timeout_seconds"] != 900.0 || r["cpu_percent"] != 0.0 || r["changed"] != "" {
		t.Fatalf("show: code %d, out %q, err %q", code, out, errOut)
	}
	code, out, errOut = run(t, "--output", "json", "test", "budget", "set", "--runs", "3", "--timeout", "2m", "--memory", "512")
	r = decodeRun(t, out)
	if code != 0 || r["max_runs"] != 3.0 || r["timeout_seconds"] != 120.0 || r["memory_mb"] != 512.0 || r["changed"] != "runs,memory,timeout" {
		t.Fatalf("set: code %d, out %q, err %q", code, out, errOut)
	}
	if code, out, _ := run(t, "--output", "json", "test", "budget", "set", "--runs", "default"); code != 0 || !strings.Contains(out, `"changed":"memory,timeout"`) {
		t.Fatalf("reset: code %d, out %q", code, out)
	}
	for _, args := range [][]string{{"test", "budget", "set"}, {"test", "budget", "set", "--runs", "0"}, {"test", "budget", "set", "--timeout", "soon"}} {
		if code, _, _ := run(t, args...); code == 0 {
			t.Errorf("%v succeeded", args)
		}
	}
}

func TestQueueShowsWaitingRunWithPosition(t *testing.T) {
	makeProject(t)
	if code, _, errOut := run(t, "test", "budget", "set", "--runs", "1"); code != 0 {
		t.Fatal(errOut)
	}
	first, firstDone := startSlow(t)
	secondDone := make(chan int, 1)
	var secondErr bytes.Buffer
	go func() {
		var out bytes.Buffer
		secondDone <- Run([]string{"test", "run", "shop", "slow"}, &out, &secondErr)
	}()
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	var second string
	testwait.Until(t, 10*time.Second, "the second run to queue", func() bool {
		return s.SQL().QueryRow(`SELECT id FROM runs WHERE state = 'queued'`).Scan(&second) == nil
	})
	code, out, errOut := run(t, "--output", "json", "test", "queue")
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil || code != 0 || len(rows) != 2 ||
		rows[0]["id"] != first || rows[0]["state"] != "running" || rows[0]["position"] != 0.0 ||
		rows[1]["id"] != second || rows[1]["state"] != "queued" || rows[1]["position"] != 1.0 {
		t.Fatalf("queue: code %d, out %q, err %q, %v", code, out, errOut, err)
	}
	endQueued(t, first, firstDone, second, secondDone, &secondErr)
}

// endQueued cancels the waiting run and then the first one, and checks what the waiting run said.
func endQueued(t *testing.T, first string, firstDone <-chan int, second string, secondDone <-chan int, secondErr *bytes.Buffer) {
	t.Helper()
	// Cancelling the waiting run ends it without a process; cancelling the first ends the other command.
	if code, out, _ := run(t, "--output", "json", "test", "cancel", second); code != 0 || !strings.Contains(out, `"state":"cancelled"`) {
		t.Fatalf("cancel waiting run: code %d, out %q", code, out)
	}
	if code := waitExit(t, secondDone); code != exitCancelled {
		t.Fatalf("second exited %d", code)
	}
	if !strings.Contains(secondErr.String(), "queued at position 1") {
		t.Fatalf("second said %q", secondErr.String())
	}
	run(t, "test", "cancel", first)
	waitExit(t, firstDone)
}

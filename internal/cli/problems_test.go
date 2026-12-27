package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestOverviewNamesTheProblemsOfDoctor(t *testing.T) {
	setup(t)
	doctorMachine(t, false)
	got := overviewRowsOf(t)["doctor"]
	if len(got) == 0 || got[0]["id"] != "git" || got[0]["severity"] != "error" || got[0]["subject"] != "git" ||
		got[0]["cause"] == nil || got[0]["next_step"] == nil {
		t.Fatalf("doctor rows: %v", got)
	}
	if code, out, errOut := run(t, "overview"); code != 0 || !strings.Contains(out, "git is not on the search path") {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
}

func TestMigrateNamesProblemsWithoutFailing(t *testing.T) {
	doctorMachine(t, false)
	code, out, errOut := run(t, "--output", "json", "update", "migrate", "v0.1.0")
	if code != 0 || strings.Contains(out, "git") || !strings.Contains(errOut, "Install git") {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
}

func TestMigrateDoesNotWaitForAHangingCheck(t *testing.T) {
	doctorMachine(t, true)
	old := updateCheckLimit
	t.Cleanup(func() { updateCheckLimit = old })
	updateCheckLimit = 100 * time.Millisecond
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	doctorOptions.Host.Free = func(string) (uint64, error) { <-release; return 0, nil }
	code, _, errOut := run(t, "update", "migrate", "v0.1.0")
	if code != 0 || !strings.Contains(errOut, "did not finish in time") {
		t.Fatalf("code %d, err %q", code, errOut)
	}
}

func TestCancelledSelfCheckWritesNothing(t *testing.T) {
	doctorMachine(t, false)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var b bytes.Buffer
	reportProblems(ctx, &b)
	if b.Len() != 0 {
		t.Fatalf("wrote %q", b.String())
	}
}

package service_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// askRestart asks for a restart and waits until the service says that it is on its way.
func askRestart(t *testing.T, restart chan<- os.Signal) {
	t.Helper()
	restart <- syscall.SIGUSR1
	testwait.Until(t, 10*time.Second, "the service to announce the restart", func() bool { return dial(t).Hello.Restarting })
}

func TestRestartWaitsForRunningAndWaitingRuns(t *testing.T) {
	s := setup(t)
	restart := make(chan os.Signal, 1)
	_, over := serveUntil(t, restart)
	ctx := context.Background()
	started, queued := make(chan string, 1), make(chan string, 1)
	running := runAsync(dial(t), "brief", started, nil)
	receive(t, started, "the first run to start")
	waiting := runAsync(dial(t), "green", nil, queued)
	receive(t, queued, "the second run to queue")
	cancelled := runAsync(dial(t), "slow", nil, queued)
	slow := receive(t, queued, "the third run to queue")
	// The update migrates the database while the old service still writes to it.
	if _, err := s.SQL().ExecContext(ctx, `ALTER TABLE runs ADD COLUMN later TEXT NOT NULL DEFAULT ''`); err != nil {
		t.Fatal(err)
	}
	askRestart(t, restart)

	c := dial(t)
	var perr *protocol.Error
	if _, err := c.Run(ctx, runs.Request{Project: "shop", Recipe: "green"}, nil); !errors.As(err, &perr) ||
		!strings.Contains(perr.Message, "restarts after an update") || !strings.Contains(perr.NextStep, "after the restart") {
		t.Fatalf("a new run while the service waits: %v", err)
	}
	if raw, err := c.Queue(ctx); err != nil || !strings.Contains(string(raw), slow) {
		t.Fatalf("queue %s, %v", raw, err)
	}
	if raw, err := c.Cancel(ctx, slow); err != nil || field(raw, "state") != string(runs.Cancelled) {
		t.Fatalf("cancel %s, %v", raw, err)
	}
	for what, ch := range map[string]<-chan ended{"running": running, "waiting": waiting} {
		if e := receive(t, ch, what); e.err != nil || field(e.run, "state") != string(runs.Passed) {
			t.Fatalf("the %s run: %s, %v", what, e.run, e.err)
		}
	}
	receive(t, cancelled, "the cancelled run")
	if err := receive(t, over, "the service to end"); !errors.Is(err, service.ErrRestart) {
		t.Fatalf("the service ended with %v", err)
	}
}

func TestRestartWithoutRunsIsImmediate(t *testing.T) {
	setup(t)
	restart := make(chan os.Signal, 1)
	_, over := serveUntil(t, restart)
	restart <- syscall.SIGUSR1
	if err := receive(t, over, "the service to end"); !errors.Is(err, service.ErrRestart) {
		t.Fatalf("the service ended with %v", err)
	}
}

func TestStopWhileWaitingForTheRestartCancels(t *testing.T) {
	s := setup(t)
	restart := make(chan os.Signal, 1)
	stop, _ := serveUntil(t, restart)
	started := make(chan string, 1)
	runAsync(dial(t), "slow", started, nil)
	id := receive(t, started, "the run to start")
	askRestart(t, restart)
	if err := stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if r, err := runs.Get(context.Background(), s, id); err != nil || r.State != runs.Cancelled || r.Reason != runs.ReasonServiceStopped {
		t.Fatalf("run %+v, %v", r, err)
	}
}

func TestACommitDuringTheWaitIsTestedAfterTheRestart(t *testing.T) {
	s, w := watchSetup(t)
	restart := make(chan os.Signal, 1)
	_, over := serveUntil(t, restart)
	seeded(t, s)
	started := make(chan string, 1)
	runAsync(dial(t), "slow", started, nil)
	slow := receive(t, started, "the run to start")
	askRestart(t, restart)
	id := w.push(t, "two", "main")
	// Several intervals of the watch, which is over.
	time.Sleep(200 * time.Millisecond)
	if n := len(pollRuns(t, s, "lib")); n != 0 {
		t.Fatalf("%d runs started while the service waits", n)
	}
	if _, err := dial(t).Cancel(context.Background(), slow); err != nil {
		t.Fatal(err)
	}
	if err := receive(t, over, "the service to end"); !errors.Is(err, service.ErrRestart) {
		t.Fatalf("the service ended with %v", err)
	}
	serve(t)
	testwait.Until(t, 20*time.Second, "the run for the commit", func() bool {
		list := pollRuns(t, s, "lib")
		return len(list) == 1 && list[0].Commit == id
	})
}

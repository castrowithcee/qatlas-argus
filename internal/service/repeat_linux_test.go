package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/service"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// repeatSetup is watchSetup with a commit of "lib" whose recipe "again" fails in its first run and then passes once
// open is called, and whose "red" always fails. "lib" repeats a failed run.
func repeatSetup(t *testing.T) (s *core.Store, commit string, open func()) {
	t.Helper()
	s, w := watchSetup(t)
	p, err := s.FindProject(context.Background(), "lib")
	if err != nil {
		t.Fatal(err)
	}
	testgit.Commit(t, w.work, "recipes", map[string]string{"Makefile": "show:\n\t@echo ok\n\nred:\n\t@exit 3\n\n" +
		"again:\n\t@if test -f \"$$QARGUS_CACHE/again\"; then while ! test -f \"$$QARGUS_CACHE/open\"; do sleep 0.1; done; else touch \"$$QARGUS_CACHE/again\"; exit 3; fi\n"})
	testgit.Run(t, w.work, "push", "-q", w.remote, "main")
	if _, err := s.SetRepeatFailed(context.Background(), "lib", true); err != nil {
		t.Fatal(err)
	}
	return s, testgit.Head(t, w.work), func() {
		if err := os.MkdirAll(s.CacheDir(p.ID), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(s.CacheDir(p.ID), "open"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSettingOfTheHostRepeatsWithoutTheOption(t *testing.T) {
	s, commit, open := repeatSetup(t)
	open()
	serve(t)
	c := dial(t)
	raw, err := c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "again", Commit: commit}, nil)
	if err != nil || field(raw, "state") != "failed" || field(raw, "repeat") == "" || field(raw, "repeat_state") != "passed" {
		t.Fatalf("run %s: %v", raw, err)
	}
	off := false
	raw, err = c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "red", Commit: commit, Repeat: &off}, nil)
	if err != nil || field(raw, "state") != "failed" || field(raw, "repeat") != "" || len(pollRuns(t, s, "lib")) != 3 {
		t.Fatalf("run %s: %v", raw, err)
	}
	w := connect(t)
	if m := w.ask(`{"command":"hello","protocol":3}`); m.Type != protocol.TypeHello {
		t.Fatalf("hello: %+v", m)
	}
	if m := w.ask(`{"command":"test.run","project":"lib","recipe":"red","commit":"` + commit + `","repeat":true}`); !refused(m, "invalid-request", "protocol 4") {
		t.Fatalf("repeat in protocol 3: %+v", m)
	}
}

// repeatUnderWay starts the recipe "again" and returns once its repeat runs.
func repeatUnderWay(t *testing.T, s *core.Store, commit string) <-chan ended {
	t.Helper()
	c, out := dial(t), make(chan ended, 1)
	go func() {
		raw, err := c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "again", Commit: commit}, nil)
		out <- ended{run: raw, err: err}
	}()
	testwait.Until(t, 20*time.Second, "the repeat to run", func() bool {
		list := pollRuns(t, s, "lib")
		return len(list) == 2 && list[0].RepeatOf == list[1].ID && list[0].State == runs.Running
	})
	return out
}

func TestRestartWaitsForTheRepeat(t *testing.T) {
	s, commit, open := repeatSetup(t)
	restart := make(chan os.Signal, 1)
	_, over := serveUntil(t, restart)
	out := repeatUnderWay(t, s, commit)
	askRestart(t, restart)
	open()
	if err := receive(t, over, "the service to end"); !errors.Is(err, service.ErrRestart) {
		t.Fatalf("the service ended with %v", err)
	}
	if e := receive(t, out, "the run"); e.err != nil || field(e.run, "state") != "failed" || field(e.run, "repeat_state") != "passed" {
		t.Fatalf("run %s, err %v", e.run, e.err)
	}
}

func TestStopCancelsTheRepeatAndKeepsTheFailure(t *testing.T) {
	s, commit, _ := repeatSetup(t)
	stop := serve(t)
	out := repeatUnderWay(t, s, commit)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	e := receive(t, out, "the run")
	if e.err != nil || field(e.run, "state") != "failed" || field(e.run, "repeat_state") != "cancelled" {
		t.Fatalf("run %s, err %v", e.run, e.err)
	}
	if r, err := runs.Get(context.Background(), s, field(e.run, "repeat")); err != nil || r.Reason != runs.ReasonServiceStopped {
		t.Fatalf("repeat %+v, err %v", r, err)
	}
}

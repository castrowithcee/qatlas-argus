package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

const askShow = `{"command":"test.show","run":%q}`

func TestShowGivesARunAfterItsEnd(t *testing.T) {
	s := setup(t)
	ctx := context.Background()
	h, err := runs.Start(ctx, s, runs.Request{Project: "shop", Recipe: "green"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := h.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO run_results (run_id, passed, failed, skipped, format, failures) VALUES (?, 1, 1, 0, 'junit', '[{"suite":"a","name":"b"}]')`, r.ID); err != nil {
		t.Fatal(err)
	}
	serve(t)
	w := connect(t)
	if m := w.ask(`{"command":"hello","protocol":4}`); m.Type != protocol.TypeHello || m.Instance != "" {
		t.Fatalf("hello: %+v", m)
	}
	if m := w.ask(fmt.Sprintf(askShow, r.ID)); !refused(m, "invalid-request", "protocol 5") {
		t.Fatalf("test.show in protocol 4: %+v", m)
	}
	w = connect(t)
	id, _ := s.Instance(ctx)
	if m := w.ask(`{"command":"hello","protocol":5}`); m.Type != protocol.TypeHello || id == "" || m.Instance != id {
		t.Fatalf("hello: %+v", m)
	}
	m := w.ask(fmt.Sprintf(askShow, r.ID))
	if m.Type != protocol.TypeRun || m.Open || field(m.Run, "state") != "passed" || len(m.Failures) != 1 || m.Failures[0].Name != "b" {
		t.Fatalf("show: %+v", m)
	}
}

func TestShowGivesOnlyRunsOfTheService(t *testing.T) {
	s, ctx := setup(t), context.Background()
	// A run this machine started on another host is not one of the service.
	foreign, err := runs.RecordHostRun(ctx, s, runs.HostTarget{Name: "far"}, runs.Request{Project: "shop", Recipe: "green"},
		runs.Run{ID: "bbbbbbbbbbbb", State: runs.Running}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = foreign.Leave(ctx) }()
	serve(t)
	w := connect(t)
	w.ask(`{"command":"hello","protocol":5}`)
	for _, other := range []string{"cccccccccccc", foreign.Run().ID, ""} {
		if m := w.ask(fmt.Sprintf(askShow, other)); !refused(m, "not-found", "no run") {
			t.Errorf("show %q: %+v", other, m)
		}
	}
	if m := w.ask(fmt.Sprintf(`{"command":"test.log","run":%q}`, foreign.Run().ID)); !refused(m, "not-found", "no run") {
		t.Errorf("log: %+v", m)
	}
	var list []json.RawMessage
	if m := w.ask(`{"command":"test.status"}`); json.Unmarshal(m.Runs, &list) != nil || len(list) != 0 {
		t.Errorf("status: %s", m.Runs)
	}
	started := make(chan string, 1)
	runAsync(dial(t), "slow", started, nil)
	slow := receive(t, started, "the start")
	if m := w.ask(fmt.Sprintf(askShow, slow)); m.Type != protocol.TypeRun || !m.Open || field(m.Run, "state") != "running" {
		t.Errorf("show a run that goes on: %+v", m)
	}
}

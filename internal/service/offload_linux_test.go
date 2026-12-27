package service_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// The offload setting is about runs started on a machine: what its service gets, it runs itself.
func TestServiceNeverPassesARunOn(t *testing.T) {
	addRemoteProject(t)
	serve(t)
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.AddHost(ctx, "elsewhere", filepath.Join(t.TempDir(), "none.sock")); err != nil {
		t.Fatal(err)
	}
	all, order := "*", "elsewhere"
	if _, err := s.SetOffload(ctx, core.OffloadChange{Patterns: &all, Order: &order}); err != nil {
		t.Fatal(err)
	}
	raw, err := dial(t).Run(ctx, runs.Request{Project: "lib", Recipe: "show"}, nil)
	if err != nil || field(raw, "state") != "passed" {
		t.Fatalf("run %s: %v", raw, err)
	}
}

func TestProjectFind(t *testing.T) {
	addRemoteProject(t)
	serve(t)
	w := connect(t)
	if m := w.ask(`{"command":"hello","protocol":6}`); m.Type != protocol.TypeHello {
		t.Fatalf("hello: %+v", m)
	}
	if m := w.ask(`{"command":"project.find","project":"LIB"}`); m.Type != protocol.TypeDone || m.Run != nil || m.Text != "" {
		t.Fatalf("known: %+v", m)
	}
	if m := w.ask(`{"command":"project.find","project":"other"}`); !refused(m, "not-found", core.UnknownProject("other")) {
		t.Fatalf("unknown: %+v", m)
	}
	old := connect(t)
	old.ask(`{"command":"hello","protocol":5}`)
	if m := old.ask(`{"command":"project.find","project":"lib"}`); !refused(m, "invalid-request", "protocol 6") {
		t.Fatalf("protocol 5: %+v", m)
	}
}

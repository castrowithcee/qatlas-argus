//go:build linux

package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func TestOffloadedStartOnAHostSaysWhereItWentAndKeepsTheRun(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	f := startHostFake(t)
	ci, err := m.store.AddHost(context.Background(), "ci", f.path)
	if err != nil {
		t.Fatal(err)
	}
	offloadShop(t, m, "ci")
	shown := &offloadPreviewMsg{choice: client.Choice{Local: true}}
	cmd := m.startOffloaded(runs.Request{Project: "shop", Recipe: "check", Commit: strings.Repeat("a", 40)}, shown)
	_, next := m.Update(cmd())
	if out := m.toast.Text; !strings.Contains(out, "Not as shown: check is starting on host ci now.") {
		t.Fatalf("toast %q", out)
	}
	close(f.hold)
	settle(m, next)
	got, err := runs.HistoryOnHost(context.Background(), m.store, ci, 5)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
}

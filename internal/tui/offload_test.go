package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func TestOffloadPageSavesAndShowsARefusalAtItsField(t *testing.T) {
	m := newTestModel(t)
	withHosts(t, m)
	openSettings(m, tabOffload, kit.ZoneRows)
	retype(t, m, core.SettingOffloadPatterns, "test*")
	retype(t, m, core.SettingOffloadOrder, "build1,:local")
	save(m)
	o, err := m.store.Offload(context.Background())
	if err != nil || !slices.Equal(o.Order, []string{"build1", core.LocalMachine}) || !slices.Equal(o.Patterns, []string{"test*"}) {
		t.Fatalf("stored %+v, %v", o, err)
	}
	if !strings.Contains(screen(m), "build1, this machine") {
		t.Fatalf("no words for the order:\n%s", screen(m))
	}
	retype(t, m, core.SettingOffloadOrder, "nowhere")
	save(m)
	if out := flat(m); !strings.Contains(out, `no host named "nowhere"`) {
		t.Fatalf("no refusal:\n%s", screen(m))
	}
}

func TestProjectDeviatesFromTheOffload(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	withHosts(t, m)
	ctx := context.Background()
	order, patterns := "build1", "test"
	if _, err := m.store.SetOffload(ctx, core.OffloadChange{Patterns: &patterns, Order: &order}); err != nil {
		t.Fatal(err)
	}
	openTab(m, "shop", tabOptions, kit.ZoneRows)
	if out := flat(m); !strings.Contains(out, "Inherited: test") {
		focusField(t, m, fieldPatternsMode)
		m.refresh()
		if out = flat(m); !strings.Contains(out, "Inherited: test") {
			t.Fatalf("no inherited value:\n%s", screen(m))
		}
	}
	// A typed value without the choice of an own one is refused.
	retype(t, m, core.SettingOffloadOrder, "build2")
	save(m)
	p, _ := m.store.FindProject(ctx, "shop")
	if p.Offload.Order != nil {
		t.Fatalf("stored %+v", p.Offload)
	}
	choose(t, m, fieldOrderMode, modeOwn)
	choose(t, m, fieldPatternsMode, modeNever)
	save(m)
	p, _ = m.store.FindProject(ctx, "shop")
	if p.Offload.Order == nil || !slices.Equal(*p.Offload.Order, []string{"build2"}) || p.Offload.Patterns == nil || len(*p.Offload.Patterns) != 0 {
		t.Fatalf("stored %+v", p.Offload)
	}
}

// offloadShop offloads the recipes of shop to order.
func offloadShop(t *testing.T, m *model, order string) {
	t.Helper()
	patterns := "*"
	if _, err := m.store.SetOffload(context.Background(), core.OffloadChange{Patterns: &patterns, Order: &order}); err != nil {
		t.Fatal(err)
	}
}

func TestStartOfAnOffloadedRecipeShowsWhereAndCanBeForced(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	fake := withHosts(t, m)
	offloadShop(t, m, core.LocalMachine)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	rec, _ := m.markedRecipe()
	cmd := m.openStart()
	if m.offload == nil || m.projects.dialog == nil {
		t.Fatal("no start dialog")
	}
	if !strings.Contains(screen(m), "Checking the hosts") {
		m.refresh()
		if !strings.Contains(screen(m), "Checking the hosts") {
			t.Fatalf("no preview under way:\n%s", screen(m))
		}
	}
	settle(m, cmd)
	m.refresh()
	if !strings.Contains(screen(m), "Runs on: this machine") {
		t.Fatalf("preview of %s:\n%s", rec.Name, screen(m))
	}
	// The other machine, then the first host: the start goes to it without a commit.
	pressKey(m, tea.KeyTab)
	pressKey(m, tea.KeyTab)
	if !strings.Contains(flat(m), "Chosen: host build1") {
		t.Fatalf("no choice:\n%s", screen(m))
	}
	_, err := m.startChosen(m.offload, nil)
	if err != nil || len(fake.started) != 1 || fake.started[0].Commit != "" {
		t.Fatalf("%v, %+v", err, fake.started)
	}
}

func TestOldPreviewDoesNotReplaceANewOne(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	withHosts(t, m)
	offloadShop(t, m, core.LocalMachine)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	first := m.openStart()
	old := m.offload.seq
	m.testDialogAnswer(actBack)
	settle(m, first)
	second := m.openStart()
	m.previewed(offloadPreviewMsg{seq: old, err: context.Canceled})
	if m.offload.result != nil {
		t.Fatal("the old preview was taken")
	}
	settle(m, second)
	if m.offload.result == nil || !m.offload.result.choice.Local {
		t.Fatalf("%+v", m.offload.result)
	}
}

func TestStartOfAnOffloadedRecipeWithoutAMachineSaysWhatToDo(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	withHosts(t, m)
	offloadShop(t, m, "")
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	settle(m, m.openStart())
	m.refresh()
	if out := flat(m); !strings.Contains(out, "no machine of the order") || !strings.Contains(out, "choose this machine") {
		t.Fatalf("%s", screen(m))
	}
}

func TestOffloadedStartSkipsAndRunsHere(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	withHosts(t, m) // nothing listens at the addresses
	offloadShop(t, m, "build1,"+core.LocalMachine)
	openTab(m, "shop", tabRecipes, kit.ZoneRows)
	settle(m, m.openStart())
	m.refresh()
	if out := flat(m); !strings.Contains(out, "Left out: build1:") || !strings.Contains(out, "Runs on: this machine") {
		t.Fatalf("%s", screen(m))
	}
	msg := m.startOffloaded(runs.Request{Project: "shop", Recipe: "none"}, m.offload.result)()
	end, ok := msg.(offloadEndMsg)
	if !ok || !end.end.choice.Local || end.end.err != nil || len(end.end.choice.Skipped) != 1 {
		t.Fatalf("%#v", msg)
	}
}

func TestRemovingAHostNamesTheOrdersItLeaves(t *testing.T) {
	m := newTestModel(t)
	withHosts(t, m)
	offloadShop(t, m, "build1")
	openArea(m, areaHosts)
	press(m, "down")
	press(m, "d")
	press(m, "y")
	if out := m.toast.Text; !strings.Contains(out, "build1 was taken out of the order of this machine") || !strings.Contains(out, "Now empty") {
		t.Fatalf("toast %q\n%s", out, screen(m))
	}
}

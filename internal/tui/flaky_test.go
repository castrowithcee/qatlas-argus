package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func flakyModel(t *testing.T) (*model, core.Project) {
	t.Helper()
	m := newStartModel(t)
	shop := addDir(t, m, "shop", nil)
	insert := func(id, recipe, state string, ago time.Duration) {
		at := time.Now().Add(-ago).UTC().Format(time.RFC3339)
		exit := 0
		if state == "failed" {
			exit = 1
		}
		if _, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, exit_code,
			log_path, args, commit_id, target_commit) VALUES (?, ?, ?, 'make', ?, ?, ?, ?, '/x', '[]', ?, '')`,
			id, shop.ID, recipe, at, at, state, exit, strings.Repeat("a", 40)); err != nil {
			t.Fatal(err)
		}
	}
	insert("red1", "check", "failed", time.Hour)
	insert("green1", "check", "passed", time.Minute)
	insert("red2", "old", "failed", 8*24*time.Hour)
	insert("green2", "old", "passed", 8*24*time.Hour)
	return m, shop
}

func TestFlakyTabListsAllAndOpensTheFailedRun(t *testing.T) {
	m, _ := flakyModel(t)
	openArea(m, areaTests)
	m.setPage(areaTests, tabFlaky)
	m.zone = kit.ZoneRows
	m.refresh()
	if out := screen(m); !strings.Contains(out, "Flaky tests: 2") || !strings.Contains(out, "(whole recipe)") || !strings.Contains(out, "green1") {
		t.Fatalf("the tab:\n%s", out)
	}
	enter(m)
	if r, ok := m.markedRun(); !ok || m.tab != tabRuns || r.ID != "red1" {
		t.Fatalf("tab %q, marked %q", m.tab, r.ID)
	}
}

func TestOverviewPointsAtRecentFlakyTests(t *testing.T) {
	m, _ := flakyModel(t)
	m.setArea(areaOverview)
	m.refresh()
	rows := m.flakyRows()
	if len(rows) != 1 || !strings.Contains(rows[0].label, "check") {
		t.Fatalf("rows %d", len(rows))
	}
	if !slices.ContainsFunc(m.dashSections(), func(s dashSection) bool { return s.title == textDashFlaky }) {
		t.Fatal("no section")
	}
	markDash(t, m, rows[0].key)
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if f, ok := m.markedFlaky(); !ok || m.area != areaTests || m.tab != tabFlaky || f.Failed.ID != "red1" {
		t.Fatalf("area %q, tab %q, marked %q", m.area, m.tab, f.Failed.ID)
	}
}

func TestRunDetailsNameTheRepeat(t *testing.T) {
	m := newStartModel(t)
	got := m.repeatLines(runs.Run{Repeat: "bbb", RepeatState: runs.Passed})
	got = append(got, m.repeatLines(runs.Run{RepeatOf: "aaa"})...)
	if want := []string{"Repeat:   bbb, passed", "Repeats:  aaa"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

func TestProjectFormSetsTheRepeat(t *testing.T) {
	m, shop := flakyModel(t)
	change, _, err := m.projectChange(
		map[kit.FieldID]kit.FormValue{core.SettingRepeatFailed: {Choice: choiceOn}},
		map[kit.FieldID]kit.FormValue{core.SettingRepeatFailed: {Choice: choiceOff}})
	if err != nil || change.RepeatFailed == nil || !*change.RepeatFailed {
		t.Fatalf("change %v of %s: %v", change.RepeatFailed, shop.Name, err)
	}
}

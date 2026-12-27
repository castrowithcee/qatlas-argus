package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func TestTestsShowTheStoredResult(t *testing.T) {
	m := newTestModel(t)
	_, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path)
		VALUES ('r1', 'gone', 'check', 'just', '2026-01-02T03:04:05Z', '2026-01-02T03:04:07Z', 1, 'failed', '/nonexistent.log');
		INSERT INTO run_results (run_id, passed, failed, skipped, format, failures)
		VALUES ('r1', 3, 1, 0, 'junit', '[{"suite":"a.B","name":"evil\u001b[2Jname"}]')`)
	if err != nil {
		t.Fatal(err)
	}
	openArea(m, areaTests)
	enter(m)
	view := ansi.Strip(m.view)
	if !strings.Contains(view, "3 passed, 1 failed, 0 skipped") || !strings.Contains(view, "a.B › evil") || strings.Contains(m.view, "\x1b[2J") {
		t.Fatalf("result not shown:\n%s", view)
	}
}

func TestPollOriginShowsInTests(t *testing.T) {
	m := newTestModel(t)
	inventQueue(m)
	m.tests.runs[4].Origin = "poll"
	m.fillTests()
	if h := m.runHeader(m.tests.runs[4], 0); !strings.Contains(h, "Origin:   poll") || strings.Contains(m.runHeader(m.tests.runs[3], 0), "Origin") {
		t.Fatalf("origin wrong:\n%s", h)
	}
	m.tests.list.Select("a5")
	if it, _ := m.tests.list.Current(); !strings.Contains(it.Cells[1], "(poll)") {
		t.Fatalf("origin missing in the list: %v", it.Cells)
	}
}

func TestTargetBranchAndConflictShowInTheRun(t *testing.T) {
	m := newTestModel(t)
	inventQueue(m)
	r := m.tests.runs[4]
	r.TargetBranch, r.TargetCommit, r.Reason = "main", strings.Repeat("a", 40), runs.ReasonMergeConflict
	h := m.runHeader(r, 0)
	for _, want := range []string{"Target:   main at " + r.TargetCommit, "merge conflict with the target branch"} {
		if !strings.Contains(h, want) {
			t.Fatalf("%q missing:\n%s", want, h)
		}
	}
}

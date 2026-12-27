package retention

import (
	"context"
	"testing"
	"time"
)

// hostRun adds an entry of a run on a host that began, and has ended unless it is open, days ago.
func (f *fixture) hostRun(id, recipe, state string, days int) string {
	f.t.Helper()
	log := f.file(days, "logs", id+".log")
	at := day(days).Format(time.RFC3339Nano)
	var ended any = at
	if state == "queued" || state == "running" {
		ended = nil
	}
	f.exec(`INSERT INTO host_runs (id, host, address, instance, host_run, project_id, project, recipe, runner, args, commit_id,
		target_branch, target_commit, created_at, started_at, ended_at, state, position, log_path)
		VALUES (?, 'ci', '127.0.0.1:1', 'i', 'x', '', 'shop', ?, 'make', '[]', '', '', '', ?, ?, ?, ?, 0, ?)`, id, recipe, at, at, ended, state, log)
	f.exec(`INSERT INTO run_results (run_id, passed, failed, skipped, format, failures) VALUES (?, 1, 0, 0, '', 'null')`, id)
	return log
}

func TestRunsOnHostsKeepToThePeriods(t *testing.T) {
	f := newFixture(t)
	own := f.run("r1", "test", "", "passed", 200) // the latest of this machine, whatever ran on a host since
	l100 := f.hostRun("h1", "test", "failed", 100)
	l20 := f.hostRun("h2", "test", "passed", 20)
	l5 := f.hostRun("h3", "test", "passed", 5)
	latest := f.hostRun("h4", "other", "passed", 200)
	f.clean()
	if f.has(l100) || f.has(l20) || !f.has(l5) || !f.has(latest) || !f.has(own) {
		t.Fatal("a log past its period stays or one that should stay is gone")
	}
	if f.rows("host_runs", "id = 'h1'") != 0 || f.rows("run_results", "run_id = 'h1'") != 0 || f.rows("host_runs", "1") != 3 || f.rows("runs", "1") != 1 {
		t.Fatal("the wrong rows are gone")
	}
	if f.rows("host_runs", "id = 'h2' AND log_due = 0") != 1 {
		t.Fatal("a deleted log would be fetched again")
	}
}

func TestDueRunOnAHostStaysUntilTheHistoryPeriod(t *testing.T) {
	f := newFixture(t)
	f.hostRun("h1", "test", "running", 100)
	f.hostRun("h2", "test", "running", 80)
	log := f.hostRun("h3", "test", "queued", 100)
	f.holdIn("host-runs", "h3")
	f.clean()
	if f.rows("host_runs", "id = 'h1'") != 0 || f.rows("host_runs", "id = 'h2' AND log_due = 1") != 1 {
		t.Fatal("a due run goes with the history and not before")
	}
	if f.rows("host_runs", "id = 'h3'") != 1 || !f.has(log) {
		t.Fatal("a run a process follows is gone")
	}
}

// The folder of fetched files goes and stays with the entry and log of its run.
func TestFetchedFilesKeepToTheEntry(t *testing.T) {
	f := newFixture(t)
	f.hostRun("h1", "test", "failed", 100)
	f.hostRun("h2", "test", "passed", 20)
	f.hostRun("h3", "test", "passed", 5)
	gone, logGone, kept := f.file(100, "files", "h1", "a"), f.file(20, "files", "h2", "a"), f.file(5, "files", "h3", "a")
	state := f.file(100, "host-runs", "h1.files.lock")
	f.clean()
	if f.has(gone) || f.has(logGone) || f.has(state) || !f.has(kept) {
		t.Fatal(f.has(gone), f.has(logGone), f.has(state), f.has(kept))
	}
	u, err := f.s.Usage(context.Background())
	if err != nil || u.Files != 10 {
		t.Fatal(u.Files, err)
	}
}

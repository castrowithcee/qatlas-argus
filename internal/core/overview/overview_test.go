package overview

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func openStore(t *testing.T) *core.Store {
	t.Helper()
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func addProject(t *testing.T, s *core.Store, name string, files map[string]string) core.Project {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for f, c := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := s.AddProject(context.Background(), dir, name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func insertRun(t *testing.T, s *core.Store, id string, p core.Project, recipe, state, at string) {
	t.Helper()
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, log_path)
		VALUES (?, ?, ?, 'make', ?, ?, ?, '/x')`, id, p.ID, recipe, at, at, state); err != nil {
		t.Fatal(err)
	}
}

func TestReadSplitsQueueAndKeepsOnlyOpenFailures(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	p := addProject(t, s, "shop", nil)
	insertRun(t, s, "f1", p, "check", "failed", "2026-01-01T00:00:01Z")
	insertRun(t, s, "f2", p, "build", "failed", "2026-01-01T00:00:02Z")
	insertRun(t, s, "f3", p, "build", "passed", "2026-01-01T00:00:03Z")
	// The user stopped the last run of check: it says nothing, so the failure before it stays.
	insertRun(t, s, "f4", p, "check", "cancelled", "2026-01-01T00:00:04Z")
	q, err := Read(ctx, s)
	if err != nil || len(q.Projects) != 1 || len(q.Failed) != 1 || q.Failed[0].Run.ID != "f1" || q.Failed[0].Run.Project != "shop" ||
		len(q.Running) != 0 || len(q.Waiting) != 0 {
		t.Fatalf("%+v, err %v", q, err)
	}
	if q.Failed[0].Result != nil {
		t.Fatalf("a result out of nothing: %+v", q.Failed[0].Result)
	}
	// A failure with a stored result shows its counts.
	if _, err := s.SQL().Exec(`INSERT INTO run_results (run_id, passed, failed, skipped, format, failures) VALUES ('f1', 3, 2, 0, 'junit', '[]')`); err != nil {
		t.Fatal(err)
	}
	if q, err = Read(ctx, s); err != nil || q.Failed[0].Result == nil || q.Failed[0].Result.Failed != 2 {
		t.Fatalf("%+v, err %v", q, err)
	}
	insertRun(t, s, "f5", p, "check", "lost", "2026-01-01T00:00:05Z")
	if q, err = Read(ctx, s); err != nil || len(q.Failed) != 1 {
		t.Fatalf("a lost run hid the failure: %+v, err %v", q.Failed, err)
	}
}

func TestOnlyAWatchedProjectWithAFailedQueryNeedsALook(t *testing.T) {
	watch := func(name, recipe, msg string) core.Project {
		return core.Project{Name: name, Watch: core.Watch{Rules: []core.WatchRule{{Branches: []string{"main"}, Recipe: recipe}}, Error: msg}}
	}
	q := Quick{Projects: []core.Project{watch("fine", "check", ""), watch("broken", "check", "no answer"), watch("off", "", "old")}}
	if got := q.WatchFailed(); len(got) != 1 || got[0].Name != "broken" {
		t.Fatalf("%+v", got)
	}
}

func TestReadNamesAnExpiringGitAccess(t *testing.T) {
	s, ctx := openStore(t), context.Background()
	for name, days := range map[string]int{"soon": 13, "later": 30, "over": -1} {
		if _, err := s.AddGitAccess(ctx, core.GitAccess{Name: name, Server: "git.example.com", Helper: "store",
			Expires: time.Now().AddDate(0, 0, days).Format(time.DateOnly)}); err != nil {
			t.Fatal(err)
		}
	}
	q, err := Read(ctx, s)
	if err != nil || len(q.Expiring) != 2 || q.Expiring[0].Name != "over" || q.Expiring[1].Name != "soon" {
		t.Fatalf("%+v, %v", q.Expiring, err)
	}
}

func TestCheckStatesAreIndependent(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	ok := addProject(t, s, "ok", map[string]string{"a.txt": "x\n"})
	gone := addProject(t, s, "gone", nil)
	if err := os.RemoveAll(gone.Path); err != nil {
		t.Fatal(err)
	}
	long := ""
	for range 3000 {
		long += "x\n"
	}
	over := addProject(t, s, "over", map[string]string{"big.go": "package big\n" + long})
	got := CheckAll(ctx, s, []core.Project{gone, ok, over})
	if len(got) != 3 || got[0].State != CodeMissing || got[1].State != CodeChecked || got[1].Violations != 0 ||
		got[2].State != CodeChecked || got[2].Violations == 0 {
		t.Fatalf("%+v", got)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if st := Check(cancelled, s, ok); st.State != CodeFailed || st.Err == "" {
		t.Fatalf("a cancelled check: %+v", st)
	}
	if got := CheckAll(cancelled, s, []core.Project{ok}); len(got) != 0 {
		t.Fatalf("a cancelled CheckAll went on: %+v", got)
	}
}

func TestReadNamesFlakyTestsOfTheLastSevenDays(t *testing.T) {
	s := openStore(t)
	p := addProject(t, s, "shop", nil)
	for commit, days := range map[string]int{"new": 6, "old": 8} {
		at := time.Now().AddDate(0, 0, -days).UTC().Format(time.RFC3339)
		insertRun(t, s, commit+"1", p, commit, "failed", at)
		insertRun(t, s, commit+"2", p, commit, "passed", at)
		if _, err := s.SQL().Exec(`UPDATE runs SET commit_id = recipe, args = '[]', exit_code = state = 'failed'`); err != nil {
			t.Fatal(err)
		}
	}
	q, err := Read(context.Background(), s)
	if err != nil || len(q.Flaky) != 1 || q.Flaky[0].Failed.ID != "new1" || q.Flaky[0].Passed != "new2" {
		t.Fatalf("%+v, err %v", q.Flaky, err)
	}
}

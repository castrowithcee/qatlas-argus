package runs

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// insertRun records a run without a process; a running run gets a held lock, so it does not count as lost.
func insertRun(t *testing.T, s *core.Store, id, project, recipe, state, started, log string) {
	t.Helper()
	_, err := s.SQL().Exec(`INSERT OR IGNORE INTO projects (id, name, path, created_at) VALUES (?, ?, ?, '2026-01-01T00:00:00Z')`,
		project, project, "/home/example/"+project)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES (?, ?, ?, 'just', ?, ?, ?)`, id, project, recipe, started, state, log); err != nil {
		t.Fatal(err)
	}
	if state != "running" {
		return
	}
	if err := os.MkdirAll(filepath.Join(s.Dir(), "runs"), 0o700); err != nil {
		t.Fatal(err)
	}
	lock, err := os.OpenFile(lockPath(s, id), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close() })
	if ok, err := tryLock(lock); !ok || err != nil {
		t.Fatal(ok, err)
	}
}

func ids(rs []Run) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.ID)
	}
	return strings.Join(out, ",")
}

func TestActiveAndHistory(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	insertRun(t, s, "a", "shop", "check", "passed", "2026-01-02T00:00:01Z", "/x")
	insertRun(t, s, "b", "shop", "build", "failed", "2026-01-02T00:00:02Z", "/x")
	insertRun(t, s, "c", "blog", "check", "running", "2026-01-02T00:00:03Z", "/x")
	insertRun(t, s, "d", "shop", "check", "running", "2026-01-02T00:00:04Z", "/x")
	if got, err := Active(ctx, s); err != nil || ids(got) != "c,d" || got[0].Project != "blog" {
		t.Fatalf("active %q, err %v", ids(got), err)
	}
	for _, tc := range []struct {
		f    Filter
		want string
	}{
		{Filter{}, "d,c,b,a"},
		{Filter{Project: "shop"}, "d,b,a"},
		{Filter{Project: "shop", Recipe: "check"}, "d,a"},
		{Filter{Recipe: "check", Limit: 2}, "d,c"},
	} {
		if got, err := History(ctx, s, tc.f); err != nil || ids(got) != tc.want {
			t.Fatalf("%+v: got %q, err %v, want %q", tc.f, ids(got), err, tc.want)
		}
	}
	if _, err := History(ctx, s, Filter{Project: "nope"}); err == nil {
		t.Fatal("an unknown project was accepted")
	}
}

func TestHistoryLimitDefaults(t *testing.T) {
	s := openStore(t)
	for i := range DefaultLimit + 5 {
		insertRun(t, s, string(rune('a'+i%26))+string(rune('a'+i/26)), "shop", "check", "passed", "2026-01-02T00:00:00Z", "/x")
	}
	if got, err := History(context.Background(), s, Filter{}); err != nil || len(got) != DefaultLimit {
		t.Fatalf("got %d runs, err %v", len(got), err)
	}
}

// syncBuffer is a buffer the test reads while Follow writes it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *syncBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// TestFollowReadsWhileAnotherHandleWrites follows a log that stays open for writing, as the log of a running
// test does: reading takes no lock and the writer is never blocked.
func TestFollowReadsWhileAnotherHandleWrites(t *testing.T) {
	s := openStore(t)
	log := filepath.Join(t.TempDir(), "run.log")
	w, err := os.OpenFile(log, os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	insertRun(t, s, "r1", "shop", "check", "running", "2026-01-02T00:00:00Z", log)
	if _, err := w.WriteString("first\n"); err != nil {
		t.Fatal(err)
	}
	lines, off, err := TailAt(log, 10)
	if err != nil || len(lines) != 1 || off != 6 {
		t.Fatalf("tail %q at %d, err %v", lines, off, err)
	}
	var out syncBuffer
	done := make(chan error, 1)
	go func() { done <- Follow(context.Background(), s, "r1", off, &out) }()
	for _, l := range []string{"second\n", "third\n"} {
		if _, err := w.WriteString(l); err != nil {
			t.Fatal(err)
		}
		testwait.Until(t, 10*time.Second, "the line "+strings.TrimSpace(l), func() bool { return strings.Contains(out.String(), l) })
	}
	if _, err := w.WriteString("last\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`UPDATE runs SET state = 'passed', ended_at = '2026-01-02T00:00:09Z' WHERE id = 'r1'`); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil || out.String() != "second\nthird\nlast\n" {
			t.Fatalf("follow: %q, err %v", out.String(), err)
		}
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatal("follow did not end with the run")
	}
}

func TestFollowStopsWithContext(t *testing.T) {
	s := openStore(t)
	log := filepath.Join(t.TempDir(), "run.log")
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	insertRun(t, s, "r1", "shop", "check", "running", "2026-01-02T00:00:00Z", log)
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if err := Follow(ctx, s, "r1", 0, &bytes.Buffer{}); err != context.Canceled {
		t.Fatalf("got %v", err)
	}
}

func TestLatestFailed(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	end := func(id, state, at string) {
		insertRun(t, s, id, "shop", "check", state, at, "/x")
		if _, err := s.SQL().Exec(`UPDATE runs SET ended_at = ? WHERE id = ?`, at, id); err != nil {
			t.Fatal(err)
		}
	}
	// A failure that a later pass replaced is gone; a cancelled or lost run after a failure does not replace it.
	insertRun(t, s, "x1", "blog", "check", "failed", "2026-01-01T00:00:01Z", "/x")
	insertRun(t, s, "x2", "blog", "check", "passed", "2026-01-01T00:00:02Z", "/x")
	end("a1", "failed", "2026-01-02T00:00:01Z")
	end("a2", "cancelled", "2026-01-02T00:00:02Z")
	end("a3", "lost", "2026-01-02T00:00:03Z")
	for _, id := range []string{"x1", "x2"} {
		if _, err := s.SQL().Exec(`UPDATE runs SET ended_at = started_at WHERE id = ?`, id); err != nil {
			t.Fatal(err)
		}
	}
	// Another recipe: the pass ended later than the failure, though its time sorts earlier as text.
	insertRun(t, s, "b1", "shop", "build", "failed", "2026-01-01T00:00:00.5Z", "/x")
	insertRun(t, s, "b2", "shop", "build", "passed", "2026-01-01T00:00:00.55Z", "/x")
	if _, err := s.SQL().Exec(`UPDATE runs SET ended_at = started_at WHERE id IN ('b1', 'b2')`); err != nil {
		t.Fatal(err)
	}
	insertRun(t, s, "r1", "shop", "slow", "running", "2026-01-03T00:00:00Z", "/x")
	insertRun(t, s, "z1", "gone", "check", "failed", "2026-01-01T00:00:00Z", "/x")
	if _, err := s.SQL().Exec(`UPDATE runs SET ended_at = started_at WHERE id = 'z1'`); err != nil {
		t.Fatal(err)
	}
	if got, err := LatestFailed(ctx, s); err != nil || ids(got) != "a1,z1" {
		t.Fatalf("got %q, err %v", ids(got), err)
	}
	if _, err := s.SQL().Exec(`DELETE FROM projects WHERE id = 'gone'`); err != nil {
		t.Fatal(err)
	}
	if got, err := LatestFailed(ctx, s); err != nil || ids(got) != "a1" {
		t.Fatalf("removed project: %q, err %v", ids(got), err)
	}
	end("a4", "passed", "2026-01-02T00:00:04Z")
	if got, err := LatestFailed(ctx, s); err != nil || len(got) != 0 {
		t.Fatalf("after a pass: %q, err %v", ids(got), err)
	}
}

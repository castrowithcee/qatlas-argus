package retention

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-kit/filelock"
)

// now is the fixed time every test counts from; the tests never wait.
var now = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func day(n int) time.Time { return now.AddDate(0, 0, -n) }

type fixture struct {
	t *testing.T
	s *core.Store
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	f := &fixture{t: t, s: s}
	f.exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p1', 'shop', ?, '2026-01-01T00:00:00Z')`, t.TempDir())
	return f
}

func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.s.SQL().Exec(q, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) path(parts ...string) string {
	return filepath.Join(append([]string{f.s.Dir()}, parts...)...)
}

// file creates a file below the data directory with the age days.
func (f *fixture) file(days int, parts ...string) string {
	f.t.Helper()
	p := f.path(parts...)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("0123456789"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.age(p, days)
	return p
}

func (f *fixture) dir(days int, parts ...string) string {
	f.t.Helper()
	p := f.path(parts...)
	if err := os.MkdirAll(p, 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "f"), []byte("01234"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.age(p, days)
	return p
}

func (f *fixture) age(p string, days int) {
	if err := os.Chtimes(p, day(days), day(days)); err != nil {
		f.t.Fatal(err)
	}
}

// run adds a run that ended days ago with its log and result; ref may be empty.
func (f *fixture) run(id, recipe, ref, state string, days int) string {
	f.t.Helper()
	log := f.file(days, "logs", id+".log")
	var refv any
	if ref != "" {
		refv = ref
	}
	f.exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, log_path, ref)
		VALUES (?, 'p1', ?, 'make', ?, ?, ?, ?, ?)`, id, recipe, day(days).Format(time.RFC3339Nano), day(days).Format(time.RFC3339Nano), state, log, refv)
	f.exec(`INSERT INTO run_results (run_id, passed, failed, skipped, format, failures) VALUES (?, 1, 0, 0, 'junit', '')`, id)
	return log
}

func (f *fixture) has(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func (f *fixture) rows(table, col string) int {
	f.t.Helper()
	var n int
	if err := f.s.SQL().QueryRow(`SELECT count(*) FROM ` + table + ` WHERE ` + col).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f *fixture) clean() Result {
	f.t.Helper()
	res, err := Run(context.Background(), f.s, now)
	if err != nil {
		f.t.Fatal(err)
	}
	return res
}

func TestLogsAndHistoryPeriods(t *testing.T) {
	f := newFixture(t)
	l200 := f.run("r1", "test", "", "passed", 200)
	l100 := f.run("r2", "test", "", "failed", 100)
	l20 := f.run("r3", "test", "", "passed", 20)
	l5 := f.run("r4", "test", "", "passed", 5)
	res := f.clean()
	if f.has(l200) || f.has(l100) || f.has(l20) || !f.has(l5) {
		t.Fatal("logs older than 14 days stay or the newer log is gone")
	}
	if f.rows("runs", "id IN ('r1', 'r2')") != 0 || f.rows("runs", "id IN ('r3', 'r4')") != 2 {
		t.Fatal("runs older than 90 days stay or newer runs are gone")
	}
	if f.rows("run_results", "1") != 2 {
		t.Fatal("results of removed runs stay")
	}
	if res.Deleted[KindLogs] != 3 || res.Deleted[KindRuns] != 2 || res.Bytes != 30 {
		t.Fatalf("result = %+v", res)
	}
}

func TestChangedPeriods(t *testing.T) {
	f := newFixture(t)
	f.run("r1", "test", "", "passed", 60)
	l20 := f.run("r2", "test", "", "passed", 20)
	f.run("r3", "test", "", "passed", 1)
	if _, err := Set(context.Background(), f.s, map[string]string{SettingLogs: "30", SettingHistory: "40"}); err != nil {
		t.Fatal(err)
	}
	f.clean()
	if !f.has(l20) || f.rows("runs", "id = 'r1'") != 0 || f.rows("runs", "id = 'r2'") != 1 {
		t.Fatal("changed periods are not used")
	}
}

func TestLatestRunPerProjectRecipeAndRefStays(t *testing.T) {
	f := newFixture(t)
	a := f.run("r1", "test", "", "passed", 300)
	b := f.run("r2", "lint", "", "failed", 300)
	c := f.run("r3", "test", "refs/heads/main", "passed", 300)
	old := f.run("r0", "test", "", "passed", 400)
	f.clean()
	for _, p := range []string{a, b, c} {
		if !f.has(p) {
			t.Fatalf("log %s of a latest run was removed", p)
		}
	}
	if f.has(old) || f.rows("runs", "1") != 3 {
		t.Fatal("the older run stays")
	}
}

func TestLatestEndedRunStaysBesideAQueuedOne(t *testing.T) {
	f := newFixture(t)
	ended := f.run("r1", "test", "", "passed", 300)
	f.run("r2", "test", "", "queued", 299)
	f.hold("r2")
	f.clean()
	if !f.has(ended) {
		t.Fatal("the latest ended run was removed")
	}
}

func TestWaitingRunningAndPendingLostRunsStay(t *testing.T) {
	f := newFixture(t)
	f.exec(`UPDATE projects SET cleanup_recipe = 'down' WHERE id = 'p1'`)
	var logs []string
	for _, id := range []string{"q", "u", "l"} {
		f.run(id+"0", "other"+id, "", "passed", 500) // a newer run makes the old one not the latest
		state := map[string]string{"q": "queued", "u": "running", "l": "lost"}[id]
		logs = append(logs, f.run(id, "test"+id, "", state, 400))
		f.dir(5, "work", id)
		f.dir(5, "tmp", id)
		if state == "running" {
			f.hold(id)
		}
	}
	f.exec(`UPDATE runs SET cleanup_pending = 'down' WHERE id = 'l'`)
	f.exec(`UPDATE runs SET state = 'queued' WHERE id = 'q'`)
	f.hold("q")
	f.hold("l")
	f.clean()
	for _, p := range logs {
		if !f.has(p) {
			t.Fatalf("log %s of a protected run was removed", p)
		}
	}
	for _, d := range []string{"work", "tmp"} {
		for _, id := range []string{"q", "u", "l"} {
			if !f.has(f.path(d, id)) {
				t.Fatalf("%s/%s of a protected run was removed", d, id)
			}
		}
	}
}

// hold keeps the lock of the run, as its owner does, so that the run is not marked lost.
func (f *fixture) hold(id string) { f.t.Helper(); f.holdIn("runs", id) }

// holdIn keeps the lock with the id in the directory of the data.
func (f *fixture) holdIn(dir, id string) {
	f.t.Helper()
	p := f.path(dir, id+".lock")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		f.t.Fatal(err)
	}
	l, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := filelock.Lock(l); err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { _ = l.Close() })
}

// mirror creates an empty bare repository as the mirror of the project.
func (f *fixture) mirror(id string) string {
	f.t.Helper()
	p := f.path("mirrors", id+".git")
	if _, err := core.Git(context.Background(), f.t.TempDir(), "init", "-q", "--bare", p); err != nil {
		f.t.Fatal(err)
	}
	f.age(p, 5)
	return p
}

func TestMirrorsOfRemovedProjectsAndOrphanedCheckoutsGo(t *testing.T) {
	f := newFixture(t)
	kept := f.mirror("p1")
	gone := f.mirror("p9")
	lock := f.file(5, "mirrors", "p9.git.lock")
	oldWork := f.dir(2, "work", "dead")
	oldTmp := f.dir(2, "tmp", "dead")
	freshWork := f.dir(0, "work", "fresh")
	f.age(freshWork, 0)
	if err := os.Chtimes(freshWork, now, now); err != nil {
		t.Fatal(err)
	}
	res := f.clean()
	if f.has(gone) || f.has(lock) || f.has(oldWork) || f.has(oldTmp) {
		t.Fatal("a mirror of a removed project or an orphaned directory stays")
	}
	if !f.has(kept) || !f.has(freshWork) {
		t.Fatal("the mirror of a project or a directory within the grace period was removed")
	}
	if res.Deleted[KindMirrors] != 1 || res.Deleted[KindCheckouts] != 1 || res.Deleted[KindTemp] != 1 {
		t.Fatalf("result = %+v", res)
	}
}

func TestNothingOutsideTheDataDirectoryIsRemoved(t *testing.T) {
	f := newFixture(t)
	outside := t.TempDir()
	keep := filepath.Join(outside, "precious")
	if err := os.WriteFile(keep, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	// a run whose log path points outside, a link to the outside as a checkout and as a log
	f.run("r1", "test", "", "passed", 300)
	f.run("r0", "test", "", "passed", 400)
	f.exec(`UPDATE runs SET log_path = ? WHERE id = 'r0'`, keep)
	if err := os.MkdirAll(f.path("work"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, f.path("work", "link")); err != nil {
		t.Skip("no symlinks:", err)
	}
	f.age(f.path("work", "link"), 3)
	if err := os.Symlink(outside, f.path("mirrors")); err != nil {
		t.Fatal(err)
	}
	f.clean()
	if !f.has(keep) {
		t.Fatal("a file outside of the data directory was removed")
	}
	for _, p := range []string{f.s.Dir(), outside, filepath.Dir(f.s.Dir())} {
		if err := f.s.RemoveOwn(p); err == nil {
			t.Fatalf("RemoveOwn accepted %s", p)
		}
	}
	for _, p := range []string{f.path("logs"), f.path("work", "..", ".."), f.path("argus.db")} {
		if err := f.s.RemoveOwn(p); err == nil {
			t.Fatalf("RemoveOwn accepted %s", p)
		}
	}
	if !f.has(f.path("argus.db")) || !f.has(keep) {
		t.Fatal("RemoveOwn removed what it refused")
	}
}

func TestCodeHistoryIsUntouched(t *testing.T) {
	f := newFixture(t)
	f.exec(`INSERT INTO code_commits (project_id, commit_id, committed_at, subject, recorded_at, files, lines, code, comment, blank)
		VALUES ('p1', 'c1', '2020-01-01T00:00:00Z', 's', '2020-01-01T00:00:00Z', 1, 1, 1, 0, 0)`)
	f.run("r1", "test", "", "passed", 300)
	f.run("r0", "test", "", "passed", 400)
	f.clean()
	if f.rows("code_commits", "1") != 1 {
		t.Fatal("the history of the code metrics changed")
	}
}

func TestOrphanedLogsGoWhenOld(t *testing.T) {
	f := newFixture(t)
	oldLog := f.file(20, "logs", "nobody.log")
	newLog := f.file(2, "logs", "recent.log")
	f.clean()
	if f.has(oldLog) || !f.has(newLog) {
		t.Fatal("orphaned logs are not handled by their age")
	}
}

func TestOncePerDay(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, ok, err := RunDaily(ctx, f.s, now); err != nil || !ok {
		t.Fatalf("first run: %v, %v", ok, err)
	}
	if _, ok, _ := RunDaily(ctx, f.s, now.Add(23*time.Hour)); ok {
		t.Fatal("ran again within a day")
	}
	if _, ok, _ := RunDaily(ctx, f.s, now.Add(24*time.Hour)); !ok {
		t.Fatal("did not run after a day")
	}
	if last, ok, _ := LastRun(ctx, f.s); !ok || !last.Equal(now.Add(24*time.Hour).Truncate(time.Second)) {
		t.Fatalf("last run = %v, %v", last, ok)
	}
}

func TestSettings(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	info, err := Read(ctx, f.s)
	if err != nil || info.LogDays != 14 || info.HistoryDays != 90 || len(info.Custom) != 0 {
		t.Fatalf("defaults = %+v, %v", info, err)
	}
	info, err = Set(ctx, f.s, map[string]string{SettingHistory: "30"})
	if err != nil || info.LogDays != 14 || info.HistoryDays != 30 || len(info.Custom) != 1 {
		t.Fatalf("set = %+v, %v", info, err)
	}
	if info, err = Set(ctx, f.s, map[string]string{SettingHistory: ValueDefault}); err != nil || info.HistoryDays != 90 || len(info.Custom) != 0 {
		t.Fatalf("reset = %+v, %v", info, err)
	}
	// The time of the last clean-up is no setting.
	_, _ = Run(ctx, f.s, now)
	if info, _ = Read(ctx, f.s); len(info.Custom) != 0 {
		t.Fatalf("custom = %v", info.Custom)
	}
}

func TestInvalidSettingsChangeNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := Set(ctx, f.s, map[string]string{SettingHistory: "30"}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []map[string]string{{"logs": "0"}, {"logs": "x"}, {"logs": "99999"}, {"nothing": "3"}, {"cache": "0"}, {"logs": "5", "history": "-1"}} {
		if _, err := Set(ctx, f.s, bad); err == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
	if info, _ := Read(ctx, f.s); info.LogDays != 14 || info.HistoryDays != 30 {
		t.Fatalf("a failed change changed settings: %+v", info)
	}
}

func TestRepeatsDoNotProtectAndPendingOnesStay(t *testing.T) {
	f := newFixture(t)
	f.run("first", "test", "", "failed", 200)
	f.run("again", "test", "", "passed", 200)
	f.run("waits", "slow", "", "failed", 200)
	f.run("later", "slow", "", "passed", 5)
	f.exec(`UPDATE runs SET repeat_of = 'first' WHERE id = 'again'`)
	f.exec(`UPDATE runs SET repeat_pending = 1 WHERE id = 'waits'`)
	f.hold("waits")
	f.clean()
	// The failed run is the latest of its recipe, which its repeat never is.
	if f.rows("runs", "id IN ('first', 'waits', 'later')") != 3 || f.rows("runs", "id = 'again'") != 0 {
		t.Fatal("the repeat stays or a run it depends on is gone")
	}
	if r, err := runs.Get(context.Background(), f.s, "first"); err != nil || r.Repeat != "" {
		t.Fatalf("run %+v, err %v", r, err)
	}
	f.exec(`UPDATE runs SET repeat_of = 'gone' WHERE id = 'later'`)
	if r, err := runs.Get(context.Background(), f.s, "later"); err != nil || r.RepeatOf != "gone" {
		t.Fatalf("run %+v, err %v", r, err)
	}
	if got, err := runs.FlakyTests(context.Background(), f.s, runs.FlakyFilter{}); err != nil || len(got) != 0 {
		t.Fatalf("flaky %+v, err %v", got, err)
	}
}

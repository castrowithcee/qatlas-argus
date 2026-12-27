package core

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func useTempDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	t.Setenv(DataDirEnv, dir)
	return dir
}

func countProjects(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.SQL().QueryRow("SELECT count(*) FROM projects").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFreshDatabaseHasProjectsTable(t *testing.T) {
	dir := useTempDir(t)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := os.Stat(filepath.Join(dir, dbFile)); err != nil {
		t.Fatal(err)
	}
	if n := countProjects(t, s); n != 0 {
		t.Fatalf("projects = %d, want 0", n)
	}
}

func TestNewDataDirIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows inherits the permissions of the user profile")
	}
	dir := useTempDir(t)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m := info.Mode().Perm(); m != 0o700 {
		t.Fatalf("mode = %o, want 700", m)
	}
}

func TestReopenChangesNothing(t *testing.T) {
	dir := useTempDir(t)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	err = s.Write(context.Background(), func(tx Tx) error {
		_, err := tx.ExecContext(context.Background(),
			"INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', '2026-01-01T00:00:00Z')")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if n := countProjects(t, s); n != 1 {
		t.Fatalf("projects = %d, want 1", n)
	}
	known, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	var versions int
	if err := s.SQL().QueryRow("SELECT count(*) FROM schema_migrations").Scan(&versions); err != nil || versions != len(known) {
		t.Fatalf("migrations = %d, err %v, want %d", versions, err, len(known))
	}
	if _, err := os.Stat(filepath.Join(dir, "backups")); err == nil {
		entries, _ := os.ReadDir(filepath.Join(dir, "backups"))
		if len(entries) != 0 {
			t.Fatalf("reopen made a backup: %v", entries)
		}
	}
}

func TestHigherMigrationIsRefused(t *testing.T) {
	useTempDir(t)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.SQL().Exec("INSERT INTO schema_migrations (version, name, applied_at) VALUES (99, 'future', '2026-01-01T00:00:00Z')")
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if s, err = OpenStore(); err == nil {
		s.Close()
		t.Fatal("database with an unknown newer migration was opened")
	}
}

// TestDatabaseBeforeRunsIsMigrated opens a database that only knows the projects, as the first release wrote
// it, and checks that its project stays and the runs table arrives.
func TestDatabaseBeforeRunsIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	first, err := fs.ReadFile(migrationFiles, "migrations/0001_projects.sql")
	if err != nil {
		t.Fatal(err)
	}
	old, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: fstest.MapFS{"0001_projects.sql": {Data: first}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.SQL().Exec("INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', '2026-01-01T00:00:00Z')")
	if cerr := old.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if n := countProjects(t, s); n != 1 {
		t.Fatalf("projects = %d, want 1", n)
	}
	var runs int
	if err := s.SQL().QueryRow("SELECT count(*) FROM runs").Scan(&runs); err != nil || runs != 0 {
		t.Fatalf("runs = %d, err %v", runs, err)
	}
}

// TestDatabaseBeforeQueueIsMigrated opens a database as the release with test runs wrote it and checks that its
// runs stay, that a queued run is possible and that the budget has a table.
func TestDatabaseBeforeQueueIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	for _, name := range []string{"0001_projects.sql", "0002_code_history.sql", "0003_runs.sql"} {
		b, err := fs.ReadFile(migrationFiles, "migrations/"+name)
		if err != nil {
			t.Fatal(err)
		}
		old[name] = &fstest.MapFile{Data: b}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, exit_code, log_path)
		VALUES ('a', 'p', 'check', 'just', '2026-01-01T00:00:00Z', 'failed', 3, '/x.log')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	var state, queued string
	var code int
	if err := s.SQL().QueryRow("SELECT state, exit_code, queued_at FROM runs WHERE id = 'a'").Scan(&state, &code, &queued); err != nil ||
		state != "failed" || code != 3 || queued != "2026-01-01T00:00:00Z" {
		t.Fatalf("run %q %d %q, err %v", state, code, queued, err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES ('b', 'p', 'check', 'just', 't', 'queued', '/y.log')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec("INSERT INTO budget (name, value) VALUES ('runs', 2)"); err != nil {
		t.Fatal(err)
	}
}

// TestDatabaseBeforeResultsIsMigrated opens a database as the release before the test results wrote it (with the
// queue), with a project and a run, and checks that both stay and the pattern and the results arrive.
func TestDatabaseBeforeResultsIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	for _, name := range []string{"0001_projects.sql", "0002_code_history.sql", "0003_runs.sql", "0004_queue.sql"} {
		b, err := fs.ReadFile(migrationFiles, "migrations/"+name)
		if err != nil {
			t.Fatal(err)
		}
		old[name] = &fstest.MapFile{Data: b}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', '2026-01-01T00:00:00Z');
		INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path) VALUES ('r', 'a', 'check', 'just', '2026-01-01T00:00:00Z', 'passed', '/x.log')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	p, err := s.FindProject(context.Background(), "demo")
	if err != nil || p.JUnit != "" {
		t.Fatalf("project %+v, err %v", p, err)
	}
	if p, err = s.SetJUnit(context.Background(), "demo", "out/*.xml"); err != nil || p.JUnit != "out/*.xml" {
		t.Fatalf("set: %+v, err %v", p, err)
	}
	var runs, results int
	if err := s.SQL().QueryRow("SELECT (SELECT count(*) FROM runs), (SELECT count(*) FROM run_results)").Scan(&runs, &results); err != nil || runs != 1 || results != 0 {
		t.Fatalf("runs %d, results %d, err %v", runs, results, err)
	}
}

// TestDatabaseBeforeCodeLimitsIsMigrated opens a database as the release before the code check wrote it, with a
// project, and checks that the project stays and the tables of limits, exceptions and the frozen list arrive.
func TestDatabaseBeforeCodeLimitsIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	old := fstest.MapFS{}
	for _, name := range []string{"0001_projects.sql", "0002_code_history.sql", "0003_runs.sql", "0004_queue.sql", "0005_results.sql"} {
		b, err := fs.ReadFile(migrationFiles, "migrations/"+name)
		if err != nil {
			t.Fatal(err)
		}
		old[name] = &fstest.MapFile{Data: b}
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec("INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', '2026-01-01T00:00:00Z')")
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if n := countProjects(t, s); n != 1 {
		t.Fatalf("projects = %d, want 1", n)
	}
	for _, q := range []string{
		"INSERT INTO code_limits (project_id, rule, value) VALUES ('a', 'lines-code', NULL)",
		"INSERT INTO code_exceptions (project_id, rule, key, value, reason) VALUES ('a', 'lines-code', 'x.go', 900, 'tables')",
		"INSERT INTO code_frozen (project_id, rule, key, value) VALUES ('a', 'lines-code', 'x.go', 900)",
	} {
		if _, err := s.SQL().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.RemoveProject(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.SQL().QueryRow(`SELECT (SELECT count(*) FROM code_limits) + (SELECT count(*) FROM code_exceptions) +
		(SELECT count(*) FROM code_frozen)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("entries left: %d, %v", n, err)
	}
}

func TestWriteRollsBackOnError(t *testing.T) {
	useTempDir(t)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	boom := context.Canceled
	err = s.Write(context.Background(), func(tx Tx) error {
		if _, err := tx.ExecContext(context.Background(),
			"INSERT INTO projects (id, name, path, created_at) VALUES ('a', 'demo', '/x', 't')"); err != nil {
			return err
		}
		return boom
	})
	if err == nil {
		t.Fatal("want error")
	}
	if n := countProjects(t, s); n != 0 {
		t.Fatalf("projects = %d after rollback, want 0", n)
	}
}

const (
	childEnv   = "QARGUS_TEST_CHILD"
	perProcess = 50
)

// TestMain doubles as the writer child of TestTwoProcessesWriteConcurrently and as the hidden command Git starts.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == GitCredentialCommand {
		os.Exit(credentialChild(os.Args[2]))
	}
	if id := os.Getenv(childEnv); id != "" {
		os.Exit(runChild(id))
	}
	os.Exit(m.Run())
}

func runChild(id string) int {
	s, err := OpenStore()
	if err != nil {
		println("open:", err.Error())
		return 1
	}
	defer s.Close()
	for i := range perProcess {
		key := id + "-" + strconv.Itoa(i)
		err := s.Write(context.Background(), func(tx Tx) error {
			var n int
			if err := tx.QueryRowContext(context.Background(), "SELECT count(*) FROM projects").Scan(&n); err != nil {
				return err
			}
			_, err := tx.ExecContext(context.Background(),
				"INSERT INTO projects (id, name, path, created_at) VALUES (?, ?, ?, 't')", key, key, "/"+key)
			return err
		})
		if err != nil {
			println("write:", err.Error())
			return 1
		}
	}
	return 0
}

func TestTwoProcessesWriteConcurrently(t *testing.T) {
	useTempDir(t)
	var cmds []*exec.Cmd
	var outs []*strings.Builder
	for _, id := range []string{"a", "b"} {
		out := &strings.Builder{}
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), childEnv+"="+id)
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cmds, outs = append(cmds, cmd), append(outs, out)
	}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("child %d: %v\n%s", i, err, outs[i])
		}
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if n := countProjects(t, s); n != 2*perProcess {
		t.Fatalf("projects = %d, want %d", n, 2*perProcess)
	}
}

// TestOlderDatabaseIsMigratedDirectly opens a database in the state of the first migration, with data, and
// expects the current schema to take it over.
func TestOlderDatabaseIsMigratedDirectly(t *testing.T) {
	dir := useTempDir(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	first, err := migrationFiles.ReadFile("migrations/0001_projects.sql")
	if err != nil {
		t.Fatal(err)
	}
	old, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{
		Migrations: fstest.MapFS{"0001_projects.sql": {Data: first}}, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('p1', 'shop', '/srv/shop', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err := s.SQL().QueryRow(`SELECT (SELECT count(*) FROM projects) + (SELECT count(*) FROM code_commits)`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("projects + commits = %d, %v", n, err)
	}
}

// TestRetentionMigrationTakesOverAnOlderDatabase opens a database in the state before the retention table, with
// a run, and expects the current schema to keep the run and add the table.
func TestRetentionMigrationTakesOverAnOlderDatabase(t *testing.T) {
	dir := useTempDir(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	all, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	older := fstest.MapFS{}
	for _, e := range all {
		if e.Name() >= "0017" {
			continue
		}
		b, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		older[e.Name()] = &fstest.MapFile{Data: b}
	}
	old, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: older, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.SQL().Exec(`INSERT INTO budget (name, value) VALUES ('runs', 3)`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err := s.SQL().QueryRow(`SELECT (SELECT count(*) FROM budget) + (SELECT count(*) FROM retention)`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("budget + retention rows = %d, %v", n, err)
	}
}

// TestCacheMigrationTakesOverAnOlderDatabase opens a database in the state before the table of cache use, with
// a retention setting, and expects the current schema to keep the setting and add the table.
func TestCacheMigrationTakesOverAnOlderDatabase(t *testing.T) {
	dir := useTempDir(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	all, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	older := fstest.MapFS{}
	for _, e := range all {
		if e.Name() >= "0018" {
			continue
		}
		b, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		older[e.Name()] = &fstest.MapFile{Data: b}
	}
	old, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: older, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.SQL().Exec(`INSERT INTO retention (name, value) VALUES ('logs', 3)`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err := s.SQL().QueryRow(`SELECT (SELECT count(*) FROM retention) + (SELECT count(*) FROM cache_use)`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("retention + cache_use rows = %d, %v", n, err)
	}
}

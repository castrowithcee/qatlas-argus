package core

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

// filesStore is a store whose run "r" has a folder with the files of the sizes.
func filesStore(t *testing.T, sizes map[string]int) *Store {
	t.Helper()
	s, err := OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.MakeRunFiles("r"); err != nil {
		t.Fatal(err)
	}
	for name, n := range sizes {
		writeSized(t, filepath.Join(s.RunFilesDir("r"), name), n)
	}
	return s
}

func writeSized(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, n), 0o600); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, at string) {
	t.Helper()
	if err := os.Symlink(target, at); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
}

func TestTrimRemovesTheLargestFilesFirst(t *testing.T) {
	s := filesStore(t, map[string]int{"small": 10, "sub/middle": 20, "large": 40})
	n, freed, err := s.TrimRunFiles(context.Background(), "r", 30)
	if err != nil || n != 1 || freed != 40 {
		t.Fatalf("removed %d, %d bytes, err %v", n, freed, err)
	}
	left, err := s.RunFileList(context.Background(), "r")
	if err != nil || len(left) != 2 || left[0].Name != filepath.Join("sub", "middle") || left[1].Name != "small" {
		t.Fatalf("left %+v, err %v", left, err)
	}
}

func TestLinksAreNeverFollowed(t *testing.T) {
	ctx := context.Background()
	s := filesStore(t, map[string]int{"own": 5})
	outside := t.TempDir()
	precious := filepath.Join(outside, "precious")
	writeSized(t, precious, 1<<20)
	link(t, outside, filepath.Join(s.RunFilesDir("r"), "to-dir"))
	link(t, precious, filepath.Join(s.RunFilesDir("r"), "to-file"))
	if list, err := s.RunFileList(ctx, "r"); err != nil || len(list) != 1 {
		t.Fatalf("list %+v, err %v", list, err)
	}
	if n, freed, err := s.TrimRunFiles(ctx, "r", 0); err != nil || n != 1 || freed != 5 {
		t.Fatalf("trim: %d, %d, %v", n, freed, err)
	}
	if err := s.RemoveEmptyRunFiles("r"); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveRunFiles("r"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatalf("the file outside: %v", err)
	}

}

func TestAFolderOfARunReplacedByALinkIsNotFollowed(t *testing.T) {
	ctx := context.Background()
	s := filesStore(t, nil)
	outside := t.TempDir()
	precious := filepath.Join(outside, "precious")
	writeSized(t, precious, 1<<20)
	if err := os.Remove(s.RunFilesDir("r")); err != nil {
		t.Fatal(err)
	}
	link(t, outside, s.RunFilesDir("r"))
	if s.HasRunFiles("r") {
		t.Fatal("a link counts as the folder of a run")
	}
	if n, _, err := s.TrimRunFiles(ctx, "r", 0); err != nil || n != 0 {
		t.Fatalf("trim through a link: %d, %v", n, err)
	}
	if u, err := s.Usage(ctx); err != nil || u.Files >= 1<<20 { // the link itself counts
		t.Fatalf("usage counted through a link: %+v, %v", u, err)
	}
	if err := s.RemoveRunFiles("r"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(s.RunFilesDir("r")); !os.IsNotExist(err) {
		t.Fatalf("the link stays: %v", err)
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatalf("the file outside: %v", err)
	}
}

func TestUsageCountsEachKind(t *testing.T) {
	s := filesStore(t, map[string]int{"f": 7})
	writeSized(t, filepath.Join(s.Dir(), "logs", "r.log"), 3)
	writeSized(t, filepath.Join(s.CachesDir(), "p", "c"), 5)
	writeSized(t, filepath.Join(s.Dir(), "mirrors", "p.git", "m"), 2)
	writeSized(t, filepath.Join(s.WorkDir("r"), "w"), 4)
	u, err := s.Usage(context.Background())
	if err != nil || u.Logs != 3 || u.Files != 7 || u.Caches != 5 || u.Repos != 6 || u.Database == 0 || u.Total() != 21+u.Database {
		t.Fatalf("usage %+v, err %v", u, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Usage(ctx); err == nil {
		t.Fatal("a cancelled usage gave a result")
	}
}

// TestDatabaseBeforeRunFilesIsMigrated opens a database as the release before the files of runs wrote it and
// checks that its runs stay, with no files removed.
func TestDatabaseBeforeRunFilesIsMigrated(t *testing.T) {
	dir := useTempDir(t)
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, e := range entries {
		if e.Name() >= "0024" {
			continue
		}
		b, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		old[e.Name()] = &fstest.MapFile{Data: b}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: old, Label: "qargus"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES ('a', 'p', 'check', 'just', '2026-01-01T00:00:00Z', 'passed', '/x.log')`)
	if cerr := db.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	var files, bytes int
	if err := s.SQL().QueryRow(`SELECT files_removed, files_removed_bytes FROM runs WHERE id = 'a'`).Scan(&files, &bytes); err != nil || files != 0 || bytes != 0 {
		t.Fatalf("%d, %d, %v", files, bytes, err)
	}
	if got := s.FilesLimit(context.Background()); got != DefaultFilesMB<<20 {
		t.Fatalf("limit %d", got)
	}
}

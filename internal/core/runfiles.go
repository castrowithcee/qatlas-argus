package core

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/castrowithcee/qatlas-kit/fileretry"
)

// The size limit of the folder of one run, a setting of the retention: its name, which is stored in the table of
// the retention, and its default in MB.
const (
	SettingFiles   = "files"
	DefaultFilesMB = 200
)

// FilesDir is the directory below the data directory that holds one folder of files for each run.
func (s *Store) FilesDir() string { return filepath.Join(s.dir, "files") }

// RunFilesDir is the folder of the files of the run with the id. The ID comes from the database, never from a
// user's input.
func (s *Store) RunFilesDir(runID string) string { return filepath.Join(s.FilesDir(), runID) }

// FilesLimit is the size in bytes the folder of one run may keep.
func (s *Store) FilesLimit(ctx context.Context) int64 {
	mb := int64(DefaultFilesMB)
	err := s.SQL().QueryRowContext(ctx, `SELECT value FROM retention WHERE name = ?`, SettingFiles).Scan(&mb)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		mb = DefaultFilesMB
	}
	return mb << 20
}

// MakeRunFiles creates the folder of the run, readable only by the user.
func (s *Store) MakeRunFiles(runID string) error {
	if err := os.MkdirAll(s.FilesDir(), 0o700); err != nil {
		return err
	}
	return os.Mkdir(s.RunFilesDir(runID), 0o700)
}

// isDir reports whether path is a directory itself, not a link to one.
func isDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// HasRunFiles reports whether the run has a folder. A link in the place of the folder, or of the directory that
// holds the folders, is none: the files of a run are never looked for behind a link.
func (s *Store) HasRunFiles(runID string) bool {
	return runID != "" && isDir(s.FilesDir()) && isDir(s.RunFilesDir(runID))
}

// RunFileEntries are the names found where the folders of the runs are.
func (s *Store) RunFileEntries() []string {
	if !isDir(s.FilesDir()) {
		return nil
	}
	entries, _ := os.ReadDir(s.FilesDir())
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names
}

// RunFile is a regular file in the folder of a run.
type RunFile struct {
	// Name is the path below the folder with the separator of the system, as it is on disk.
	Name  string
	Bytes int64
}

// RunFileList lists the regular files of the folder of the run, the largest first. Links are neither listed nor
// followed. A run without a folder has none.
func (s *Store) RunFileList(ctx context.Context, runID string) ([]RunFile, error) {
	if !s.HasRunFiles(runID) {
		return nil, ctx.Err()
	}
	dir := s.RunFilesDir(runID)
	var files []RunFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		info, ierr := d.Info()
		rel, rerr := filepath.Rel(dir, path)
		if ierr == nil && rerr == nil {
			files = append(files, RunFile{Name: rel, Bytes: info.Size()})
		}
		return nil
	})
	slices.SortFunc(files, func(a, b RunFile) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Name, b.Name)) })
	return files, err
}

// TrimRunFiles removes the largest files of the folder of the run until it is within limit bytes, and returns how
// many it removed and their size. A file that cannot be removed is passed over; its error is returned at the end.
func (s *Store) TrimRunFiles(ctx context.Context, runID string, limit int64) (int, int64, error) {
	files, err := s.RunFileList(ctx, runID)
	if err != nil {
		return 0, 0, err
	}
	var total int64
	for _, f := range files {
		total += f.Bytes
	}
	if total <= limit {
		return 0, 0, nil
	}
	// A root refuses every path that leaves the folder, also through a link put there since the list was made.
	root, err := s.openRunFiles(runID)
	if err != nil {
		return 0, 0, err
	}
	defer root.Close()
	var n int
	var freed int64
	var errs []error
	for _, f := range files {
		if total <= limit || ctx.Err() != nil {
			break
		}
		err := fileretry.Do(func() error { return root.Remove(f.Name) }, fileretry.Options{Transient: fileretry.Transient})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		n, freed, total = n+1, freed+f.Bytes, total-f.Bytes
	}
	return n, freed, errors.Join(append(errs, ctx.Err())...)
}

// openRunFiles opens the folder of the run as a root, and refuses one that is a link.
func (s *Store) openRunFiles(runID string) (*os.Root, error) {
	before, err := os.Lstat(s.RunFilesDir(runID))
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(s.RunFilesDir(runID))
	if err != nil {
		return nil, err
	}
	if after, err := root.Stat("."); err != nil || !before.IsDir() || !os.SameFile(before, after) {
		_ = root.Close()
		return nil, errors.Join(errors.New("the folder of the run is not a directory"), err)
	}
	return root, nil
}

// RemoveRunFiles removes the folder of the run, or the link in its place. A run without one is not an error.
func (s *Store) RemoveRunFiles(runID string) error {
	if runID == "" || !isDir(s.FilesDir()) {
		return nil
	}
	return s.RemoveOwn(s.RunFilesDir(runID))
}

// RemoveEmptyRunFiles removes the folder of the run if it holds nothing but directories.
func (s *Store) RemoveEmptyRunFiles(runID string) error {
	if !s.HasRunFiles(runID) {
		return nil
	}
	errKept := errors.New("kept")
	err := filepath.WalkDir(s.RunFilesDir(runID), func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return errKept
		}
		return nil
	})
	if errors.Is(err, errKept) {
		return nil
	}
	return s.RemoveRunFiles(runID)
}

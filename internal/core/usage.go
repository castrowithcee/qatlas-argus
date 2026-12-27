package core

import (
	"context"
	"io/fs"
	"path/filepath"
)

// Usage is the space the data of qargus takes, in bytes, by kind.
type Usage struct {
	Logs     int64
	Files    int64 // the folders of the files of runs
	Caches   int64
	Repos    int64 // the mirrors and the checkouts of runs
	Database int64 // the database with its WAL files
}

// Total is the sum of all kinds.
func (u Usage) Total() int64 { return u.Logs + u.Files + u.Caches + u.Repos + u.Database }

// Usage measures the data of qargus. It walks whole trees, so a caller that must stay responsive runs it in the
// background and cancels ctx to give up. What cannot be read counts as nothing.
func (s *Store) Usage(ctx context.Context) (Usage, error) {
	var u Usage
	db := filepath.Join(s.dir, dbFile)
	for _, p := range []struct {
		sum   *int64
		paths []string
	}{
		{&u.Logs, []string{filepath.Join(s.dir, "logs")}},
		{&u.Files, []string{s.FilesDir()}},
		{&u.Caches, []string{s.CachesDir()}},
		{&u.Repos, []string{filepath.Join(s.dir, "mirrors"), filepath.Join(s.dir, "work")}},
		{&u.Database, []string{db, db + "-wal", db + "-shm"}},
	} {
		for _, path := range p.paths {
			n, err := TreeSize(ctx, path)
			if err != nil {
				return Usage{}, err
			}
			*p.sum += n
		}
	}
	return u, nil
}

// TreeSize is the number of bytes of the file or of the tree below the directory. Links count as themselves and
// are never followed; what cannot be read counts as nothing. The only error is that of ctx.
func TreeSize(ctx context.Context, path string) (int64, error) {
	var n int64
	err := filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n, err
}

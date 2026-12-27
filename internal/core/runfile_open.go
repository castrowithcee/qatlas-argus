package core

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// OpenRunFile opens a regular file of the folder of the run for reading; name is its path below the folder with "/",
// as it comes from outside. A name that leaves the folder, leads through a link or names something else than a
// regular file is refused with an error that wraps fs.ErrNotExist.
func (s *Store) OpenRunFile(runID, name string) (*os.File, fs.FileInfo, error) {
	refused := fmt.Errorf("%w: the run has no file %q", fs.ErrNotExist, name)
	if !fs.ValidPath(name) || name == "." || !s.HasRunFiles(runID) {
		return nil, nil, refused
	}
	root, err := s.openRunFiles(runID)
	if err != nil {
		return nil, nil, errors.Join(refused, err)
	}
	defer root.Close()
	parts := strings.Split(name, "/")
	var before fs.FileInfo
	for i := range parts {
		before, err = root.Lstat(filepath.Join(parts[:i+1]...))
		if err != nil || (i < len(parts)-1 && !before.IsDir()) || (i == len(parts)-1 && !before.Mode().IsRegular()) {
			return nil, nil, refused
		}
	}
	// Without O_NONBLOCK a FIFO put there since would hold the open for good.
	f, err := root.OpenFile(filepath.Join(parts...), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, errors.Join(refused, err)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(before, info) {
		_ = f.Close()
		return nil, nil, errors.Join(refused, err)
	}
	return f, info, nil
}

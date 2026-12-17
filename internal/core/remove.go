package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RemoveOwn removes the file or directory at path, but only if it lies at least two levels below the data
// directory once the links of its parent are resolved; anything else is ErrInvalid. A link at path is removed
// itself and never followed. A missing path is not an error. It repeats the removal where Windows holds a file
// for a moment.
func (s *Store) RemoveOwn(path string) error {
	root, err := filepath.EvalSymlinks(s.dir)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(filepath.Clean(path)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	target := filepath.Join(parent, filepath.Base(path))
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) ||
		!strings.ContainsRune(rel, filepath.Separator) {
		return fmt.Errorf("%w: %q is not inside the data directory", ErrInvalid, path)
	}
	return s.removeDir(target)
}

// PruneMirrors drops the records of removed checkouts from every mirror.
func (s *Store) PruneMirrors(ctx context.Context) error {
	paths, _ := filepath.Glob(filepath.Join(s.dir, "mirrors", "*.git"))
	var errs []error
	for _, m := range paths {
		errs = append(errs, s.pruneMirror(ctx, strings.TrimSuffix(filepath.Base(m), ".git")))
	}
	return errors.Join(errs...)
}

package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/castrowithcee/qatlas-kit/filelock"
	"github.com/castrowithcee/qatlas-kit/fileretry"
)

// WorkDir is the directory of the checkout of the run with the id; it lives in the data directory, never in a
// project.
func (s *Store) WorkDir(id string) string { return filepath.Join(s.dir, "work", id) }

// lockMirror takes the lock of the mirror of the project, across processes, so that concurrent runs of one
// project neither fetch into it nor change its list of checkouts at the same time. It returns the release.
func (s *Store) lockMirror(p Project) (func(), error) {
	path := s.MirrorDir(p) + ".lock"
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := filelock.Lock(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() { _ = filelock.Unlock(f); _ = f.Close() }, nil
}

// Checkout makes dir, which must not exist, a clean directory on exactly commit: it checks that commit is on a
// branch or tag of the remote (see EnsureCommit) and checks it out from the mirror as a detached worktree.
// Hooks, filters from outside the mirror and submodule fetches do not run. Remove the directory with
// RemoveCheckout.
func (s *Store) Checkout(ctx context.Context, p Project, remote, commit, dir string) error {
	return s.checkout(ctx, p, remote, commit, dir, func(string) (string, error) { return strings.ToLower(commit), nil })
}

// checkout is Checkout of what at makes of the mirror, which holds commit then.
func (s *Store) checkout(ctx context.Context, p Project, remote, commit, dir string, at func(mirror string) (string, error)) error {
	unlock, err := s.lockMirror(p)
	if err != nil {
		return err
	}
	defer unlock()
	mirror, err := s.ensureCommit(ctx, p, remote, commit)
	if err != nil {
		return err
	}
	id, err := at(mirror)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	if _, err := Git(ctx, mirror, "worktree", "add", "-q", "--detach", "--", dir, id); err != nil {
		_ = s.removeDir(dir)
		_, _ = Git(ctx, mirror, "worktree", "prune")
		return fmt.Errorf("cannot check out commit %s: %s", commit, gitReason(err))
	}
	return nil
}

// RemoveCheckout removes the directory of a checkout of a project and the mirror's record of it. It repeats the
// removal where Windows holds a file for a moment. A missing directory is not an error.
func (s *Store) RemoveCheckout(ctx context.Context, projectID, dir string) error {
	return errors.Join(s.removeDir(dir), s.pruneMirror(ctx, projectID))
}

// pruneMirror drops the records of removed checkouts from the mirror of the project, if it has one.
func (s *Store) pruneMirror(ctx context.Context, projectID string) error {
	p := Project{ID: projectID}
	if _, err := os.Stat(s.MirrorDir(p)); err != nil {
		return nil
	}
	unlock, err := s.lockMirror(p)
	if err != nil {
		return err
	}
	defer unlock()
	_, err = Git(ctx, s.MirrorDir(p), "worktree", "prune")
	return err
}

func (s *Store) removeDir(dir string) error {
	return fileretry.Do(func() error { return os.RemoveAll(dir) }, fileretry.Options{Transient: fileretry.Transient})
}

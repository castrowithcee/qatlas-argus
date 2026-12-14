package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// DefaultRemote is the remote a project is tested from unless it names another.
const DefaultRemote = "origin"

var (
	commitID   = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	remoteName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
)

// MirrorDir is the bare repository that mirrors the branches and tags of the remote of a project.
func (s *Store) MirrorDir(p Project) string { return filepath.Join(s.dir, "mirrors", p.ID+".git") }

// EnsureCommit fetches the branches and tags of the remote (empty means DefaultRemote) of the project into its
// mirror and returns the mirror's directory once commit, a full ID, is reachable from one of them. Any other
// commit, such as one only a fork or a pull request holds, is rejected as ErrInvalid. The project is only read.
func (s *Store) EnsureCommit(ctx context.Context, p Project, remote, commit string) (string, error) {
	commit = strings.ToLower(commit)
	if !commitID.MatchString(commit) {
		return "", fmt.Errorf("%w: %q is not a full commit ID (40 or 64 hexadecimal characters)", ErrInvalid, commit)
	}
	if remote == "" {
		remote = DefaultRemote
	}
	if !remoteName.MatchString(remote) || strings.Contains(remote, "..") {
		return "", fmt.Errorf("%w: %q is not a usable remote name", ErrInvalid, remote)
	}
	url, err := Git(ctx, p.Path, "ls-remote", "--get-url", remote)
	url = strings.TrimSpace(url)
	if err != nil || url == "" || url == remote {
		return "", fmt.Errorf("%w: the project has no remote %q", ErrInvalid, remote)
	}
	if strings.HasPrefix(url, "-") {
		return "", fmt.Errorf("%w: the URL of remote %q is not usable", ErrInvalid, remote)
	}
	if strings.HasPrefix(url, ".") { // a relative path counts from the project, not from the mirror
		url = filepath.Join(p.Path, url)
	}
	mirror := s.MirrorDir(p)
	if err := os.MkdirAll(filepath.Dir(mirror), 0o700); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(mirror, "HEAD")); err != nil {
		if _, err := Git(ctx, filepath.Dir(mirror), "init", "--bare", "-q", mirror); err != nil {
			return "", fmt.Errorf("cannot create the mirror: %w", err)
		}
	}
	if _, err := Git(ctx, mirror, "fetch", "-q", "--no-tags", "--prune", "--force", "--", url,
		"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			line, _, _ := strings.Cut(strings.TrimSpace(string(ee.Stderr)), "\n")
			return "", fmt.Errorf("cannot fetch remote %q: %s", remote, line)
		}
		return "", fmt.Errorf("cannot fetch remote %q: %w", remote, err)
	}
	out, err := Git(ctx, mirror, "for-each-ref", "--count=1", "--format=%(refname)", "--contains", commit,
		"refs/heads", "refs/tags")
	if err != nil || strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("%w: commit %s is on no branch or tag of remote %q; only commits of the project's own repository are tested",
			ErrInvalid, commit, remote)
	}
	return mirror, nil
}

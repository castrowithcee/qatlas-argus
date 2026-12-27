package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DefaultRemote is the remote a project is tested from unless it names another.
const DefaultRemote = "origin"

// NotOnRemote is the part of the refusal of EnsureCommit by which a client of the service knows that a host did not
// find the commit on the remote.
const NotOnRemote = "is on no branch or tag of remote"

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
	unlock, err := s.lockMirror(p)
	if err != nil {
		return "", err
	}
	defer unlock()
	return s.ensureCommit(ctx, p, remote, commit)
}

func checkRemoteName(remote string) error {
	if !remoteName.MatchString(remote) || strings.Contains(remote, "..") {
		return fmt.Errorf("%w: %q is not a usable remote name", ErrInvalid, remote)
	}
	return nil
}

// ensureCommit is EnsureCommit for a caller that holds the lock of the mirror.
func (s *Store) ensureCommit(ctx context.Context, p Project, remote, commit string) (string, error) {
	commit = strings.ToLower(commit)
	if !commitID.MatchString(commit) {
		return "", fmt.Errorf("%w: %q is not a full commit ID (40 or 64 hexadecimal characters)", ErrInvalid, commit)
	}
	if remote == "" {
		remote = DefaultRemote
	}
	if err := checkRemoteName(remote); err != nil {
		return "", err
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
	if err := s.fetchMirror(ctx, p, remote, url, mirror); err != nil {
		return "", err
	}
	out, err := Git(ctx, mirror, "for-each-ref", "--count=1", "--format=%(refname)", "--contains", commit,
		"refs/heads", "refs/tags")
	if err != nil || strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("%w: commit %s %s %q; only commits of the project's own repository are tested",
			ErrInvalid, commit, NotOnRemote, remote)
	}
	return mirror, nil
}

// fetchMirror updates the branches and tags of the mirror through the Git access for the remote or, when there is none,
// from its URL.
func (s *Store) fetchMirror(ctx context.Context, p Project, remote, url, mirror string) error {
	refs := []string{"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"}
	fetch := []string{"fetch", "-q", "--no-tags", "--prune", "--force"}
	access, err := s.accessFor(ctx, p, remote)
	if err != nil {
		return fmt.Errorf("cannot fetch remote %q: %w", remote, err)
	}
	if access.State != GitAccessNone {
		if _, err := s.accessGit(ctx, access.Access, mirror, access.URL, fetch, refs); err != nil {
			return fmt.Errorf("cannot fetch remote %q: %w", remote, err)
		}
		return nil
	}
	var args []string
	if !strings.Contains(url, "=") {
		// The project has resolved insteadOf already; its longest match, the URL itself, keeps Git from doing it again.
		args = []string{"-c", "url." + url + ".insteadOf=" + url}
	}
	args = append(append(append(args, fetch...), "--", url), refs...)
	if _, err := gitRemote(ctx, p.Path, mirror, args...); err != nil {
		return fmt.Errorf("cannot fetch remote %q: %s", remote, remoteReason(ctx, p, remote, url, err))
	}
	return nil
}

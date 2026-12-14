package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// fileURL makes a file:// URL of a local path, also on Windows.
func fileURL(dir string) string { return "file:///" + strings.TrimLeft(filepath.ToSlash(dir), "/") }

// mirrorSetup builds a bare remote with a branch commit and a tag commit and a project cloned from it.
func mirrorSetup(t *testing.T) (s *Store, p Project, remote, branch, tag string) {
	t.Helper()
	var err error
	s, err = OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	work := t.TempDir()
	testgit.Init(t, work)
	testgit.Commit(t, work, "one", map[string]string{"a.txt": "1"})
	testgit.Run(t, work, "tag", "v1")
	tag = testgit.Head(t, work)
	testgit.Run(t, work, "checkout", "-q", "-b", "feature")
	testgit.Commit(t, work, "two", map[string]string{"a.txt": "2"})
	branch = testgit.Head(t, work)
	remote = filepath.Join(t.TempDir(), "remote.git")
	testgit.Run(t, work, "init", "-q", "--bare", remote)
	testgit.Run(t, work, "push", "-q", remote, "main", "feature", "v1")
	project := t.TempDir()
	testgit.Init(t, project)
	testgit.Run(t, project, "remote", "add", "origin", fileURL(remote))
	p, err = s.AddProject(context.Background(), project, "shop")
	if err != nil {
		t.Fatal(err)
	}
	return s, p, remote, branch, tag
}

func TestEnsureCommitAcceptsBranchAndTagAndLeavesProjectAlone(t *testing.T) {
	s, p, _, branch, tag := mirrorSetup(t)
	before := snapshot(t, p.Path)
	for _, c := range []string{branch, tag, strings.ToUpper(branch)} {
		dir, err := s.EnsureCommit(context.Background(), p, "", c)
		if err != nil || dir != s.MirrorDir(p) {
			t.Fatalf("commit %s: %q, %v", c, dir, err)
		}
	}
	if after := snapshot(t, p.Path); after != before {
		t.Fatalf("project changed:\n%s\nvs\n%s", before, after)
	}
}

// snapshot lists every path under dir with its size and the modification time of files, .git included.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(path + " " + info.ModTime().String() + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestEnsureCommitRejectsForeignCommits(t *testing.T) {
	s, p, remote, _, _ := mirrorSetup(t)
	// A commit only a fork holds, and one only under refs/pull/*.
	fork := t.TempDir()
	testgit.Run(t, fork, "clone", "-q", fileURL(remote), ".")
	testgit.Commit(t, fork, "foreign", map[string]string{"f.txt": "x"})
	foreign := testgit.Head(t, fork)
	testgit.Run(t, fork, "push", "-q", remote, "HEAD:refs/pull/1/head")
	pull := foreign
	testgit.Commit(t, fork, "fork only", map[string]string{"g.txt": "y"})
	forkOnly := testgit.Head(t, fork)
	for _, c := range []string{pull, forkOnly} {
		_, err := s.EnsureCommit(context.Background(), p, "origin", c)
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "own repository") {
			t.Fatalf("commit %s: %v", c, err)
		}
	}
}

func TestEnsureCommitRejectsBadValues(t *testing.T) {
	s, p, _, branch, _ := mirrorSetup(t)
	for _, c := range []string{"", "abc", branch[:39], branch + "0", "-" + branch[1:], strings.Repeat("g", 40), "--all"} {
		if _, err := s.EnsureCommit(context.Background(), p, "", c); !errors.Is(err, ErrInvalid) {
			t.Errorf("commit %q: %v", c, err)
		}
	}
	for _, r := range []string{"-x", "--upload-pack=x", "a..b", "a b", "missing"} {
		if _, err := s.EnsureCommit(context.Background(), p, r, branch); !errors.Is(err, ErrInvalid) {
			t.Errorf("remote %q: %v", r, err)
		}
	}
	testgit.Run(t, p.Path, "remote", "add", "dash", "--", "--evil")
	if _, err := s.EnsureCommit(context.Background(), p, "dash", branch); !errors.Is(err, ErrInvalid) {
		t.Errorf("dash URL: %v", err)
	}
}

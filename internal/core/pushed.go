package core

import (
	"context"
	"fmt"
	"strings"
)

// The reasons a project directory has no commit that a host could test. Each wraps ErrNoPushedCommit, which names
// what to do.
var (
	ErrNoPushedCommit = fmt.Errorf("%w: commit and push first", ErrInvalid)
	ErrNotCommitted   = fmt.Errorf("%w: there are changes that are not committed", ErrNoPushedCommit)
	ErrNotPushed      = fmt.Errorf("%w: the commit is not pushed", ErrNoPushedCommit)
	ErrNoGit          = fmt.Errorf("%w: the project directory is not under Git", ErrNoPushedCommit)
)

// ErrSubdirectory refuses a project that is a folder inside its repository. It does not wrap ErrNoPushedCommit, as
// no commit helps: a run of a commit takes its recipes from the root of the checkout.
var ErrSubdirectory = fmt.Errorf("%w: the project directory is a folder inside its repository, but a run of a commit takes "+
	"the recipes of the root; run it on this machine or register the root of the repository as the project", ErrInvalid)

// PushedCommit is the commit the project directory stands on, once nothing in its repository differs from it,
// untracked files included and ignored ones not, and a remote-tracking branch of the remote of the project or a tag
// holds it. It only reads what is there and asks no server.
func PushedCommit(ctx context.Context, p Project) (string, error) {
	// ls-files is empty for a directory that a repository around it does not hold.
	if out, err := Git(ctx, p.Path, "ls-files", "--", "."); err != nil || out == "" {
		return "", ErrNoGit
	}
	if prefix, err := Git(ctx, p.Path, "rev-parse", "--show-prefix"); err != nil || strings.TrimSpace(prefix) != "" {
		return "", ErrSubdirectory
	}
	status, err := Git(ctx, p.Path, "status", "--porcelain", "--untracked-files=normal", "--ignore-submodules=none")
	if err != nil {
		return "", fmt.Errorf("%w: git status: %s", ErrNoGit, gitReason(err))
	}
	head, err := Git(ctx, p.Path, "rev-parse", "--verify", "-q", "HEAD^{commit}")
	if err != nil || status != "" {
		return "", ErrNotCommitted
	}
	head = strings.TrimSpace(head)
	remote := p.RemoteName()
	if err := checkRemoteName(remote); err != nil {
		return "", err
	}
	refs, err := Git(ctx, p.Path, "for-each-ref", "--count=1", "--format=%(refname)", "--contains", head,
		"refs/remotes/"+remote+"/", "refs/tags/")
	if err != nil || strings.TrimSpace(refs) == "" {
		return "", fmt.Errorf("%w to remote %q", ErrNotPushed, remote)
	}
	return head, nil
}

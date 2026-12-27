package core

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// Target is the branch of the remote a commit is merged with before it is tested.
type Target struct {
	Branch string
	// Commit is the full ID of the state of the branch to merge with, which the branch must hold; empty means its
	// tip.
	Commit string
}

// Merge is what CheckoutMerged did.
type Merge struct {
	// Target is the commit of the target branch.
	Target string
	// Conflict is empty for a merge that worked, else the text for the log with the files in conflict; the
	// directory then holds the commit on its own.
	Conflict string
}

var branchName = regexp.MustCompile(`^[A-Za-z0-9._/+@-]+$`)

// checkBranchName accepts the characters a pattern for a branch may have besides the wildcard.
func checkBranchName(name string) error {
	if !branchName.MatchString(name) || strings.HasPrefix(name, "-") || strings.Contains(name, "..") {
		return fmt.Errorf("%w: %q is not a usable branch name: use letters, digits and . _ / + @ -", ErrInvalid, name)
	}
	return nil
}

// CheckoutMerged is Checkout of commit merged with target. The target must be a branch of the remote, never a tag
// or a commit. Where one of the two already holds the other, the one further ahead is checked out as it is. The
// merge is known only to the mirror: the project, its branches and the remote stay as they are.
func (s *Store) CheckoutMerged(ctx context.Context, p Project, remote, commit string, target Target, dir string) (Merge, error) {
	if err := checkBranchName(target.Branch); err != nil {
		return Merge{}, err
	}
	var m Merge
	err := s.checkout(ctx, p, remote, commit, dir, func(mirror string) (at string, err error) {
		at, m, err = mergeTarget(ctx, mirror, cmp.Or(remote, DefaultRemote), strings.ToLower(commit), target)
		return at, err
	})
	return m, err
}

// mergeTarget returns the commit to check out for commit merged with target, for a caller that holds the lock of
// the mirror and has just fetched it.
func mergeTarget(ctx context.Context, mirror, remote, commit string, target Target) (string, Merge, error) {
	tip, err := targetCommit(ctx, mirror, remote, target)
	if err != nil {
		return "", Merge{}, err
	}
	m := Merge{Target: tip}
	base, err := Git(ctx, mirror, "merge-base", tip, commit)
	switch base = strings.TrimSpace(base); {
	case exitCode(err) == 1:
		return "", m, fmt.Errorf("%w: commit %s has no history in common with branch %q of remote %q", ErrInvalid, commit, target.Branch, remote)
	case err != nil:
		return "", m, fmt.Errorf("cannot compare commit %s with branch %q: %s", commit, target.Branch, gitReason(err))
	case base == tip:
		return commit, m, nil
	case base == commit:
		return tip, m, nil
	}
	env, err := mergeEnv(ctx, mirror)
	if err != nil {
		return "", m, err
	}
	out, err := gitEnv(ctx, mirror, env, "-c", "core.attributesFile="+os.DevNull, "-c", "core.quotePath=false",
		"merge-tree", "--write-tree", "--name-only", tip, commit)
	tree, rest, _ := strings.Cut(out, "\n")
	switch {
	case exitCode(err) == 1 && commitID.MatchString(tree):
		m.Conflict = fmt.Sprintf("commit %s cannot be merged with branch %s at %s; the files in conflict, then the messages of Git:\n%s",
			commit, target.Branch, tip, strings.TrimSpace(rest))
		return commit, m, nil
	case exitCode(err) == 129: // how Git ends for an option it does not know
		return "", m, fmt.Errorf("%w: merging a commit with a target branch needs Git 2.38 or later", ErrInvalid)
	case err != nil:
		return "", m, fmt.Errorf("cannot merge commit %s with branch %q: %s", commit, target.Branch, gitReason(err))
	}
	// The order of the parents is that of a merge into the target branch. commit-tree neither signs nor runs hooks.
	merged, err := gitEnv(ctx, mirror, env, "commit-tree", tree, "-p", tip, "-p", commit, "-m",
		fmt.Sprintf("Merge commit %s into %s for a test", commit, target.Branch))
	if err != nil {
		return "", m, fmt.Errorf("cannot record the merge of commit %s with branch %q: %s", commit, target.Branch, gitReason(err))
	}
	return strings.TrimSpace(merged), m, nil
}

// exitCode is the code a failed command ended with, or 0 for any other error and for none.
func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return 0
}

// targetCommit is the commit of target in the mirror.
func targetCommit(ctx context.Context, mirror, remote string, target Target) (string, error) {
	// show-ref takes the exact name of a ref only, so no tag, commit ID or expression such as "main~1" passes.
	out, err := Git(ctx, mirror, "show-ref", "--verify", "--hash", "--", "refs/heads/"+target.Branch)
	if err != nil {
		return "", fmt.Errorf("%w: remote %q has no branch %q to merge with", ErrInvalid, remote, target.Branch)
	}
	tip := strings.TrimSpace(out)
	if target.Commit == "" {
		return tip, nil
	}
	want := strings.ToLower(target.Commit)
	if !commitID.MatchString(want) {
		return "", fmt.Errorf("%w: %q is not a full commit ID (40 or 64 hexadecimal characters)", ErrInvalid, target.Commit)
	}
	if _, err := Git(ctx, mirror, "merge-base", "--is-ancestor", want, tip); err != nil {
		return "", fmt.Errorf("%w: commit %s is not on branch %q of remote %q", ErrInvalid, want, target.Branch, remote)
	}
	return want, nil
}

// mergeEnv keeps everything but the two commits out of a merge: the configuration of the user and the system,
// which may name merge drivers, and the attributes, also those in the repository, which choose them. The
// identity is that of qargus.
func mergeEnv(ctx context.Context, mirror string) ([]string, error) {
	empty, err := Git(ctx, mirror, "hash-object", "-t", "tree", "--stdin") // the standard input is empty
	if err != nil {
		return nil, fmt.Errorf("cannot prepare a merge: %s", gitReason(err))
	}
	env := []string{"LC_ALL=C", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_COUNT=0", "GIT_CONFIG_PARAMETERS=",
		"GIT_ATTR_NOSYSTEM=1", "GIT_ATTR_SOURCE=" + strings.TrimSpace(empty)}
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		env = append(env, "GIT_"+who+"_NAME=qargus", "GIT_"+who+"_EMAIL=qargus@localhost", "GIT_"+who+"_DATE=")
	}
	return env, nil
}

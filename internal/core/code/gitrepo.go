package code

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// maxSubject bounds the stored subject of a commit, in runes.
const maxSubject = 200

// head is the commit a working tree stands on.
type head struct {
	id        string
	committed time.Time
	subject   string
}

// runGit runs a read-only Git command in dir: no network, no prompt, no file monitor program, no index refresh.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.fsmonitor=false", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	return string(out), err
}

// currentHead reads the commit of dir, which must be a clean Git working tree.
func currentHead(ctx context.Context, dir string) (head, error) {
	out, err := runGit(ctx, dir, "log", "-1", "--format=%H%x00%cI%x00%s", "HEAD")
	parts := strings.SplitN(strings.TrimRight(out, "\n"), "\x00", 3)
	if err != nil || len(parts) != 3 {
		return head{}, fmt.Errorf("%w: %q is no Git working tree with a commit", core.ErrInvalid, dir)
	}
	at, err := time.Parse(time.RFC3339, parts[1])
	if err != nil {
		return head{}, fmt.Errorf("%w: unreadable commit date %q", core.ErrInvalid, parts[1])
	}
	subject := []rune(strings.ToValidUTF8(parts[2], "�"))
	if len(subject) > maxSubject {
		subject = subject[:maxSubject]
	}
	out, err = runGit(ctx, dir, "status", "--porcelain", "-z")
	if err != nil {
		return head{}, fmt.Errorf("%w: cannot read the state of %q", core.ErrInvalid, dir)
	}
	if out != "" {
		return head{}, fmt.Errorf("%w: the working tree of %q has uncommitted or untracked changes; commit or stash them first",
			core.ErrInvalid, dir)
	}
	return head{id: parts[0], committed: at.UTC(), subject: string(subject)}, nil
}

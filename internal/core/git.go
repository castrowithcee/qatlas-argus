package core

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Git runs a Git command in dir and returns its standard output. It is the one way qargus calls Git: no hooks,
// no prompt, no file monitor program, no index refresh, and only the transports file, https and ssh (never
// "ext::"). Callers pass no value from outside that starts with "-" and validate it before.
func Git(ctx context.Context, dir string, args ...string) (string, error) {
	return gitEnv(ctx, dir, nil, args...)
}

func gitEnv(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	cmd := gitCommand(ctx, dir, args...)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.Output()
	return string(out), err
}

func gitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	pre := []string{
		"-c", "core.hooksPath=" + os.DevNull, "-c", "core.fsmonitor=false", "-c", "protocol.ext.allow=never",
		"-c", "fetch.recurseSubmodules=false", "-C", dir,
	}
	cmd := exec.CommandContext(ctx, "git", append(pre, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "GIT_ALLOW_PROTOCOL=file:https:ssh")
	return cmd
}

// gitReason is the first line Git printed to standard error for a failed command, or the error itself.
func gitReason(err error) string {
	if line, _, _ := strings.Cut(strings.TrimSpace(gitStderr(err)), "\n"); line != "" {
		return line
	}
	return err.Error()
}

// gitStderr is what Git printed to standard error for a failed command.
func gitStderr(err error) string {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return string(ee.Stderr)
	}
	return ""
}

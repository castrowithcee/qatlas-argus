package runs

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-kit/redact"
)

// statusTimeout is how long the status command of a project may run before it is ended; tests shorten it.
var statusTimeout = 30 * time.Second

// statusOutputMax is how much output of the status command is kept; the rest is dropped.
const statusOutputMax = 16 << 10

// statusVars are the variables the status command gets from the run; the same names of the environment of the
// process are replaced, so nothing from outside passes for them.
var statusVars = []string{"QARGUS_PROJECT", "QARGUS_RECIPE", "QARGUS_RUN", "QARGUS_COMMIT", "QARGUS_REMOTE_URL",
	"QARGUS_STATE", "QARGUS_EXIT_CODE", "QARGUS_DESCRIPTION", "QARGUS_TARGET_BRANCH", "QARGUS_TARGET_COMMIT"}

// secretName matches the names of environment variables whose values the output of the command must not show.
var secretName = regexp.MustCompile(`(?i)token|secret|passw|credential|api_?key|auth`)

// capWriter keeps the first max bytes written to it.
type capWriter struct {
	buf bytes.Buffer
	max int
}

func (w *capWriter) Write(p []byte) (int, error) {
	if room := w.max - w.buf.Len(); room > 0 {
		w.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

// statusDescription is the short text of the run for the status command.
func statusDescription(r Run) string {
	target := ""
	if r.TargetBranch != "" {
		target = fmt.Sprintf(", merged with %s at %s", r.TargetBranch, short(r.TargetCommit))
	}
	switch {
	case r.State == Running || r.State == Queued:
		return fmt.Sprintf("qargus: %s is running%s", r.Recipe, target)
	case r.Reason == ReasonMergeConflict:
		return fmt.Sprintf("qargus: %s failed, merge conflict with %s at %s", r.Recipe, r.TargetBranch, short(r.TargetCommit))
	}
	return fmt.Sprintf("qargus: %s %s in %s%s", r.Recipe, r.State, r.Duration(time.Now()).Round(time.Second), target)
}

// statusEnv is the environment of the status command: that of the process plus the variables of the run.
func statusEnv(r Run, remoteURL string) []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		drop := false
		for _, v := range statusVars {
			drop = drop || strings.EqualFold(name, v)
		}
		if !drop {
			env = append(env, kv)
		}
	}
	env = append(env, "QARGUS_PROJECT="+r.Project, "QARGUS_RECIPE="+r.Recipe, "QARGUS_RUN="+r.ID,
		"QARGUS_COMMIT="+r.Commit, "QARGUS_REMOTE_URL="+remoteURL, "QARGUS_STATE="+string(r.State),
		"QARGUS_DESCRIPTION="+statusDescription(r))
	if r.TargetBranch != "" {
		env = append(env, "QARGUS_TARGET_BRANCH="+r.TargetBranch, "QARGUS_TARGET_COMMIT="+r.TargetCommit)
	}
	if r.ExitCode != nil && r.State != Running {
		env = append(env, "QARGUS_EXIT_CODE="+strconv.Itoa(*r.ExitCode))
	}
	return env
}

// cleanOutput removes the secrets of the environment and the control characters from the output, so it is
// safe to show; it marks every line as the output of the status command.
func cleanOutput(out string) string {
	var rd redact.Redactor
	for _, kv := range os.Environ() {
		if name, val, ok := strings.Cut(kv, "="); ok && secretName.MatchString(name) {
			rd.Add(val)
		}
	}
	out = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, strings.ReplaceAll(rd.Apply(out), "\r\n", "\n"))
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line != "" {
			b.WriteString("qargus: status command: " + line + "\n")
		}
	}
	return b.String()
}

// runStatusCommand starts the program without a shell and without arguments in dir, ends it with its whole
// process tree after statusTimeout, and returns its output and why it failed, if it did.
func runStatusCommand(dir, program string, env []string) (string, error) {
	var out capWriter
	out.max = statusOutputMax
	cmd := exec.Command(program)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = dir, env, &out, &out
	cmd.WaitDelay = 2 * time.Second
	t, err := startTree(cmd, Limits{})
	if err != nil {
		return "", err
	}
	defer t.close()
	timer := time.AfterFunc(statusTimeout, func() { _ = t.kill() })
	err = cmd.Wait()
	if !timer.Stop() {
		err = fmt.Errorf("it ran longer than the time limit of %v", statusTimeout)
	}
	return out.buf.String(), err
}

// reportStatus calls the status command of the project of r, if r is a run on a commit and its project has
// one, with the state of r (queued only if the project asks for it), and writes what it printed to log. It
// reports whether the call failed. It never changes the run.
func reportStatus(s *core.Store, r Run, log io.Writer) (failed bool) {
	if r.Commit == "" {
		return false
	}
	projects, err := s.Projects(context.Background())
	if err != nil {
		return false
	}
	for _, p := range projects {
		if p.ID != r.ProjectID || p.StatusCommand == "" || r.State == Queued && !p.StatusQueued {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
		url := s.RemoteURL(ctx, p)
		cancel()
		out, err := runStatusCommand(s.Dir(), p.StatusCommand, statusEnv(r, url))
		msg := fmt.Sprintf("qargus: status command %s was called with the state %s\n", p.StatusCommand, r.State)
		if err != nil {
			msg += fmt.Sprintf("qargus: status command %s failed: %v\n", p.StatusCommand, err)
		}
		_, _ = io.WriteString(log, msg+cleanOutput(out))
		return err != nil
	}
	return false
}

// setNotice records the notice of a run, in place of one it has; it keeps the state and the exit code.
func setNotice(s *core.Store, id, code string) {
	_, _ = s.SQL().Exec(`UPDATE runs SET notice = ? WHERE id = ?`, code, id)
}

// reportAsync calls the status command with the state the run has now (queued or running) in the background,
// so the process of the run does not wait for it. Each call waits for the one before it, so the calls of a run
// arrive in the order of its states, and the report of the end waits for the last.
func (h *Handle) reportAsync() {
	if h.run.Commit == "" {
		return
	}
	r := h.Run()
	h.mu.Lock()
	prev, next := h.reported, make(chan struct{})
	h.reported = next
	h.mu.Unlock()
	go func() {
		defer close(next)
		if prev != nil {
			<-prev
		}
		h.report(r)
	}()
}

// reportEnd calls the status command with the state a run has just ended in, after the calls before it.
func (h *Handle) reportEnd(state State, code *int) {
	h.mu.Lock()
	prev, reason := h.reported, h.reason
	h.mu.Unlock()
	if prev != nil {
		<-prev
	}
	r := h.Run()
	r.State, r.ExitCode, r.Ended, r.Reason = state, code, time.Now(), reason
	h.report(r)
}

func (h *Handle) report(r Run) {
	if reportStatus(h.s, r, h.log) {
		setNotice(h.s, r.ID, NoticeStatusCommandFailed)
		h.mu.Lock()
		h.run.Notice = NoticeStatusCommandFailed
		h.mu.Unlock()
	}
}

// reportLost calls the status command for runs that were just marked lost; their owner is gone, so the log is
// opened again for the call.
func reportLost(s *core.Store, ids []string) {
	for _, id := range ids {
		r, err := getRun(context.Background(), s.SQL(), id)
		if err != nil || r.Commit == "" {
			continue
		}
		f, err := os.OpenFile(r.Log, os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			f = nil
		}
		var w io.Writer = io.Discard
		if f != nil {
			w = f
		}
		if reportStatus(s, r, w) {
			setNotice(s, id, NoticeStatusCommandFailed)
		}
		if f != nil {
			_ = f.Close()
		}
	}
}

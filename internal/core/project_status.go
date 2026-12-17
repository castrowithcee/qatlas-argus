package core

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

// checkStatusCommand accepts a program name or a path without arguments. The whole value names the program, a
// path with spaces included; it is never split into arguments or started through a shell.
func checkStatusCommand(cmd string) error {
	if cmd == "" || strings.HasPrefix(cmd, "-") || !utf8.ValidString(cmd) ||
		strings.IndexFunc(cmd, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("%w: %q is not a usable status command: give a program name or a path without arguments",
			ErrInvalid, cmd)
	}
	return nil
}

// SetStatusCommand sets the program the project calls to report the state of its runs on a commit; an empty
// command clears it. Only the setting of the user is stored, never anything from the project.
func (s *Store) SetStatusCommand(ctx context.Context, name, cmd string) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setStatusCommand(ctx, tx, cmd) })
}

func (p *Project) setStatusCommand(ctx context.Context, tx Tx, cmd string) error {
	cmd = strings.TrimSpace(cmd)
	if cmd != "" {
		if err := checkStatusCommand(cmd); err != nil {
			return refuse(SettingStatusCommand, err)
		}
	}
	p.StatusCommand = cmd
	_, err := tx.ExecContext(ctx, `UPDATE projects SET status_command = ? WHERE id = ?`, cmd, p.ID)
	return err
}

// SetStatusQueued sets whether the status command also gets the state queued, when a run on a commit is queued.
func (s *Store) SetStatusQueued(ctx context.Context, name string, on bool) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setStatusQueued(ctx, tx, on) })
}

func (p *Project) setStatusQueued(ctx context.Context, tx Tx, on bool) error {
	p.StatusQueued = on
	_, err := tx.ExecContext(ctx, `UPDATE projects SET status_queued = ? WHERE id = ?`, on, p.ID)
	return err
}

// RemoteURL is the URL of the remote of the project, read as EnsureCommit reads it and without any credentials
// in it; empty when the project has no such remote.
func (s *Store) RemoteURL(ctx context.Context, p Project) string {
	raw := rawRemoteURL(ctx, p)
	if u, err := url.Parse(raw); err == nil && u.User != nil && u.Host != "" {
		u.User = nil
		return u.String()
	}
	return raw
}

// rawRemoteURL is RemoteURL with the credentials.
func rawRemoteURL(ctx context.Context, p Project) string {
	out, err := Git(ctx, p.Path, "ls-remote", "--get-url", p.RemoteName())
	raw := strings.TrimSpace(out)
	if err != nil || raw == p.RemoteName() {
		return ""
	}
	return raw
}

package core

import (
	"context"
	"net/url"
	"os"
	"path"
	"strings"
	"sync/atomic"
)

const sshAgentEnv = "SSH_AUTH_SOCK"

var sshAgentOff atomic.Bool

// DisableSSHAgent keeps the SSH agent of the user from this process: from the Git commands of qargus, and from
// every program it starts. The service calls it, as it runs tests on its own and the agent holds all keys.
func DisableSSHAgent() error {
	sshAgentOff.Store(true)
	return os.Unsetenv(sshAgentEnv)
}

type noAgentKey struct{}

// WithoutSSHAgent keeps the SSH agent from the Git commands that reach a remote under ctx, as the service runs
// them, without changing the process.
func WithoutSSHAgent(ctx context.Context) context.Context {
	return context.WithValue(ctx, noAgentKey{}, true)
}

// gitRemote is Git for a command that reaches a remote of the project, which may run in another directory such
// as the mirror. SSH never asks either; the SSH command set for the project applies in every directory.
func gitRemote(ctx context.Context, project, dir string, args ...string) (string, error) {
	base := os.Getenv("GIT_SSH_COMMAND")
	if base == "" {
		out, _ := Git(ctx, project, "config", "--get", "core.sshCommand") // fails when it is not set
		base = strings.TrimSpace(out)
	}
	env := []string{"SSH_ASKPASS_REQUIRE=never"}
	noAgent := sshAgentOff.Load()
	if ctx.Value(noAgentKey{}) != nil {
		noAgent = true
		env = append(env, sshAgentEnv+"=")
	}
	if base != "" || os.Getenv("GIT_SSH") == "" {
		env = append(env, "GIT_SSH_COMMAND="+sshCommand(base, noAgent))
	}
	return gitEnv(ctx, dir, env, args...)
}

// sshCommand adds the options of qargus to a shell command that starts OpenSSH, before its own ones, as ssh
// takes the first value of an option. Any other program may not know them and stays as it is.
func sshCommand(base string, noAgent bool) string {
	if base == "" {
		base = "ssh"
	}
	end := strings.IndexByte(base, ' ')
	if q := base[0]; q == '\'' || q == '"' {
		if end = strings.IndexByte(base[1:], q); end >= 0 {
			end += 2
		}
	}
	if end < 0 {
		end = len(base)
	}
	name := path.Base(strings.ReplaceAll(strings.Trim(base[:end], `'"`), `\`, "/"))
	if name = strings.ToLower(name); name != "ssh" && name != "ssh.exe" {
		return base
	}
	options := " -o BatchMode=yes"
	if noAgent {
		options += " -o IdentityAgent=none"
	}
	return base[:end] + options + base[end:]
}

// isSSH reports whether Git reaches the URL over SSH: ssh://host/path or the short form host:path.
func isSSH(raw string) bool {
	if scheme, _, ok := strings.Cut(raw, "://"); ok {
		return strings.Contains(scheme, "ssh")
	}
	host, rest, ok := strings.Cut(raw, ":")
	// One letter is a drive of Windows, and "::" names a transport.
	return ok && len(host) > 1 && !strings.Contains(host, "/") && !strings.HasPrefix(rest, ":")
}

// remoteReason says why a Git command that reached for the URL of the remote failed. A server that refuses the
// keys of SSH gets the cause and the ways out, as its own words name neither.
func remoteReason(ctx context.Context, p Project, remote, raw string, err error) string {
	if !isSSH(raw) || !strings.Contains(gitStderr(err), "Permission denied (") {
		return dropCredentials(gitReason(err), raw)
	}
	set, _ := Git(ctx, p.Path, "config", "--get", "remote."+remote+".url")
	if strings.HasPrefix(set, "https://") {
		return "SSH has no usable key for this server, and the Git configuration turns the HTTPS address of the remote into " +
			"SSH (insteadOf). Set up a Git access for the server (qargus git-access add), exclude the address there or use a deploy key without a passphrase; the " +
			"service does not use the SSH agent"
	}
	return "SSH has no usable key for this server. Set up a Git access for it (qargus git-access add), use a remote with an HTTPS address (--remote) or a " +
		"deploy key without a passphrase; the service does not use the SSH agent"
}

// dropCredentials takes the user and the password of the URL out of a message about it.
func dropCredentials(text, raw string) string {
	_, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return text // the short form of SSH has no password
	}
	host, _, _ := strings.Cut(rest, "/")
	i := strings.LastIndexByte(host, '@')
	if i < 0 {
		return text
	}
	user := host[:i]
	name, _, _ := strings.Cut(user, ":")
	for _, secret := range []string{user, name} {
		text = strings.ReplaceAll(text, secret+"@", "")
		if plain, err := url.PathUnescape(secret); err == nil {
			text = strings.ReplaceAll(text, plain+"@", "")
		}
	}
	return text
}

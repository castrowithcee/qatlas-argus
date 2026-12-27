package core

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// gitAccessWait is how long a server may take to list its refs through an access; a helper that waits for a
// person must not hold up the service. Tests shorten it.
var gitAccessWait = 30 * time.Second

// accessEnvDrop are the variables of the user that would write the helper or the password into the output of Git,
// give Git another way to a password, switch off the check of the certificate or point it at another repository.
var accessEnvDrop = []string{
	"GIT_CURL_VERBOSE", "GIT_SSL_NO_VERIFY", "SSH_ASKPASS", "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR",
}

// accessConfig is the Git configuration that binds the credentials to the server of the access. Git takes the
// last value of a setting and, for http.<url>, the one with the longest match, so the full address on the
// command line beats every configuration file.
func accessConfig(a GitAccess, address, alias string) []string {
	server := "credential." + a.Origin()
	config := []string{
		// The empty value drops the helpers of the user; the one of the access exists for its server only.
		"credential.helper=", server + ".helper=" + a.Helper, "credential.interactive=false", "core.askPass=",
		// Git rewrites an address once: the alias, which no insteadOf of the user can match better.
		"url." + address + ".insteadOf=" + alias,
		// A server must not name further addresses to load objects from.
		"fetch.uriProtocols=", "fetch.bundleURI=", "transfer.bundleURI=false",
	}
	if a.User != "" {
		config = append(config, server+".username="+a.User)
	}
	http := []string{"followRedirects=false", "sslVerify=true", "extraHeader=", "cookieFile=", "saveCookies=false"}
	// Without one of these, curl tries the password of ~/.netrc before Git asks the helper. The second one does not
	// help on Windows, see accessGit.
	if gitHasProactiveAuth() {
		http = append(http, "emptyAuth=false", "proactiveAuth=basic")
	} else {
		http = append(http, "emptyAuth=true")
	}
	for _, set := range http {
		config = append(config, "http."+address+"."+set)
	}
	return config
}

var gitVersion = regexp.MustCompile(`(\d+)\.(\d+)`)

// gitHasProactiveAuth reports whether Git knows http.proactiveAuth, which came with 2.46.
var gitHasProactiveAuth = sync.OnceValue(func() bool {
	out, _ := exec.Command("git", "version").Output()
	m := gitVersion.FindStringSubmatch(string(out))
	if m == nil {
		return false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	return major > 2 || major == 2 && minor >= 46
})

// accessGit runs "git <command> -- <address> <refs>" in dir with nothing but the access: over HTTPS, without
// SSH, prompt, other helper or configuration of the project. dir is a mirror or no repository at all. The error
// has no text of Git, which could hold the helper or the password.
func (s *Store) accessGit(ctx context.Context, a GitAccess, dir, address string, command, refs []string) (string, error) {
	if a.Source != GitSourceVault {
		return runAccess(ctx, a, dir, address, command, refs, nil)
	}
	if a.User == "" {
		a.User = GitTokenUser
	}
	helper, err := tokenHelper()
	var h *tokenHandover
	if err == nil {
		h, err = s.offerToken(ctx, a)
	}
	if err != nil {
		return "", fmt.Errorf("Git access %q: %w", a.Name, err)
	}
	a.Helper = helper
	out, err := runAccess(ctx, a, dir, address, command, refs, []string{handoverEnv + "=" + h.address.encode()})
	h.close()
	if err != nil && h.refused != nil {
		err = fmt.Errorf("%w (%w)", err, h.refused)
	}
	return out, err
}

// runAccess is accessGit with env added to the environment of Git, for an access whose helper is known.
func runAccess(ctx context.Context, a GitAccess, dir, address string, command, refs, env []string) (string, error) {
	if runtime.GOOS == "windows" && !gitHasProactiveAuth() {
		return "", fmt.Errorf("Git access %q: Git on this device is too old to keep the passwords of .netrc out. Install Git 2.46 or later", a.Name)
	}
	alias := "https://git-access.invalid/" + strings.ToLower(rand.Text())
	config := accessConfig(a, address, alias)
	set, _ := accessCommand(ctx, dir, "config", "--get-urlmatch", "credential.username", address).Output() // fails without one
	ownUser := a.User == "" && len(set) > 0
	if ownUser {
		config = append(config, "credential."+a.Origin()+".username=")
	}
	var args []string
	for _, c := range config {
		args = append(args, "-c", c)
	}
	args = append(append(append(args, command...), "--", alias), refs...)
	cmd := accessCommand(ctx, dir, args...)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.Output()
	// After a success something the helper left running, such as a cache, may hold its output.
	if err == nil || errors.Is(err, exec.ErrWaitDelay) {
		return string(out), nil
	}
	reason := accessReason(ctx, a, gitStderr(err))
	if days, ok := a.DaysLeft(time.Now()); ok && days < 0 {
		reason += ". It expired on " + a.Expires
	}
	if ownUser {
		reason += ". The Git configuration sets a user name for this server (credential.username), which does not count here: set the user name of the access"
	}
	return "", fmt.Errorf("Git access %q: %s", a.Name, reason)
}

// accessCommand is Git without what the user or the calling program set up for other repositories and accesses.
func accessCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := gitCommand(ctx, dir, args...)
	cmd.Env = append(slices.DeleteFunc(cmd.Env, func(v string) bool {
		name, _, _ := strings.Cut(strings.ToUpper(v), "=")
		return slices.Contains(accessEnvDrop, name) || strings.HasPrefix(name, "GIT_TRACE")
	}), "GIT_ALLOW_PROTOCOL=https", "GIT_ASKPASS=", "GIT_TRACE2=0", "GIT_TRACE2_EVENT=0", "GIT_TRACE2_PERF=0",
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(dir), "LC_ALL=C")
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

var httpStatus = regexp.MustCompile(`returned error: (\d{3})`)

// reasonWords are the parts of a reason that differ with the source of the token.
var reasonWords = map[GitSource]struct{ late, silent, renew string }{
	GitSourceHelper: {" or the credential helper gave no answer in time",
		"its credential helper gives no credentials for this server. Sign in with the program behind it, or check the helper",
		"Renew the token or password behind the credential helper"},
	GitSourceVault: {" gave no answer in time",
		"Git did not get its token from qargus. Restart qargus if it was updated meanwhile",
		"Replace its token in the vault, and check that the user name fits the token"},
}

// accessReason names the cause of a failure and the way out. It only sorts the text of Git and never repeats it.
func accessReason(ctx context.Context, a GitAccess, text string) string {
	server := strings.TrimPrefix(a.Origin(), "https://")
	words := reasonWords[a.Source]
	has := func(parts ...string) bool {
		return slices.ContainsFunc(parts, func(p string) bool { return strings.Contains(text, p) })
	}
	status := ""
	if m := httpStatus.FindStringSubmatch(text); m != nil {
		status = m[1]
	}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return server + words.late
	case ctx.Err() != nil:
		return "cancelled"
	case has("could not read Username", "could not read Password", "unable to get password"):
		return words.silent
	case has("Authentication failed") || status == "401":
		return server + " refuses its credentials. " + words.renew
	case status == "403":
		return server + " denies the credentials the right to read this repository. Give the token that right, or use another access"
	case has("not found") || status == "404":
		return server + " knows no such repository, or its credentials may not read it. Check the remote and the rights of the token"
	case strings.HasPrefix(status, "3"):
		return server + " redirects this address, which is never followed with credentials. Set the remote to the present address of the repository, often the same one with .git at its end"
	case has("SSL", "certificate", "TLS", "schannel"):
		return "no secure connection to " + server + ". Its certificate must be valid here; http.sslCAInfo of Git names an authority of your own"
	case has("Could not resolve", "Failed to connect", "Couldn't connect", "Connection refused", "timed out", "unreachable"):
		return server + " cannot be reached. Check the network and the HTTPS address of the access"
	case status != "":
		return server + " answers with the HTTP status " + status
	}
	return "Git failed on " + server + ". Its message is not shown, as it can hold the password"
}

// accessRefs is the answer of "git ls-remote" for the branches and tags of the address, with a time limit.
func (s *Store) accessRefs(ctx context.Context, a GitAccess, address string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitAccessWait)
	defer cancel()
	return s.accessGit(ctx, a, s.dir, address, []string{"ls-remote"}, []string{"refs/heads/*", "refs/tags/*"})
}

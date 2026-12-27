package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// The user and the host stand apart, so that no text here reads as an address of a person.
const (
	gitAt       = "git@"
	withSecret  = "ssh://git:s3cr%40t@"
	deniedBySSH = gitAt + "git.example.invalid: Permission denied (publickey)."
)

// fakeSSH lets Git start a program in place of ssh that prints text to standard error and fails. It returns the
// file with the arguments of its calls.
func fakeSSH(t *testing.T, text string) string {
	t.Helper()
	dir := t.TempDir()
	args := filepath.ToSlash(filepath.Join(dir, "args"))
	script := "#!/bin/sh\necho \"$@\" >>'" + args + "'\necho '" + text + "' >&2\nexit 255\n"
	name := filepath.Join(dir, "ssh")
	if err := os.WriteFile(name, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH_COMMAND", "'"+filepath.ToSlash(name)+"'")
	return args
}

// remoteErrors are the message of the watch and the error of a test of a commit for a remote with the URL.
func remoteErrors(t *testing.T, set func(dir string)) map[string]string {
	t.Helper()
	ctx := context.Background()
	s, p, _, branch, _ := mirrorSetup(t)
	set(p.Path)
	branches, recipe := "main", "check"
	if _, err := s.SetWatch(ctx, p.Name, WatchChange{Branches: &branches, Recipe: &recipe}); err != nil {
		t.Fatal(err)
	}
	if err := s.PollRemote(ctx, p.Name, func(string, string, string, string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	p, err := s.FindProject(ctx, p.Name)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.EnsureCommit(ctx, p, "", branch)
	if err == nil || p.Watch.Error == "" {
		t.Fatalf("no error: watch %q, commit %v", p.Watch.Error, err)
	}
	return map[string]string{"watch": p.Watch.Error, "commit": err.Error()}
}

func setURL(t *testing.T, url string) func(string) {
	return func(dir string) { testgit.Run(t, dir, "remote", "set-url", "origin", url) }
}

func TestARefusedSSHKeyNamesTheWaysOut(t *testing.T) {
	args := fakeSSH(t, deniedBySSH)
	for _, url := range []string{gitAt + "git.example.invalid:shop.git", withSecret + "git.example.invalid/shop.git"} {
		for from, msg := range remoteErrors(t, setURL(t, url)) {
			for _, want := range []string{`remote "origin"`, "no usable key for this server. Set up a Git access for it (qargus git-access add)", "HTTPS address (--remote)", "deploy key without a passphrase", "does not use the SSH agent"} {
				if !strings.Contains(msg, want) {
					t.Errorf("%s of %s lacks %q: %s", from, url, want, msg)
				}
			}
			if strings.Contains(msg, "s3cr") {
				t.Errorf("%s names the password: %s", from, msg)
			}
		}
	}
	if b, err := os.ReadFile(args); err != nil || strings.Count(string(b), "BatchMode=yes") != 4 {
		t.Fatalf("ssh may ask: %s, %v", b, err)
	}
}

func TestAnHTTPSAddressTurnedIntoSSHIsNamed(t *testing.T) {
	fakeSSH(t, deniedBySSH)
	const url = "https://git.example.invalid/shop.git"
	for from, msg := range remoteErrors(t, func(dir string) {
		setURL(t, url)(dir)
		testgit.Run(t, dir, "config", "url."+gitAt+"git.example.invalid:.insteadOf", "https://git.example.invalid/")
	}) {
		if !strings.Contains(msg, "insteadOf). Set up a Git access") || !strings.HasSuffix(msg, "SSH agent") {
			t.Errorf("%s: %s", from, msg)
		}
	}
}

func TestAnotherFailureOfSSHKeepsItsMessageWithoutThePassword(t *testing.T) {
	fakeSSH(t, "ssh: cannot reach git:s3cr@t@"+"git.example.invalid: Connection refused")
	for from, msg := range remoteErrors(t, setURL(t, withSecret+"git.example.invalid/shop.git")) {
		if !strings.HasSuffix(msg, "ssh: cannot reach git.example.invalid: Connection refused") {
			t.Errorf("%s: %s", from, msg)
		}
	}
}

// The exclusion the help names has to reach the fetch too, which runs in the mirror and not in the project.
func TestAnAddressExcludedInTheProjectIsFetchedAsItIs(t *testing.T) {
	s, p, remote, branch, _ := mirrorSetup(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	url := fileURL(remote)
	if err := os.WriteFile(global, []byte("[url \""+gitAt+"git.example.invalid:\"]\n\tinsteadOf = \"file:///\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	fakeSSH(t, deniedBySSH)
	if _, err := s.EnsureCommit(context.Background(), p, "", branch); err == nil {
		t.Fatal("the address was not turned into SSH")
	}
	testgit.Run(t, p.Path, "config", "url."+url+".insteadOf", url)
	if _, err := s.EnsureCommit(context.Background(), p, "", branch); err != nil {
		t.Fatal(err)
	}
}

func TestSSHCommandKeepsWhatTheUserSet(t *testing.T) {
	for _, c := range []struct {
		base, want string
		noAgent    bool
	}{
		{"", "ssh -o BatchMode=yes", false},
		{"", "ssh -o BatchMode=yes -o IdentityAgent=none", true},
		{"ssh -i /keys/shop", "ssh -o BatchMode=yes -i /keys/shop", false},
		{`"C:/Program Files/Git/usr/bin/ssh.exe" -v`, `"C:/Program Files/Git/usr/bin/ssh.exe" -o BatchMode=yes -v`, false},
		{"'/opt/my tools/ssh'", "'/opt/my tools/ssh' -o BatchMode=yes", false},
		{"plink -batch", "plink -batch", true},
		{"/opt/ssh-wrapper", "/opt/ssh-wrapper", true},
	} {
		if got := sshCommand(c.base, c.noAgent); got != c.want {
			t.Errorf("%q: %q, want %q", c.base, got, c.want)
		}
	}
}

func TestTheServiceKeepsTheSSHAgentOut(t *testing.T) {
	t.Setenv(sshAgentEnv, "/run/agent")
	t.Cleanup(func() { sshAgentOff.Store(false) })
	args := fakeSSH(t, deniedBySSH)
	if err := DisableSSHAgent(); err != nil {
		t.Fatal(err)
	}
	remoteErrors(t, setURL(t, gitAt+"git.example.invalid:shop.git"))
	b, err := os.ReadFile(args)
	if _, set := os.LookupEnv(sshAgentEnv); set || err != nil || strings.Count(string(b), "IdentityAgent=none") != 2 {
		t.Fatalf("set %v, ssh got %s, %v", set, b, err)
	}
}

func TestIsSSH(t *testing.T) {
	for raw, want := range map[string]bool{gitAt + "host.example.invalid:a/b": true, "host:a": true, "ssh://host/a": true, "git+ssh://host/a": true,
		"https://host/a": false, "file:///a": false, "/a/b:c": false, "C:/a": false, `C:\a`: false, "ext::sh": false, "a/b": false} {
		if got := isSSH(raw); got != want {
			t.Errorf("%s: %v", raw, got)
		}
	}
}

package core

import (
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// The doctor asks a remote without the agent, while the process keeps it.
func TestWithoutSSHAgent(t *testing.T) {
	dir := t.TempDir()
	testgit.Init(t, dir)
	t.Setenv(sshAgentEnv, "/nowhere/agent")
	t.Setenv("GIT_SSH_COMMAND", "ssh")
	env, err := gitRemote(WithoutSSHAgent(context.Background()), dir, dir, "-c", "alias.e=!env", "e")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{sshAgentEnv + "=\n", "IdentityAgent=none", "BatchMode=yes"} {
		if !strings.Contains(strings.ReplaceAll(env, "\r", ""), want) {
			t.Errorf("environment lacks %q", want)
		}
	}
}

package service_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// addRemoteProject adds the project "lib" whose origin is a local bare repository with one commit of main, and
// returns that commit.
func addRemoteProject(t *testing.T) string {
	t.Helper()
	s := setup(t)
	work := t.TempDir()
	testgit.Init(t, work)
	testgit.Commit(t, work, "one", map[string]string{"Makefile": "show:\n\t@echo from-commit\n"})
	commit := testgit.Head(t, work)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testgit.Run(t, work, "init", "-q", "--bare", remote)
	testgit.Run(t, work, "push", "-q", remote, "main")
	dir := filepath.Join(t.TempDir(), "lib")
	testgit.Run(t, t.TempDir(), "init", "-q", "-b", "main", dir)
	testgit.Commit(t, dir, "own", map[string]string{"Makefile": "show:\n\t@echo from-project\n"})
	testgit.Run(t, dir, "remote", "add", "origin", "file:///"+strings.TrimLeft(filepath.ToSlash(remote), "/"))
	if _, err := s.AddProject(context.Background(), dir, "lib"); err != nil {
		t.Fatal(err)
	}
	return commit
}

func TestRunOfCommitInProtocolTwo(t *testing.T) {
	commit := addRemoteProject(t)
	serve(t)
	c := dial(t)
	var log strings.Builder
	raw, err := c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "show", Commit: strings.ToUpper(commit)}, func(m protocol.Message) { log.WriteString(m.Text) })
	if err != nil || field(raw, "commit") != commit || field(raw, "state") != "passed" || !strings.Contains(log.String(), "from-commit") {
		t.Fatalf("run %s: %v, log %q", raw, err, log.String())
	}
	if _, err := c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "show", Commit: strings.Repeat("0", 40)}, nil); !isCode(err, "invalid-request") {
		t.Fatalf("unknown commit: %v", err)
	}
}

func TestProtocolOneClientRunsButSendsNoCommit(t *testing.T) {
	commit := addRemoteProject(t)
	serve(t)
	w := connect(t)
	if m := w.ask(`{"command":"hello","protocol":1}`); m.Type != protocol.TypeHello {
		t.Fatalf("hello: %+v", m)
	}
	if m := w.ask(`{"command":"test.run","project":"lib","recipe":"show","commit":"` + commit + `"}`); !refused(m, "invalid-request", "protocol 2") {
		t.Fatalf("commit in protocol 1: %+v", m)
	}
	// The same connection goes on and runs without a commit as before.
	if m := w.ask(`{"command":"test.run","project":"lib","recipe":"show"}`); m.Type != protocol.TypeStarted {
		t.Fatalf("run in protocol 1: %+v", m)
	}
}

func TestRunWithTargetInProtocolThree(t *testing.T) {
	commit := addRemoteProject(t)
	serve(t)
	c := dial(t)
	raw, err := c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "show", Commit: commit, TargetBranch: "main"}, nil)
	if err != nil || field(raw, "target_branch") != "main" || field(raw, "target_commit") != commit || field(raw, "state") != "passed" {
		t.Fatalf("run %s: %v", raw, err)
	}
	if _, err := c.Run(context.Background(), runs.Request{Project: "lib", Recipe: "show", Commit: commit, TargetBranch: "missing"}, nil); !isCode(err, "invalid-request") {
		t.Fatalf("unknown target branch: %v", err)
	}
	w := connect(t)
	if m := w.ask(`{"command":"hello","protocol":2}`); m.Type != protocol.TypeHello {
		t.Fatalf("hello: %+v", m)
	}
	if m := w.ask(`{"command":"test.run","project":"lib","recipe":"show","commit":"` + commit + `","target_branch":"main"}`); !refused(m, "invalid-request", "protocol 3") {
		t.Fatalf("target in protocol 2: %+v", m)
	}
}

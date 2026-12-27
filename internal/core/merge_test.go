package core

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

type mergeRepo struct {
	s            *Store
	p            Project
	work, remote string
	// base is on every branch, old and tip are commits of main, feature merges with main, clash does not.
	base, old, tip, feature, clash string
}

// mergeSetup builds a project whose remote has the branches main, feature, clash and lone, which shares no history
// with the others, and the tag v1. Its attributes ask for a merge driver of the configuration and for union.
func mergeSetup(t *testing.T) *mergeRepo {
	t.Helper()
	s, p, remote, _, _ := mirrorSetup(t)
	r := &mergeRepo{s: s, p: p, work: t.TempDir(), remote: remote}
	commit := func(message string, files map[string]string) string {
		testgit.Commit(t, r.work, message, files)
		return testgit.Head(t, r.work)
	}
	testgit.Init(t, r.work)
	r.base = commit("base", map[string]string{".gitattributes": "driver.txt merge=mine\nunion.txt merge=union\n",
		"driver.txt": "0\n", "union.txt": "0\n", "plain.txt": "0\n"})
	testgit.Run(t, r.work, "checkout", "-q", "-b", "feature")
	r.feature = commit("feature", map[string]string{"feature.txt": "f"})
	testgit.Run(t, r.work, "checkout", "-q", "-b", "clash", r.base)
	r.clash = commit("clash", map[string]string{"driver.txt": "c\n", "union.txt": "c\n", "plain.txt": "c\n"})
	testgit.Run(t, r.work, "checkout", "-q", "main")
	r.old = commit("old", map[string]string{"old.txt": "o"})
	r.tip = commit("tip", map[string]string{"driver.txt": "m\n", "union.txt": "m\n", "plain.txt": "m\n"})
	testgit.Run(t, r.work, "tag", "-f", "v1")
	testgit.Run(t, r.work, "checkout", "-q", "--orphan", "lone")
	commit("lone", nil)
	testgit.Run(t, r.work, "push", "-q", "-f", remote, "main", "feature", "clash", "lone", "v1")
	return r
}

func (r *mergeRepo) checkout(t *testing.T, commit string, target Target) (Merge, string, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "work")
	m, err := r.s.CheckoutMerged(context.Background(), r.p, "", commit, target, dir)
	return m, dir, err
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// hostileConfig makes the configuration of the user sign every commit, run hooks and merge with a driver that
// always succeeds. It returns the file that shows that a program of it ran.
func hostileConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mark := filepath.ToSlash(filepath.Join(dir, "ran"))
	hooks := filepath.Join(dir, "hooks")
	if err := os.Mkdir(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"pre-merge-commit", "commit-msg", "post-checkout", "post-merge", "reference-transaction"} {
		if err := os.WriteFile(filepath.Join(hooks, name), []byte("#!/bin/sh\necho hook >>'"+mark+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	config := filepath.Join(dir, "gitconfig")
	text := "[commit]\n\tgpgSign = true\n[gpg]\n\tprogram = missing-gpg\n[core]\n\thooksPath = \"" + filepath.ToSlash(hooks) + "\"\n" +
		"[merge]\n\tdefault = mine\n[merge \"mine\"]\n\tdriver = \"echo driver >>'" + mark + "'\"\n"
	if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	return mark
}

func TestMergedCheckoutLeavesProjectAndRemoteAlone(t *testing.T) {
	r := mergeSetup(t)
	mark := hostileConfig(t)
	project, refs := snapshot(t, r.p.Path), gitOut(t, r.remote, "for-each-ref")
	m, dir, err := r.checkout(t, strings.ToUpper(r.feature), Target{Branch: "main"})
	if err != nil || m != (Merge{Target: r.tip}) {
		t.Fatalf("merge %+v, %v", m, err)
	}
	for _, name := range []string{"feature.txt", "old.txt"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
	if got := gitOut(t, dir, "log", "-1", "--format=%P %an <%ae> %cn <%ce>"); got != r.tip+" "+r.feature+" qargus <qargus@localhost> qargus <qargus@localhost>" {
		t.Errorf("merge commit %s", got)
	}
	if got := gitOut(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("checkout not clean: %s", got)
	}
	if snapshot(t, r.p.Path) != project {
		t.Error("the project changed")
	}
	if got := gitOut(t, r.remote, "for-each-ref"); got != refs {
		t.Errorf("the remote changed: %s", got)
	}
	if got := gitOut(t, r.s.MirrorDir(r.p), "for-each-ref"); got != refs {
		t.Errorf("the mirror has other branches than the remote: %s", got)
	}
	if b, err := os.ReadFile(mark); err == nil {
		t.Errorf("the configuration of the user ran a program: %s", b)
	}
}

func TestMergeConflictNamesTheFilesWhateverTheDriver(t *testing.T) {
	r := mergeSetup(t)
	mark := hostileConfig(t)
	m, dir, err := r.checkout(t, r.clash, Target{Branch: "main"})
	if err != nil || m.Target != r.tip {
		t.Fatalf("merge %+v, %v", m, err)
	}
	for _, want := range []string{r.clash, "branch main at " + r.tip, "driver.txt\n", "union.txt\n", "plain.txt\n"} {
		if !strings.Contains(m.Conflict, want) {
			t.Errorf("the conflict lacks %q: %s", want, m.Conflict)
		}
	}
	if got := testgit.Head(t, dir); got != r.clash {
		t.Errorf("checked out %s, want the commit alone", got)
	}
	if b, err := os.ReadFile(mark); err == nil {
		t.Errorf("the configuration of the user ran a program: %s", b)
	}
}

func TestMergeTakesTheStateFurtherAheadAndAFixedOne(t *testing.T) {
	r := mergeSetup(t)
	for name, c := range map[string]struct {
		commit string
		target Target
		merged string
		head   string // empty for a merge of its own
	}{
		"the commit holds the target":  {r.tip, Target{Branch: "main", Commit: strings.ToUpper(r.old)}, r.old, r.tip},
		"the target holds the commit":  {r.base, Target{Branch: "main"}, r.tip, r.tip},
		"both are the same":            {r.tip, Target{Branch: "main"}, r.tip, r.tip},
		"an earlier state of a branch": {r.clash, Target{Branch: "main", Commit: r.old}, r.old, ""},
	} {
		m, dir, err := r.checkout(t, c.commit, c.target)
		if err != nil || m.Target != c.merged || m.Conflict != "" {
			t.Errorf("%s: %+v, %v", name, m, err)
			continue
		}
		if got := testgit.Head(t, dir); c.head != "" && got != c.head {
			t.Errorf("%s: checked out %s, want %s", name, got, c.head)
		}
		if got := gitOut(t, dir, "log", "-1", "--format=%P"); c.head == "" && got != c.merged+" "+c.commit {
			t.Errorf("%s: parents %s", name, got)
		}
	}
}

func TestMergeRefusesWhatIsNoBranchOfTheRemote(t *testing.T) {
	r := mergeSetup(t)
	testgit.Run(t, r.work, "checkout", "-q", "main")
	testgit.Commit(t, r.work, "local only", map[string]string{"x.txt": "x"})
	local := testgit.Head(t, r.work)
	for name, c := range map[string]struct {
		commit string
		target Target
	}{
		"no name":             {r.feature, Target{}},
		"a tag":               {r.feature, Target{Branch: "v1"}},
		"the ref of a tag":    {r.feature, Target{Branch: "refs/tags/v1"}},
		"a commit":            {r.feature, Target{Branch: r.tip}},
		"an expression":       {r.feature, Target{Branch: "main~1"}},
		"an option":           {r.feature, Target{Branch: "--all"}},
		"a missing branch":    {r.feature, Target{Branch: "missing"}},
		"a path upwards":      {r.feature, Target{Branch: "../tags/v1"}},
		"another history":     {r.feature, Target{Branch: "lone"}},
		"a foreign state":     {r.feature, Target{Branch: "main", Commit: local}},
		"another branch's":    {r.feature, Target{Branch: "main", Commit: r.clash}},
		"a short state":       {r.feature, Target{Branch: "main", Commit: r.tip[:10]}},
		"a foreign commit":    {local, Target{Branch: "main"}},
		"an option as commit": {"--all", Target{Branch: "main"}},
	} {
		_, dir, err := r.checkout(t, c.commit, c.target)
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := os.Stat(dir); err == nil {
			t.Errorf("%s: a directory is left", name)
		}
	}
}

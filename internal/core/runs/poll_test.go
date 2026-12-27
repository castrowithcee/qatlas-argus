package runs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

type pollRepo struct {
	work, remote string
	s            *core.Store
	dataDir      string
}

// pollSetup adds the project "shop" whose remote holds main, and watches main and the tags "v*" with the recipe
// "show".
func pollSetup(t *testing.T) *pollRepo {
	t.Helper()
	dataDir := filepath.Join(t.TempDir(), "data")
	s, err := core.OpenStoreAt(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	work := t.TempDir()
	testgit.Init(t, work)
	testgit.Commit(t, work, "one", map[string]string{"Makefile": "show:\n\t@echo ok\n"})
	remote := filepath.Join(t.TempDir(), "remote.git")
	testgit.Run(t, work, "init", "-q", "--bare", remote)
	testgit.Run(t, work, "push", "-q", remote, "main")
	projectDir := t.TempDir()
	testgit.Init(t, projectDir)
	testgit.Run(t, projectDir, "remote", "add", "origin", "file:///"+strings.TrimLeft(filepath.ToSlash(remote), "/"))
	ctx := context.Background()
	if _, err := s.AddProject(ctx, projectDir, "shop"); err != nil {
		t.Fatal(err)
	}
	b, tags, recipe := "main", "v*", "show"
	if _, err := s.SetWatch(ctx, "shop", core.WatchChange{Branches: &b, Tags: &tags, Recipe: &recipe}); err != nil {
		t.Fatal(err)
	}
	return &pollRepo{work: work, remote: remote, s: s, dataDir: dataDir}
}

// poll polls once and returns the runs it started, waited for.
func (r *pollRepo) poll(t *testing.T) []Run {
	t.Helper()
	hs, err := Poll(context.Background(), r.s, "shop")
	if err != nil {
		t.Fatal(err)
	}
	var out []Run
	for _, h := range hs {
		run, err := h.Wait()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, run)
	}
	return out
}

func (r *pollRepo) push(t *testing.T, args ...string) {
	t.Helper()
	testgit.Run(t, r.work, append([]string{"push", "-q", r.remote}, args...)...)
}

func wantOne(t *testing.T, got []Run, commit string) {
	t.Helper()
	if len(got) != 1 || got[0].Commit != commit || got[0].Origin != OriginPoll || got[0].State != Passed {
		t.Fatalf("runs %d: %+v, want one on %s", len(got), got, commit)
	}
}

func TestPollNotesFirstStateAndStartsOnNewCommits(t *testing.T) {
	r := pollSetup(t)
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("first state started %d runs", len(got))
	}
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("no change started %d runs", len(got))
	}
	testgit.Commit(t, r.work, "two", map[string]string{"a.txt": "a"})
	two := testgit.Head(t, r.work)
	r.push(t, "main")
	wantOne(t, r.poll(t), two)
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("repeat started %d runs", len(got))
	}
	testgit.Run(t, r.work, "tag", "v1")
	r.push(t, "v1")
	wantOne(t, r.poll(t), two)
	testgit.Run(t, r.work, "tag", "-a", "-m", "note", "nightly")
	r.push(t, "nightly")
	testgit.Commit(t, r.work, "side", map[string]string{"b.txt": "b"})
	r.push(t, "HEAD:refs/heads/other")
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("unmatched refs started %d runs", len(got))
	}
}

// TestPollStartsTheRecipeOfTheFirstRule pushes a branch that two rules match, and one commit to two branches of
// different rules.
func TestPollStartsTheRecipeOfTheFirstRule(t *testing.T) {
	r := pollSetup(t)
	rules := []core.WatchRule{{Branches: []string{"task/*"}, Recipe: "fast"}, {Branches: []string{"*"}, Recipe: "full"}}
	if _, err := r.s.SetWatch(context.Background(), "shop", core.WatchChange{Rules: &rules}); err != nil {
		t.Fatal(err)
	}
	r.poll(t)
	testgit.Commit(t, r.work, "two", map[string]string{"Makefile": "fast:\n\t@echo ok\nfull:\n\t@echo ok\n"})
	r.push(t, "main:refs/heads/task/1")
	got := r.poll(t)
	wantOne(t, got, testgit.Head(t, r.work))
	if got[0].Recipe != "fast" {
		t.Fatalf("task/1 started %s", got[0].Recipe)
	}
	testgit.Commit(t, r.work, "three", map[string]string{"a.txt": "a"})
	r.push(t, "main", "main:refs/heads/other", "main:refs/heads/task/1")
	if got = r.poll(t); len(got) != 2 || got[0].Recipe != "full" || got[1].Recipe != "fast" {
		t.Fatalf("one commit on main, other and task/1 started %+v", got)
	}
}

func TestPollAnnotatedTagRunsOnTheCommit(t *testing.T) {
	r := pollSetup(t)
	r.poll(t)
	testgit.Commit(t, r.work, "two", map[string]string{"a.txt": "a"})
	testgit.Run(t, r.work, "tag", "-a", "-m", "release", "v2")
	r.push(t, "v2")
	wantOne(t, r.poll(t), testgit.Head(t, r.work))
}

func TestPollForcePushStartsARun(t *testing.T) {
	r := pollSetup(t)
	r.poll(t)
	testgit.Run(t, r.work, "commit", "-q", "--amend", "--allow-empty", "--no-verify", "-m", "rewritten")
	r.push(t, "-f", "main")
	wantOne(t, r.poll(t), testgit.Head(t, r.work))
}

func TestPollDeletedRefIsForgotten(t *testing.T) {
	r := pollSetup(t)
	testgit.Run(t, r.work, "tag", "v1")
	r.push(t, "v1")
	r.poll(t)
	r.push(t, "--delete", "v1")
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("delete started %d runs", len(got))
	}
	r.push(t, "v1")
	wantOne(t, r.poll(t), testgit.Head(t, r.work))
}

func TestPollRestartStartsNothingTwice(t *testing.T) {
	r := pollSetup(t)
	r.poll(t)
	testgit.Commit(t, r.work, "two", map[string]string{"a.txt": "a"})
	r.push(t, "main")
	wantOne(t, r.poll(t), testgit.Head(t, r.work))
	if err := r.s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := core.OpenStoreAt(r.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	r.s = s
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("after restart %d runs", len(got))
	}
}

func TestPollUnreachableRemoteStoresMessageAndClearsIt(t *testing.T) {
	r := pollSetup(t)
	r.poll(t)
	if err := renameDir(r.remote, r.remote+".away"); err != nil {
		t.Fatal(err)
	}
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("started %d runs", len(got))
	}
	p, err := r.s.FindProject(context.Background(), "shop")
	if err != nil || p.Watch.Error == "" {
		t.Fatalf("message %q, err %v", p.Watch.Error, err)
	}
	if err := renameDir(r.remote+".away", r.remote); err != nil {
		t.Fatal(err)
	}
	r.poll(t)
	if p, _ = r.s.FindProject(context.Background(), "shop"); p.Watch.Error != "" {
		t.Fatalf("message not cleared: %q", p.Watch.Error)
	}
}

func TestPollMissingRecipeIsReportedAndNotRetried(t *testing.T) {
	r := pollSetup(t)
	r.poll(t)
	testgit.Run(t, r.work, "rm", "-q", "Makefile")
	testgit.Commit(t, r.work, "no makefile", nil)
	r.push(t, "main")
	if got := r.poll(t); len(got) != 0 {
		t.Fatalf("started %d runs", len(got))
	}
	p, _ := r.s.FindProject(context.Background(), "shop")
	if !strings.Contains(p.Watch.Error, "recipe") {
		t.Fatalf("message %q", p.Watch.Error)
	}
	r.poll(t)
	if p, _ = r.s.FindProject(context.Background(), "shop"); p.Watch.Error != "" {
		t.Fatalf("retried: %q", p.Watch.Error)
	}
}

// A stop ends the context of the query while the start still fetches the commit. Git, killed by it, can make the
// start fail as ErrInvalid as well.
func TestPollStoppedDuringTheStartTriesTheCommitAgain(t *testing.T) {
	for name, cause := range map[string]error{"aborted": context.Canceled, "reported as invalid": core.ErrInvalid} {
		t.Run(name, func(t *testing.T) {
			r := pollSetup(t)
			r.poll(t)
			testgit.Commit(t, r.work, "two", map[string]string{"a.txt": "a"})
			r.push(t, "main")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			_ = r.s.PollRemote(ctx, "shop", func(_, _, _, _ string) error {
				calls++
				cancel()
				return cause
			})
			if calls != 1 {
				t.Fatalf("start called %d times", calls)
			}
			wantOne(t, r.poll(t), testgit.Head(t, r.work))
		})
	}
}

func renameDir(from, to string) error { return os.Rename(from, to) }

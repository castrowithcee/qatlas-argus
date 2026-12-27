package service_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

type watchRepo struct{ work, remote string }

// commit makes a commit in the working repository and returns its ID.
func (w watchRepo) commit(t *testing.T, n string) string {
	t.Helper()
	testgit.Commit(t, w.work, n, map[string]string{"Makefile": "show:\n\t@echo " + n + "\n"})
	return testgit.Head(t, w.work)
}

func (w watchRepo) push(t *testing.T, n string, refs ...string) string {
	t.Helper()
	id := w.commit(t, n)
	testgit.Run(t, w.work, append([]string{"push", "-q", w.remote}, refs...)...)
	return id
}

// watchSetup adds the project "lib" with a local bare remote that watches main and tags v*, and the project
// "shop" whose remote does not exist.
func watchSetup(t *testing.T) (*core.Store, watchRepo) {
	t.Helper()
	s := setup(t)
	t.Setenv("QARGUS_TEST_WATCH_INTERVAL", "20")
	w := watchRepo{work: t.TempDir(), remote: filepath.Join(t.TempDir(), "remote.git")}
	testgit.Init(t, w.work)
	w.commit(t, "one")
	testgit.Run(t, w.work, "init", "-q", "--bare", w.remote)
	testgit.Run(t, w.work, "push", "-q", w.remote, "main")
	dir := filepath.Join(t.TempDir(), "lib")
	testgit.Run(t, t.TempDir(), "init", "-q", "-b", "main", dir)
	testgit.Commit(t, dir, "own", map[string]string{"Makefile": "show:\n\t@echo own\n"})
	testgit.Run(t, dir, "remote", "add", "origin", "file:///"+strings.TrimLeft(filepath.ToSlash(w.remote), "/"))
	ctx := context.Background()
	if _, err := s.AddProject(ctx, dir, "lib"); err != nil {
		t.Fatal(err)
	}
	p, _ := s.FindProject(ctx, "shop")
	testgit.Run(t, p.Path, "init", "-q", "-b", "main", p.Path)
	testgit.Run(t, p.Path, "remote", "add", "origin", "file:///nonexistent/remote.git")
	main, tags, show, green := "main", "v*", "show", "green"
	if _, err := s.SetWatch(ctx, "lib", core.WatchChange{Branches: &main, Tags: &tags, Recipe: &show}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetWatch(ctx, "shop", core.WatchChange{Branches: &main, Recipe: &green}); err != nil {
		t.Fatal(err)
	}
	return s, w
}

func pollRuns(t *testing.T, s *core.Store, project string) []runs.Run {
	t.Helper()
	list, err := runs.History(context.Background(), s, runs.Filter{Project: project, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func waitRuns(t *testing.T, s *core.Store, n int, what string) []runs.Run {
	t.Helper()
	var list []runs.Run
	testwait.Until(t, 20*time.Second, what, func() bool {
		list = pollRuns(t, s, "lib")
		for _, r := range list {
			if r.State == runs.Running || r.State == runs.Queued {
				return false
			}
		}
		return len(list) >= n
	})
	return list
}

func seeded(t *testing.T, s *core.Store) {
	t.Helper()
	testwait.Until(t, 20*time.Second, "the first state to be noted", func() bool {
		var n int
		_ = s.SQL().QueryRow(`SELECT COUNT(*) FROM watch_seen`).Scan(&n)
		return n > 0
	})
}

func TestServiceStartsRunsForNewCommitsAndTagsOnce(t *testing.T) {
	s, w := watchSetup(t)
	stop := serve(t)
	seeded(t, s)
	if n := len(pollRuns(t, s, "lib")); n != 0 {
		t.Fatalf("the first state started %d runs", n)
	}
	two := w.push(t, "two", "main")
	list := waitRuns(t, s, 1, "a run for the new commit")
	if r := list[0]; r.Commit != two || r.Origin != runs.OriginPoll || r.State != runs.Passed {
		t.Fatalf("run %+v, want commit %s from poll", r, two)
	}
	// A tag on a commit that no branch of the remote has is new on its own.
	testgit.Run(t, w.work, "checkout", "-q", "-b", "side")
	three := w.commit(t, "three")
	testgit.Run(t, w.work, "tag", "v1")
	testgit.Run(t, w.work, "push", "-q", w.remote, "v1")
	list = waitRuns(t, s, 2, "a run for the new tag")
	if list[0].Commit != three || list[0].Origin != runs.OriginPoll {
		t.Fatalf("tag run %+v, want commit %s", list[0], three)
	}

	// The unreachable remote of the other project shows as its message and held nothing up.
	testwait.Until(t, 20*time.Second, "the message of the unreachable remote", func() bool {
		p, _ := s.FindProject(context.Background(), "shop")
		return p.Watch.Error != ""
	})

	// A new service on the same data starts nothing twice: one more commit makes exactly one more run.
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	serve(t)
	testgit.Run(t, w.work, "checkout", "-q", "main")
	four := w.push(t, "four", "main")
	list = waitRuns(t, s, 3, "a run after the restart")
	seen := map[string]int{}
	for _, r := range list {
		seen[r.Commit]++
	}
	if len(list) != 3 || seen[four] != 1 || seen[two] != 1 || seen[three] != 1 {
		t.Fatalf("runs by commit %v", seen)
	}
}

// TestTheNextServiceTestsACommitThatWaitedAtTheStop stops the service while the run of a new commit waits for a place.
func TestTheNextServiceTestsACommitThatWaitedAtTheStop(t *testing.T) {
	s, w := watchSetup(t)
	stop := serve(t)
	seeded(t, s)
	started := make(chan string, 1)
	runAsync(dial(t), "tick", started, nil)
	receive(t, started, "the tick run to start")
	id := w.push(t, "two", "main")
	testwait.Until(t, 20*time.Second, "the run of the commit to wait", func() bool {
		list := pollRuns(t, s, "lib")
		return len(list) == 1 && list[0].State == runs.Queued
	})
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if r := pollRuns(t, s, "lib")[0]; r.State != runs.Cancelled || r.Reason != runs.ReasonServiceStopped {
		t.Fatalf("run after the stop: %+v", r)
	}
	serve(t)
	list := waitRuns(t, s, 2, "a run after the restart")
	if len(list) != 2 || list[0].Commit != id || list[1].Commit != id || list[0].State != runs.Passed {
		t.Fatalf("runs %+v", list)
	}
}

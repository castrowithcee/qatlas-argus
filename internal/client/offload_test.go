package client

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// offloadStore has the project shop, pushed to its origin, and offloads check to order once the hosts are added.
func offloadStore(t *testing.T) (*core.Store, string) {
	t.Helper()
	s := openStore(t)
	work := filepath.Join(t.TempDir(), "shop")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testgit.Env(t)
	testgit.Run(t, t.TempDir(), "init", "-q", "-b", "main", work)
	testgit.Commit(t, work, "one", map[string]string{"Makefile": "check:\n"})
	testgit.Run(t, work, "init", "-q", "--bare", remote)
	testgit.Run(t, work, "remote", "add", "origin", remote)
	testgit.Run(t, work, "push", "-q", "origin", "main")
	if _, err := s.AddProject(context.Background(), work, "shop"); err != nil {
		t.Fatal(err)
	}
	return s, work
}

func offloadTo(t *testing.T, s *core.Store, order string) {
	t.Helper()
	patterns := "che*"
	if _, err := s.SetOffload(context.Background(), core.OffloadChange{Patterns: &patterns, Order: &order}); err != nil {
		t.Fatal(err)
	}
}

// gone registers a host where nothing listens.
func gone(t *testing.T, s *core.Store, name string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	_ = l.Close()
	if _, err := s.AddHost(context.Background(), name, address); err != nil {
		t.Fatal(err)
	}
}

func skipped(c Choice) string {
	var out []string
	for _, s := range c.Skipped {
		out = append(out, s.Host)
	}
	return strings.Join(out, " ")
}

func TestOffloadPassesOverHostsThatCannotTakeTheRun(t *testing.T) {
	s, work := offloadStore(t)
	gone(t, s, "off")
	restarting := &host{max: 5, restarting: true}
	restarting.serve(t, s, "restarting")
	(&host{max: 1}).serve(t, s, "old")
	stranger := &host{max: 5, refuses: &protocol.Error{Code: "not-found", Message: "not found: " + core.UnknownProject("shop")}}
	stranger.serve(t, s, "stranger")
	good := &host{max: 5, instance: oneInstance}
	good.serve(t, s, "good")
	offloadTo(t, s, "off,restarting,old,stranger,good")
	ctx := context.Background()

	preview, err := PreviewOffload(ctx, s, check)
	if err != nil || preview.Host.Name != "stranger" || skipped(preview) != "off restarting old" || stranger.commands() != "" {
		t.Fatalf("preview %+v, %v, %q", preview, err, stranger.commands())
	}
	var tried []string
	got, ran, err := RunOffloaded(ctx, s, check, Hooks{Trying: func(h core.Host, r runs.Request) { tried = append(tried, h.Name) }})
	if err != nil || got.Local || got.Host.Name != "good" || got.Commit != testgit.Head(t, work) || ran.Local.Host != "good" ||
		ran.Local.Commit != got.Commit || skipped(got) != "off restarting old stranger" || strings.Join(tried, " ") != "stranger good" || restarting.commands() != "" {
		t.Fatalf("%+v, %+v, %v, tried %v", got, ran, err, tried)
	}
}

func TestOffloadAsksForTheProjectFromProtocolSix(t *testing.T) {
	s, _ := offloadStore(t)
	stranger := &host{max: 6, noProject: true}
	stranger.serve(t, s, "stranger")
	mute := &host{max: 6, mute: true}
	mute.serve(t, s, "mute")
	current := &host{max: 6, instance: oneInstance}
	current.serve(t, s, "current")
	older := &host{max: 5, instance: otherInstance}
	older.serve(t, s, "older")
	ctx := context.Background()

	offloadTo(t, s, "stranger,mute,current")
	began := time.Now()
	preview, err := PreviewOffload(ctx, s, check)
	if err != nil || preview.Host.Name != "current" || preview.ProjectUnchecked || skipped(preview) != "stranger mute" ||
		time.Since(began) > DialTimeout+testwait.Scaled(2*time.Second) {
		t.Fatalf("%+v, %v after %v", preview, err, time.Since(began))
	}
	if got, _, err := RunOffloaded(ctx, s, check, Hooks{}); err != nil || got.Host.Name != "current" || skipped(got) != "stranger mute" ||
		strings.Contains(stranger.commands(), protocol.CmdRun) {
		t.Fatalf("%+v, %v, %q", got, err, stranger.commands())
	}
	offloadTo(t, s, "older")
	preview, err = PreviewOffload(ctx, s, check)
	if err != nil || preview.Host.Name != "older" || !preview.ProjectUnchecked || older.commands() != "" {
		t.Fatalf("%+v, %v, %q", preview, err, older.commands())
	}
}

func TestOffloadPassesOverAStoppingService(t *testing.T) {
	s, _ := offloadStore(t)
	(&host{max: 5, refuses: &protocol.Error{Code: "runtime", Message: protocol.Stopping}}).serve(t, s, "stopping")
	(&host{max: 5, instance: oneInstance}).serve(t, s, "next")
	offloadTo(t, s, "stopping,next")
	got, _, err := RunOffloaded(context.Background(), s, check, Hooks{})
	if err != nil || got.Host.Name != "next" || skipped(got) != "stopping" {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestOffloadKeepsAFolderOfARepositoryHere(t *testing.T) {
	s, work := offloadStore(t)
	testgit.Commit(t, work, "two", map[string]string{"sub/Makefile": "check:\n"})
	testgit.Run(t, work, "push", "-q", "origin", "main")
	ctx := context.Background()
	if _, err := s.AddProject(ctx, filepath.Join(work, "sub"), "sub"); err != nil {
		t.Fatal(err)
	}
	h := &host{max: 6}
	h.serve(t, s, "ci")
	offloadTo(t, s, "ci")
	req := runs.Request{Project: "sub", Recipe: "check"}
	_, _, err := RunOffloaded(ctx, s, req, Hooks{})
	if !errors.Is(err, core.ErrSubdirectory) || !errors.Is(err, ErrNoMachine) || errors.Is(err, core.ErrNoPushedCommit) || h.commands() != "" {
		t.Fatalf("%v, %q", err, h.commands())
	}
	offloadTo(t, s, "ci,"+core.LocalMachine)
	if got, _, err := RunOffloaded(ctx, s, req, Hooks{}); err != nil || !got.Local || skipped(got) != "ci" || h.commands() != "" {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestOffloadTriesNoOtherHostOnceTheRunMayBeTaken(t *testing.T) {
	for name, first := range map[string]*host{
		"breaks":  {max: 5, instance: oneInstance, breaks: true},
		"silent":  {max: 5, silent: true},
		"recipe":  {max: 5, refuses: &protocol.Error{Code: "not-found", Message: `unknown recipe: the project "shop" has no recipe "check"`}},
		"commit":  {max: 5, refuses: &protocol.Error{Code: "invalid-request", Message: "commit x " + core.NotOnRemote + ` "origin"`}},
		"runtime": {max: 5, refuses: &protocol.Error{Code: "runtime", Message: "disk full"}},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := offloadStore(t)
			first.serve(t, s, "first")
			second := &host{max: 5}
			second.serve(t, s, "second")
			offloadTo(t, s, "first,second,"+core.LocalMachine)
			got, _, err := RunOffloaded(context.Background(), s, check, Hooks{})
			if err == nil || got.Local || second.commands() != "" || len(got.Skipped) != 0 {
				t.Fatalf("%+v, %v, second %q", got, err, second.commands())
			}
			if (name == "commit") != errors.Is(err, core.ErrNoPushedCommit) {
				t.Fatalf("error %v", err)
			}
		})
	}
}

func TestOffloadStartsNothingOnAHostWithoutAPushedCommit(t *testing.T) {
	s, work := offloadStore(t)
	h := &host{max: 5}
	h.serve(t, s, "ci")
	offloadTo(t, s, "ci")
	testgit.Commit(t, work, "two", map[string]string{"new": "x"})
	ctx := context.Background()
	got, _, err := RunOffloaded(ctx, s, check, Hooks{})
	if !errors.Is(err, core.ErrNotPushed) || !errors.Is(err, ErrNoMachine) || got.Local || skipped(got) != "ci" || h.commands() != "" {
		t.Fatalf("%+v, %v", got, err)
	}
	offloadTo(t, s, "ci,"+core.LocalMachine)
	if got, _, err = RunOffloaded(ctx, s, check, Hooks{}); err != nil || !got.Local || skipped(got) != "ci" || h.commands() != "" {
		t.Fatalf("%+v, %v", got, err)
	}
	// A commit that is named is the host's to check.
	req := check
	req.Commit = strings.Repeat("a", 40)
	if got, _, err = RunOffloaded(ctx, s, req, Hooks{}); err != nil || got.Host.Name != "ci" || got.Commit != req.Commit {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestOffloadRunsHereOnlyWhereTheSettingSaysSo(t *testing.T) {
	s, _ := offloadStore(t)
	ctx := context.Background()
	local := func() bool {
		t.Helper()
		got, err := PreviewOffload(ctx, s, check)
		if err != nil {
			t.Fatal(err)
		}
		return got.Local
	}
	if !local() {
		t.Fatal("no setting: not local")
	}
	gone(t, s, "ci")
	offloadTo(t, s, "ci")
	if _, err := PreviewOffload(ctx, s, check); !errors.Is(err, ErrNoMachine) {
		t.Fatalf("no host left: %v", err)
	}
	never := ""
	if _, err := s.SetProjectOffload(ctx, "shop", core.OffloadChange{Patterns: &never}); err != nil {
		t.Fatal(err)
	}
	if !local() {
		t.Fatal("never offload: not local")
	}
	if _, err := s.SetProjectOffload(ctx, "shop", core.OffloadChange{InheritPatterns: true}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.RemoveHost(ctx, "ci"); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewOffload(ctx, s, check); !errors.Is(err, ErrNoMachine) {
		t.Fatalf("emptied order: %v", err)
	}
}

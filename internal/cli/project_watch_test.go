package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func TestProjectWatchIsSetShownAndSwitchedOff(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	_, before, _ := run(t, "project", "list")
	if strings.Contains(before, "WATCH") {
		t.Fatalf("list without watch has a column: %q", before)
	}
	code, out, errOut := run(t, "--output", "json", "project", "set", "shop", "--watch-branches", "main,release/*",
		"--watch-tags", "v*", "--watch-recipe", "test", "--watch-interval", "45")
	r := decodeRun(t, out)
	if code != 0 || r["watch_branches"] != "main,release/*" || r["watch_tags"] != "v*" || r["watch_recipe"] != "test" || r["watch_interval"] != float64(45) {
		t.Fatalf("set: code %d, out %q, err %q", code, out, errOut)
	}
	_, out, _ = run(t, "--output", "json", "project", "show", "shop")
	if r := decodeRun(t, out); r["watch_branches"] != "main,release/*" || r["watch_interval"] != float64(45) || r["watch_error"] != "" {
		t.Fatalf("show: %q", out)
	}
	if _, out, _ = run(t, "project", "list"); !strings.Contains(out, "WATCH") || !strings.Contains(out, "branch:main") {
		t.Fatalf("list: %q", out)
	}
	refuseWatch(t)
	if code, out, _ := run(t, "--output", "json", "project", "set", "shop", "--watch-branches", "", "--watch-tags", ""); code != 0 ||
		decodeRun(t, out)["watch_branches"] != "" {
		t.Fatalf("switch off: code %d, out %q", code, out)
	}
	if _, out, _ = run(t, "project", "list"); strings.Contains(out, "WATCH") {
		t.Fatalf("list after off has the column: %q", out)
	}
}

func refuseWatch(t *testing.T) {
	t.Helper()
	for _, args := range [][]string{{"--watch-interval", "29"}, {"--watch-interval", "0"}, {"--watch-branches", "a b"}} {
		if code, _, _ := run(t, append([]string{"project", "set", "shop"}, args...)...); code != 2 {
			t.Fatalf("%v: code %d, want 2", args, code)
		}
	}
}

func TestStatusAndHistoryShowOriginAndWatchError(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	branches, recipe := "main", "show"
	if _, err := s.SetWatch(ctx, "shop", core.WatchChange{Branches: &branches, Recipe: &recipe}); err != nil {
		t.Fatal(err)
	}
	// Polls of a project without a remote store the failure as its message.
	if _, err := runs.Poll(ctx, s, "shop"); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, "--output", "json", "test", "status")
	if code != 0 || strings.TrimSpace(out) != "[]" || !strings.Contains(errOut, "project shop: automatic runs:") {
		t.Fatalf("status: code %d, out %q, err %q", code, out, errOut)
	}
	if _, out, _ = run(t, "--output", "json", "project", "show", "shop"); decodeRun(t, out)["watch_error"] == "" {
		t.Fatalf("show has no message: %q", out)
	}
	if _, out, _ = run(t, "project", "list"); !strings.Contains(out, "WATCH_ERROR") {
		t.Fatalf("list: %q", out)
	}
	if code, out, _ := run(t, "--output", "json", "test", "history"); code != 0 || strings.Contains(out, "origin") {
		t.Fatalf("history without poll runs: %q", out)
	}
}

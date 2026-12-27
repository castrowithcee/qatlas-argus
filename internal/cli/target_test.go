package cli

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// targetProject is commitProject with the branch feature on the remote and main moved on after it. It returns the
// commit of feature and the tip of main.
func targetProject(t *testing.T) (feature, tip string) {
	t.Helper()
	branch, _, work, remote := commitProjectAt(t)
	run(t, "project", "set", "shop", "--remote", "upstream")
	for _, side := range []string{"feature", "main"} {
		testgit.Run(t, work, "checkout", "-q", "-B", side, branch)
		testgit.Commit(t, work, side, map[string]string{side + ".txt": side})
		testgit.Run(t, work, "push", "-q", remote, side)
		tip = testgit.Head(t, work)
		if side == "feature" {
			feature = tip
		}
	}
	return feature, tip
}

func TestTestRunTargetShowsInEveryOutput(t *testing.T) {
	feature, tip := targetProject(t)
	if code, _, errOut := run(t, "test", "run", "shop", "show", "--target", "main"); code != 2 || !strings.Contains(errOut, "--commit") {
		t.Fatalf("target without commit: code %d, err %q", code, errOut)
	}
	code, out, errOut := run(t, "--output", "json", "test", "run", "shop", "show", "--commit", feature, "--target", "main")
	r := decodeRun(t, out)
	if code != 0 || r["commit"] != feature || r["target_branch"] != "main" || r["target_commit"] != tip {
		t.Fatalf("run: code %d, out %q, err %q", code, out, errOut)
	}
	id := r["id"].(string)
	if list := jsonList(t, "test", "history"); len(list) != 1 || list[0]["target_branch"] != "main" || list[0]["target_commit"] != tip {
		t.Fatalf("history json: %v", list)
	}
	if _, out, _ := run(t, "--output", "json", "test", "result", id); decodeRun(t, out)["target_commit"] != tip {
		t.Fatalf("result json: %q", out)
	}
	for _, args := range [][]string{{"test", "history"}, {"test", "result", id}} {
		if _, out, _ := run(t, args...); !strings.Contains(out, "main") || !strings.Contains(out, tip[:12]) || strings.Contains(out, tip) {
			t.Fatalf("%v table: %q", args, out)
		}
	}
}

func TestHostListsShowTheTargetColumns(t *testing.T) {
	got := remoteColumns(runs.ListColumns, map[string]bool{"commit": true, "target": true, "reason": true})
	want := runs.List([]runs.Run{{Commit: "a", TargetBranch: "main", Reason: "x"}}, time.Now(), true).Columns
	if !slices.Equal(got, want) {
		t.Fatalf("columns %v, want %v", got, want)
	}
}

package cli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/helptopics"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// pushedProject adds the project "shop" whose directory is committed and pushed to its origin, and returns the
// directory.
func pushedProject(t *testing.T) string {
	t.Helper()
	for _, tool := range []string{"make", "sleep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	setup(t)
	dir := filepath.Join(t.TempDir(), "shop")
	testgit.Init(t, t.TempDir())
	testgit.Run(t, t.TempDir(), "init", "-q", "-b", "main", dir)
	testgit.Commit(t, dir, "one", map[string]string{"Makefile": testMakefile})
	remote := filepath.Join(t.TempDir(), "remote.git")
	testgit.Run(t, dir, "init", "-q", "--bare", remote)
	testgit.Run(t, dir, "remote", "add", "origin", "file:///"+strings.TrimLeft(filepath.ToSlash(remote), "/"))
	testgit.Run(t, dir, "push", "-q", "origin", "main")
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatalf("add: %s", errOut)
	}
	return dir
}

// fails runs the command, which must fail and name each of want on standard error.
func fails(t *testing.T, args []string, want ...string) {
	t.Helper()
	code, out, errOut := run(t, args...)
	if code == 0 {
		t.Fatalf("%v succeeded: %q", args, out)
	}
	for _, w := range want {
		if !strings.Contains(errOut, w) {
			t.Errorf("%v: %q lacks %q", args, errOut, w)
		}
	}
}

func jsonObject(t *testing.T, args ...string) map[string]any {
	t.Helper()
	var got map[string]any
	out := ok(t, append([]string{"--output", "json"}, args...)...)
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v: %q: %v", args, out, err)
	}
	return got
}

func TestOffloadShowAndSet(t *testing.T) {
	setup(t)
	ok(t, "host", "add", "ci", freePort(t))
	if got := jsonObject(t, "offload", "show"); got["recipes"] != "" || got["order"] != "" {
		t.Fatalf("show without a setting: %v", got)
	}
	ok(t, "offload", "set", "--recipes", "test, test-e2e", "--order", "CI,:LOCAL")
	if got := jsonObject(t, "offload", "set", "--recipes", "*"); got["recipes"] != "*" || got["order"] != "ci,:local" {
		t.Fatalf("set the recipes: %v", got)
	}
	if got := jsonObject(t, "offload", "set", "--order", ""); got["recipes"] != "*" || got["order"] != "" {
		t.Fatalf("empty the order: %v", got)
	}
	if got := jsonObject(t, "offload", "set", "--recipes", ""); got["recipes"] != "" {
		t.Fatalf("empty the recipes: %v", got)
	}
	if out := ok(t, "offload", "show"); !strings.Contains(out, "RECIPES") {
		t.Errorf("text: %q", out)
	}
	fails(t, []string{"offload", "set"}, "--recipes or --order")
	fails(t, []string{"offload", "set", "--order", "nope"}, "nope", "qargus host list")
	fails(t, []string{"--host", "ci", "offload", "show"}, "--host does not apply")
}

func TestProjectOffload(t *testing.T) {
	dir := setup(t)
	ok(t, "project", "add", dir)
	ok(t, "host", "add", "ci", freePort(t))
	show := func() (any, any) {
		got := jsonObject(t, "project", "show", "shop")
		return got["offload_recipes"], got["offload_order"]
	}
	if r, o := show(); r != nil || o != nil {
		t.Fatalf("inherited: %v %v", r, o)
	}
	if out := ok(t, "project", "show", "shop"); !strings.Contains(out, "inherited") {
		t.Errorf("text: %q", out)
	}
	ok(t, "project", "set", "shop", "--offload-recipes", "test", "--offload-order", "ci,:local")
	if r, o := show(); r != "test" || o != "ci,:local" {
		t.Fatalf("set: %v %v", r, o)
	}
	if got := jsonObject(t, "project", "set", "shop", "--offload-never"); got["offload_recipes"] != "" || got["offload_order"] != "ci,:local" {
		t.Fatalf("never: %v", got)
	}
	if out := ok(t, "project", "show", "shop"); !strings.Contains(out, "never") {
		t.Errorf("text: %q", out)
	}
	for _, bad := range [][]string{
		{"--offload-recipes", ""}, {"--offload-recipes", " , "}, {"--offload-order", ""},
		{"--offload-never", "--offload-recipes", "test"}, {"--offload-never", "--inherit-offload-recipes"},
		{"--offload-order", "ci", "--inherit-offload-order"},
	} {
		fails(t, append([]string{"project", "set", "shop"}, bad...), "invalid-request")
	}
	ok(t, "project", "set", "shop", "--inherit-offload-recipes")
	if r, o := show(); r != nil || o != "ci,:local" {
		t.Fatalf("inherit the recipes: %v %v", r, o)
	}
	ok(t, "project", "set", "shop", "--inherit-offload-order")
	if _, o := show(); o != nil {
		t.Fatalf("inherit the order: %v", o)
	}
}

func TestHostRemoveNamesTheOrders(t *testing.T) {
	dir := setup(t)
	ok(t, "project", "add", dir)
	ok(t, "host", "add", "ci", freePort(t))
	ok(t, "host", "add", "other", freePort(t))
	ok(t, "offload", "set", "--order", "ci,other")
	ok(t, "project", "set", "shop", "--offload-order", "ci")
	code, out, errOut := run(t, "--output", "json", "host", "remove", "ci", "--yes")
	for _, want := range []string{`"dropped_from_device_order":true`, `"dropped_from_project_orders":"shop"`, `"device_order_empty":false`, `"empty_project_orders":"shop"`} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("code %d, out %q lacks %s", code, out, want)
		}
	}
	if !strings.Contains(errOut, "project shop is empty") || !strings.Contains(errOut, "do not start") {
		t.Errorf("err %q", errOut)
	}
	code, out, errOut = run(t, "host", "remove", "other", "--yes")
	if code != 0 || !strings.Contains(out, "DEVICE_ORDER_EMPTY") || !strings.Contains(errOut, "order of this machine is empty") {
		t.Errorf("code %d, out %q, err %q", code, out, errOut)
	}
}

func TestTestRunOffloadWithoutAHost(t *testing.T) {
	dir := pushedProject(t)
	head := testgit.Head(t, dir)
	ok(t, "host", "add", "gone", freePort(t))
	plain := jsonObject(t, "test", "run", "shop", "green")
	ok(t, "offload", "set", "--recipes", "gre*,red", "--order", "gone")
	fails(t, []string{"test", "run", "shop", "green"}, "host gone left out", "not reachable", "no machine", "--local")
	fails(t, []string{"--host", "gone", "test", "run", "shop", "green", "--local"}, "--host and --local")
	fails(t, []string{"test", "run", "shop", "green", "--target", "main"}, "--target needs --commit")
	fails(t, []string{"test", "run", "shop", "green", "--repeat"}, "--repeat needs --commit")
	if got := jsonList(t, "test", "history", "shop"); len(got) != 1 {
		t.Fatalf("a refused run is in the history: %v", got)
	}
	if code, _, errOut := run(t, "test", "run", "shop", "green", "--local"); code != 0 || strings.Contains(errOut, "offload") || strings.Contains(errOut, "left out") {
		t.Fatalf("--local: code %d, err %q", code, errOut)
	}

	ok(t, "offload", "set", "--order", "gone,:local")
	code, out, errOut := run(t, "--output", "json", "test", "run", "shop", "green", "--commit", head)
	if got := decodeRun(t, out); code != 0 || got["commit"] != head || !strings.Contains(errOut, "host gone left out") ||
		!strings.Contains(errOut, "running on this machine") {
		t.Fatalf("fallback: code %d, out %q, err %q", code, out, errOut)
	}
	got := jsonObject(t, "test", "run", "shop", "green")
	for name := range plain {
		if _, ok := got[name]; !ok {
			t.Errorf("the fallback lacks %q", name)
		}
	}
	if len(got) != len(plain) {
		t.Errorf("fields: %v, want those of %v", got, plain)
	}

	if err := os.WriteFile(filepath.Join(dir, "new.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	ok(t, "test", "run", "shop", "green")
	ok(t, "offload", "set", "--order", "gone")
	fails(t, []string{"test", "run", "shop", "green"}, "not committed", "Commit and push", "--local")
}

func TestOffloadWatchSendsNothingAfterASignal(t *testing.T) {
	sig, cancel := context.WithCancel(context.Background())
	aborted := 0
	w := &offloadWatch{sig: sig, abort: func() { aborted++ }}
	w.trying(core.Host{Name: "a"})
	if h, sent := w.sent(); !sent || h.Name != "a" || aborted != 0 {
		t.Fatalf("%v %v %d", h, sent, aborted)
	}
	cancel()
	w.refused()
	w.trying(core.Host{Name: "b"})
	if _, sent := w.sent(); sent || aborted != 2 {
		t.Fatalf("sent %v, aborted %d", sent, aborted)
	}
}

// TestOffloadTopicCommandsRun runs every setting the help topic offloading shows, in the order it shows them.
func TestOffloadTopicCommandsRun(t *testing.T) {
	dir := setup(t)
	ok(t, "project", "add", dir)
	ran := 0
	for _, line := range strings.Split(helptopics.Offload, "\n") {
		cmd, found := strings.CutPrefix(line, "    qargus ")
		if !found || strings.HasPrefix(cmd, "test run ") {
			continue
		}
		args := strings.Fields(cmd)
		for i, a := range args {
			args[i] = strings.Trim(a, `"`)
		}
		ok(t, args...)
		ran++
	}
	if ran < 8 {
		t.Fatalf("ran %d commands of the topic", ran)
	}
	if out := ok(t, "help", "offloading"); !strings.Contains(out, "No forwarding") {
		t.Errorf("help offloading: %q", out)
	}
}

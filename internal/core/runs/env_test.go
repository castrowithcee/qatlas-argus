package runs

import (
	"context"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const showEnv = "show:\n\t@echo \"run=$$QARGUS_RUN slug=$$QARGUS_RUN_SLUG project=$$QARGUS_PROJECT recipe=$$QARGUS_RECIPE " +
	"commit=[$$QARGUS_COMMIT] tmp=$$QARGUS_TMP tmpdir=$$TMPDIR temp=$$TEMP\"; test -d \"$$QARGUS_TMP\" && echo exists\n"

// envOf reads the variables the recipe printed.
func envOf(t *testing.T, out string) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, f := range strings.Fields(strings.SplitN(out, "\n", 2)[0]) {
		k, v, _ := strings.Cut(f, "=")
		m[k] = v
	}
	if !strings.Contains(out, "exists") {
		t.Fatalf("the recipe found no temporary directory: %q", out)
	}
	return m
}

func TestRecipeSeesTheVariablesOfItsRun(t *testing.T) {
	t.Setenv("QARGUS_COMMIT", "stale")
	t.Setenv("QARGUS_TMP", "stale")
	tmpdir, temp := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", tmpdir)
	t.Setenv("TEMP", temp)
	s := openStore(t)
	project(t, s, "make", "Makefile", showEnv)
	r, out := runToEnd(t, s, "show")
	got := envOf(t, out)
	if r.State != Passed || got["run"] != r.ID || got["project"] != "shop" || got["recipe"] != "show" || got["commit"] != "[]" {
		t.Fatalf("run %s, env %v", show(r), got)
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}$`).MatchString(got["slug"]) || got["tmp"] != tmpDir(s, r.ID) {
		t.Fatalf("env %v", got)
	}
	if got["tmpdir"] != tmpdir || got["temp"] != temp {
		t.Fatalf("inherited variables changed: %v", got)
	}
	if _, err := os.Stat(got["tmp"]); !os.IsNotExist(err) {
		t.Fatalf("the temporary directory is left: %v", err)
	}
}

func TestRecipeEnvKeepsInheritedVariablesAndReplacesItsOwn(t *testing.T) {
	t.Setenv("KEEP_ME", "1")
	t.Setenv("QARGUS_RUN", "stale")
	t.Setenv("QARGUS_COMMIT", "stale")
	h := &Handle{s: openStore(t), run: Run{ID: "abc", Project: "shop", Recipe: "show"}}
	count := map[string]int{}
	for _, kv := range h.recipeEnv() {
		k, v, _ := strings.Cut(kv, "=")
		count[k]++
		if k == "QARGUS_RUN" && v != "abc" || k == "KEEP_ME" && v != "1" {
			t.Fatalf("variable %s", kv)
		}
	}
	if count["QARGUS_RUN"] != 1 || count["KEEP_ME"] != 1 || count["QARGUS_COMMIT"] != 0 || count["QARGUS_TMP"] != 1 {
		t.Fatalf("counts %v", count)
	}
	if runtime.GOOS == "windows" && !isRecipeVar("qargus_run") || runtime.GOOS != "windows" && isRecipeVar("qargus_run") {
		t.Fatalf("case of names on %s", runtime.GOOS)
	}
}

func TestRecipeEnvHasTheCommitAndKeepsTMP(t *testing.T) {
	t.Setenv("TMP", "keep")
	h := &Handle{s: openStore(t), run: Run{ID: "abc", Project: "shop", Recipe: "show", Commit: "0123abcd"}}
	env := "\n" + strings.Join(h.recipeEnv(), "\n") + "\n"
	if !strings.Contains(env, "\nQARGUS_COMMIT=0123abcd\n") || !strings.Contains(env, "\nTMP=keep\n") {
		t.Fatalf("env %q", env)
	}
}

func TestConcurrentRunsGetOwnValues(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingRuns, "2")
	project(t, s, "make", "Makefile", showEnv)
	var hs []*Handle
	for range 2 {
		h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "show"})
		if err != nil {
			t.Fatal(err)
		}
		hs = append(hs, h)
	}
	seen := map[string]bool{}
	for _, h := range hs {
		r, err := h.Wait()
		if err != nil || r.State != Passed {
			t.Fatalf("run %s, err %v", show(r), err)
		}
		out, _ := os.ReadFile(r.Log)
		got := envOf(t, string(out))
		for _, k := range []string{"run", "slug", "tmp"} {
			if seen[k+got[k]] {
				t.Fatalf("%s %s is shared", k, got[k])
			}
			seen[k+got[k]] = true
		}
	}
}

func TestTmpDirIsPrivateAndGoneAfterEveryEnd(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "ok:\n\t@test -d \"$$QARGUS_TMP\"\nbad:\n\t@test -d \"$$QARGUS_TMP\"; exit 3\n")
	for recipe, want := range map[string]State{"ok": Passed, "bad": Failed} {
		if r, _ := runToEnd(t, s, recipe); r.State != want {
			t.Fatalf("%s: %s", recipe, show(r))
		}
	}
	h, _ := startChildTree(t, s, "polite")
	dir := tmpDir(s, h.Run().ID)
	info, err := os.Stat(dir)
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("temporary directory: %v, %v", info, err)
	}
	h.Cancel()
	if r, err := h.Wait(); err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	if left, _ := os.ReadDir(tmpDir(s, "")); len(left) != 0 {
		t.Fatalf("temporary directories left: %v", left)
	}
}

func TestTmpDirIsGoneAfterTimeout(t *testing.T) {
	s := openStore(t)
	setBudget(t, s, SettingTimeout, "1s")
	h, _ := startChildTree(t, s, "polite")
	if r, err := h.Wait(); err != nil || r.Reason != ReasonTimeout {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	if _, err := os.Stat(tmpDir(s, h.Run().ID)); !os.IsNotExist(err) {
		t.Fatalf("the temporary directory is left: %v", err)
	}
}

func TestTmpDirOfLostRunIsRemoved(t *testing.T) {
	s := openStore(t)
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES ('gone', 'p', 'test', 'just', '2026-01-02T03:04:05Z', 'running', '/x.log')`); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(tmpDir(s, "gone"), 0o700); err != nil {
		t.Fatal(err)
	}
	if r, err := Get(context.Background(), s, "gone"); err != nil || r.State != Lost {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	if _, err := os.Stat(tmpDir(s, "gone")); !os.IsNotExist(err) {
		t.Fatalf("the temporary directory is left: %v", err)
	}
}

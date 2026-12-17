package runs

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestCacheStaysBetweenRunsOfAProjectAndDiffersBetweenProjects(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "put:\n\t@echo kept > \"$$QARGUS_CACHE/f\"\nget:\n\t@cat \"$$QARGUS_CACHE/f\"\n")
	if r, out := runToEnd(t, s, "put"); r.State != Passed {
		t.Fatalf("put: %s %q", show(r), out)
	}
	r, out := runToEnd(t, s, "get")
	if r.State != Passed || strings.TrimSpace(out) != "kept" {
		t.Fatalf("get: %s %q", show(r), out)
	}
	if info, err := os.Stat(s.CacheDir(r.ProjectID)); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("cache directory: %v, %v", info, err)
	}
	var used int64
	if err := s.SQL().QueryRow(`SELECT used_at FROM cache_use WHERE project_id = ?`, r.ProjectID).Scan(&used); err != nil || used == 0 {
		t.Fatalf("time of use: %d, %v", used, err)
	}
	a := (&Handle{s: s, run: Run{ID: "a", ProjectID: "p1"}}).recipeEnv()
	b := (&Handle{s: s, run: Run{ID: "b", ProjectID: "p2"}}).recipeEnv()
	if pa, pb := cacheOf(a), cacheOf(b); pa == "" || pa == pb || pa != s.CacheDir("p1") {
		t.Fatalf("caches %q and %q", pa, pb)
	}
}

func cacheOf(env []string) string {
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "QARGUS_CACHE="); ok {
			return v
		}
	}
	return ""
}

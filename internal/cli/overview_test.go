package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

func overviewRowsOf(t *testing.T) map[string][]map[string]any {
	t.Helper()
	code, out, errOut := run(t, "--output", "json", "overview")
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); code != 0 || err != nil {
		t.Fatalf("overview: code %d, out %q, err %q, %v", code, out, errOut, err)
	}
	bySection := map[string][]map[string]any{}
	for _, r := range list {
		bySection[r["section"].(string)] = append(bySection[r["section"].(string)], r)
	}
	return bySection
}

func endRun(t *testing.T, s *core.Store, id, project, recipe, state, at string) {
	t.Helper()
	var pid string
	if err := s.SQL().QueryRow(`SELECT id FROM projects WHERE name = ?`, project).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, log_path)
		VALUES (?, ?, ?, 'make', ?, ?, ?, '/x')`, id, pid, recipe, at, at, state); err != nil {
		t.Fatal(err)
	}
}

func TestOverviewNamesFailuresCodeAndHosts(t *testing.T) {
	old := daemonHost
	t.Cleanup(func() { daemonHost = old })
	// A systemd that does not answer: the row of the service is an error or unsupported, never the real one.
	daemonHost = daemon.Host{Run: func(context.Context, string, ...string) ([]byte, error) { return nil, os.ErrPermission }}
	dir := setup(t)
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatal(errOut)
	}
	if got := overviewRowsOf(t); len(got["failed"]) != 0 || len(got["code"]) != 0 || len(got["host"]) != 0 || len(got["service"]) != 1 {
		t.Fatalf("idle: %v", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "big.go"), []byte("package big\n"+strings.Repeat("var _ = 1\n", 3000)), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	endRun(t, s, "aaaa", "shop", "check", "failed", "2026-01-01T00:00:01Z")
	for name, addr := range map[string]string{"ci": fakeService(t, "tcp", "127.0.0.1:0", helloAnswer), "gone": freePort(t)} {
		if code, _, errOut := run(t, "host", "add", name, addr); code != 0 {
			t.Fatal(errOut)
		}
	}
	got := overviewRowsOf(t)
	checkFailedAndCode(t, got)
	checkHosts(t, got["host"])
	endRun(t, s, "bbbb", "shop", "check", "cancelled", "2026-01-01T00:00:02Z")
	if got = overviewRowsOf(t); len(got["failed"]) != 1 {
		t.Fatalf("a cancelled run hid the failure: %v", got["failed"])
	}
	endRun(t, s, "cccc", "shop", "check", "passed", "2026-01-01T00:00:03Z")
	if got = overviewRowsOf(t); len(got["failed"]) != 0 {
		t.Fatalf("a pass left the failure: %v", got["failed"])
	}
}

func TestOverviewNamesAFailedQueryUntilOneSucceeds(t *testing.T) {
	dir := setup(t)
	if code, _, errOut := run(t, "project", "add", dir); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := run(t, "project", "set", "shop", "--watch-branches", "main", "--watch-recipe", "check"); code != 0 {
		t.Fatal(errOut)
	}
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	for _, msg := range []string{"", "no \"answer\"", ""} {
		if _, err := s.SQL().Exec(`UPDATE projects SET watch_error = ?`, msg); err != nil {
			t.Fatal(err)
		}
		got := overviewRowsOf(t)["watch"]
		if msg == "" && len(got) != 0 {
			t.Fatalf("a row without a failed query: %v", got)
		}
		if msg != "" && (len(got) != 1 || got[0]["project"] != "shop" || got[0]["state"] != "failed" || got[0]["error"] != msg) {
			t.Fatalf("watch: %v", got)
		}
	}
}

func checkFailedAndCode(t *testing.T, got map[string][]map[string]any) {
	t.Helper()
	if f := got["failed"]; len(f) != 1 || f[0]["id"] != "aaaa" || f[0]["project"] != "shop" || f[0]["recipe"] != "check" || f[0]["state"] != "failed" {
		t.Fatalf("failed: %v", got["failed"])
	}
	if c := got["code"]; len(c) != 1 || c[0]["project"] != "shop" || c[0]["state"] != "checked" || c[0]["violations"].(float64) < 1 {
		t.Fatalf("code: %v", got["code"])
	}
}

func checkHosts(t *testing.T, hosts []map[string]any) {
	t.Helper()
	states := map[any]any{}
	for _, h := range hosts {
		states[h["name"]] = h["state"]
	}
	if len(states) != 2 || states["ci"] != "reachable" || states["gone"] != "unreachable" {
		t.Fatalf("hosts: %v", hosts)
	}
}

func TestOverviewDoesNotTakeHost(t *testing.T) {
	setup(t)
	if code, _, errOut := run(t, "overview", "--host", "ci"); code == 0 || !strings.Contains(errOut, "--host does not apply") {
		t.Fatalf("code %d, err %q", code, errOut)
	}
}

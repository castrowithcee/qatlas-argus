package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// showProject is a project with three make targets: one whose last run was lost after a pass, one that passed
// and one that never ran.
func showProject(t *testing.T) {
	t.Helper()
	dir := setup(t)
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("check:\n\ttrue\nbuild:\n\ttrue\nfresh:\n\ttrue\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "project", "add", dir)
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, state, log_path)
		SELECT v.id, p.id, v.recipe, 'make', v.at, v.at, v.state, '/x' FROM projects p, (
			SELECT 'r1' AS id, 'check' AS recipe, '2026-01-02T03:04:05Z' AS at, 'passed' AS state
			UNION ALL SELECT 'r2', 'check', '2026-01-02T03:04:06Z', 'lost'
			UNION ALL SELECT 'r3', 'build', '2026-01-02T03:04:07Z', 'passed') v`); err != nil {
		t.Fatal(err)
	}
}

func TestProjectShowNamesTheLastRunOfEachRecipe(t *testing.T) {
	showProject(t)
	code, out, errOut := run(t, "--output", "json", "project", "show", "shop")
	var shown struct {
		Junit   *string
		Recipes []struct {
			Source, Name string
			LastRun      *struct{ ID, State, Started string } `json:"last_run"`
		}
	}
	if err := json.Unmarshal([]byte(out), &shown); code != 0 || err != nil || shown.Junit == nil || len(shown.Recipes) != 3 {
		t.Fatalf("code %d, out %q, err %v %q", code, out, err, errOut)
	}
	for i, want := range []string{"r2 lost 2026-01-02T03:04:06Z", "r3 passed 2026-01-02T03:04:07Z", ""} {
		got := ""
		if l := shown.Recipes[i].LastRun; l != nil {
			got = l.ID + " " + l.State + " " + l.Started
		}
		if got != want || shown.Recipes[i].Source != "make" {
			t.Errorf("recipe %+v: last run %q, want %q", shown.Recipes[i], got, want)
		}
	}
}

func TestProjectShowWorksInEveryFormat(t *testing.T) {
	showProject(t)
	for format, want := range map[string][]string{
		"table":   {"make check lost 2026-01-02T03:04:06Z r2", "make fresh never run"},
		"compact": {"recipe=make check lost 2026-01-02T03:04:06Z r2", "recipe=make fresh never run"},
		"toon":    {"r2", "lost", "fresh"},
	} {
		code, out, errOut := run(t, "--output", format, "project", "show", "shop")
		for _, w := range want {
			if code != 0 || !strings.Contains(out, w) {
				t.Errorf("%s: code %d, no %q in %q %q", format, code, w, out, errOut)
			}
		}
	}
}

func TestProjectShowNamesARunnerItCannotRead(t *testing.T) {
	dir := setup(t)
	if err := os.WriteFile(filepath.Join(dir, "justfile"), []byte("build:\n\techo hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "project", "add", dir)
	t.Setenv("PATH", t.TempDir())
	for _, format := range []string{"json", "table"} {
		if code, out, _ := run(t, "--output", format, "project", "show", "shop"); code != 0 || !strings.Contains(out, "just is not installed") {
			t.Errorf("%s: code %d, out %q", format, code, out)
		}
	}
}

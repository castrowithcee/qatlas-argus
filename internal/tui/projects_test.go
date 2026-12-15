package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func typeText(m *model, s string) {
	for _, r := range s {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func enter(m *model) { m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) }

// invent adds projects with made-up paths and sets what their directories would show, so the screens do not
// depend on the file system.
func invent(t *testing.T, m *model) {
	t.Helper()
	for _, p := range [][2]string{{"shop", "/home/example/shop"}, {"blog", "/home/example/blog"}, {"old", "/home/example/old"}} {
		_, err := m.store.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES (?, ?, ?, ?)`,
			p[0], p[0], p[1], "2026-01-02T03:04:05Z")
		if err != nil {
			t.Fatal(err)
		}
	}
	m.reloadProjects()
	shape(m)
}

// shape sets what the invented directories would show; a reload would read the missing directories again.
func shape(m *model) {
	defer m.refresh()
	for i := range m.projects.overview {
		switch o := &m.projects.overview[i]; o.Name {
		case "shop":
			o.Exists, o.Git, o.Runners = true, &core.GitState{Branch: "main", Commit: "1a2b3c4"}, []string{"just", "make"}
			m.projects.recipes[o.ID] = core.Recipes{Recipes: []core.Recipe{
				{Source: "just", Name: "build", Params: "target=all +files", Description: "Build the shop"},
				{Source: "just", Name: "check"},
				{Source: "make", Name: "all", Description: "Build everything"},
			}}
		case "blog":
			o.Exists = true
		}
	}
	m.fillList()
	m.fillRecipes()
}

// openTab opens a page of a project with the focus on a line.
func openTab(m *model, project string, tab kit.TabID, zone kit.FocusZone) {
	m.projects.list.Select(kit.ItemID(project))
	m.openProject(project)
	m.setPage(areaProjects, tab)
	m.zone = zone
	m.refresh()
}

// inventLast gives recipes of the invented shop a last run, at a time that does not move.
func inventLast(m *model) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	m.projects.now = now
	m.projects.last = []runs.Run{
		{ID: "c0ffee000001", ProjectID: "shop", Project: "shop", Runner: "just", Recipe: "check", Args: []string{"cart"}, State: runs.Passed,
			Started: now.Add(-6 * time.Minute), Ended: now.Add(-5 * time.Minute)},
		{ID: "c0ffee000002", ProjectID: "shop", Project: "shop", Runner: "make", Recipe: "all", Args: []string{}, State: runs.Passed,
			Started: now.Add(-3 * time.Hour), Ended: now.Add(-2 * time.Hour)},
	}
	m.projects.failed = []runs.Run{
		{ID: "c0ffee000003", ProjectID: "shop", Project: "shop", Runner: "just", Recipe: "check", Args: []string{}, State: runs.Failed,
			Started: now.Add(-26 * time.Minute), Ended: now.Add(-25 * time.Minute)},
	}
	m.fillRecipes()
	m.refresh()
}

func TestGoldenProjects(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
		checkGolden(t, "projects."+lang.code+".golden", m)
		press(m, "n")
		checkGolden(t, "projects-add."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		press(m, "d")
		checkGolden(t, "projects-remove."+lang.code+".golden", m)
	}
}

func TestAddAndRemoveKeepFiles(t *testing.T) {
	m := newTestModel(t)
	dir := filepath.Join(t.TempDir(), "garden")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	press(m, "n")
	typeText(m, dir)
	enter(m)
	view := ansi.Strip(m.view)
	if m.projects.dialog != nil || !strings.Contains(view, "garden") || !strings.Contains(view, "Runners:  make") {
		t.Fatalf("the project was not added:\n%s", view)
	}
	press(m, "n")
	typeText(m, dir)
	enter(m)
	if m.projects.dialog == nil || !strings.Contains(ansi.Strip(m.view), "already") {
		t.Fatalf("a duplicate was not refused in the dialog:\n%s", m.view)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "d")
	press(m, "y")
	if m.projects.dialog != nil || len(m.projects.overview) != 0 {
		t.Fatalf("the project was not removed:\n%s", m.view)
	}
	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err != nil {
		t.Fatal(err)
	}
	all, err := m.store.Projects(context.Background())
	if err != nil || len(all) != 0 {
		t.Fatalf("projects %v, err %v", all, err)
	}
}

func TestRemoveCanBeCancelled(t *testing.T) {
	m := newTestModel(t)
	invent(t, m)
	press(m, "d")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(m.projects.overview) != 3 || m.projects.dialog != nil {
		t.Fatal("cancelling removed a project")
	}
}

func TestControlCharactersStayOutOfTheScreen(t *testing.T) {
	m := newTestModel(t)
	if _, err := m.store.SQL().Exec(`INSERT INTO projects (id, name, path, created_at) VALUES ('x', 'a', '/x', '')`); err != nil {
		t.Fatal(err)
	}
	m.reloadProjects()
	m.projects.overview[0].Exists, m.projects.overview[0].Git = true, &core.GitState{Branch: "evil\x1b[2Jbranch", Commit: "abcdef0"}
	m.refresh()
	if strings.Contains(m.view, "\x1b[2J") {
		t.Fatal("a control sequence of a branch name reached the screen")
	}
}

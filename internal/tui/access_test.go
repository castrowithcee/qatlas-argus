package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/testgit"
)

// addAccess stores an invented access.
func addAccess(t *testing.T, m *model, a core.GitAccess) core.GitAccess {
	t.Helper()
	if a.Helper == "" {
		a.Helper = "manager"
	}
	if a.Server == "" {
		a.Server = "git.example.com"
	}
	a, err := m.store.AddGitAccess(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// privateShop is a model with the project shop on a folder whose remote is on git.example.com. Nothing is fetched.
func privateShop(t *testing.T) (*model, core.Project) {
	t.Helper()
	m := newTestModel(t)
	dir := t.TempDir()
	testgit.Init(t, dir)
	if _, err := core.Git(context.Background(), dir, "remote", "add", "origin", "ssh://git.example.com/acme/shop.git"); err != nil {
		t.Fatal(err)
	}
	p, err := m.store.AddProject(context.Background(), dir, "shop")
	if err != nil {
		t.Fatal(err)
	}
	m.reloadProjects()
	return m, p
}

func accessNames(t *testing.T, m *model) string {
	t.Helper()
	all, err := m.store.GitAccesses(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, a := range all {
		names = append(names, a.Name)
	}
	return strings.Join(names, " ")
}

func TestAGitAccessIsAddedChangedAndRemoved(t *testing.T) {
	m, _ := privateShop(t)
	openSettings(m, tabAccess, kit.ZoneRows)
	if !strings.Contains(screen(m), "No Git accesses yet") {
		t.Fatalf("no hint:\n%s", screen(m))
	}
	press(m, "n")
	retype(t, m, core.GitAccessName, "work")
	retype(t, m, core.GitAccessServer, "https://git.example.com")
	retype(t, m, core.GitAccessHelper, "manager")
	save(m)
	if accessNames(t, m) != "" || !strings.Contains(flat(m), "the server is not a host name") {
		t.Fatalf("stored %q:\n%s", accessNames(t, m), screen(m))
	}
	if f := m.form.form.Focused(); f != core.GitAccessServer {
		t.Fatalf("the refusal is at %q", f)
	}
	retype(t, m, core.GitAccessServer, "git.example.com")
	retype(t, m, core.GitAccessPaths, "acme, customer/shop")
	save(m)
	a, err := m.store.FindGitAccess(context.Background(), "work")
	if err != nil || len(a.Paths) != 2 || !m.onAccessList() {
		t.Fatalf("stored %+v, %v:\n%s", a, err, screen(m))
	}
	for _, want := range []string{"Git access work saved.", a.ID, "Credential helper:  manager"} {
		if !strings.Contains(screen(m), want) {
			t.Fatalf("no %q:\n%s", want, screen(m))
		}
	}
	renameAndRemove(t, m, a)
}

// renameAndRemove goes on with the stored access on the list.
func renameAndRemove(t *testing.T, m *model, a core.GitAccess) {
	t.Helper()
	enter(m)
	retype(t, m, core.GitAccessName, "company")
	save(m)
	if after, err := m.store.FindGitAccess(context.Background(), "company"); err != nil || after.ID != a.ID {
		t.Fatalf("renamed %+v, %v", after, err)
	}
	// Leaving a changed form asks, and giving up leads to the list.
	enter(m)
	retype(t, m, core.GitAccessComment, "x")
	pressKey(m, tea.KeyEscape)
	press(m, "y")
	if !m.onAccessList() || accessNames(t, m) != "company" {
		t.Fatalf("not left:\n%s", screen(m))
	}
	press(m, "d")
	if !strings.Contains(flat(m), "These projects use it: shop.") {
		t.Fatalf("no projects named:\n%s", screen(m))
	}
	pass(m, time.Second)
	press(m, "y")
	if accessNames(t, m) != "" {
		t.Fatalf("not removed:\n%s", screen(m))
	}
}

func TestACheckBelongsToTheRowItWasStartedFor(t *testing.T) {
	m, _ := privateShop(t)
	first, second := addAccess(t, m, core.GitAccess{Name: "a"}), addAccess(t, m, core.GitAccess{Name: "b", Paths: []string{"other"}})
	openSettings(m, tabAccess, kit.ZoneRows)
	cmd := upd(m, tea.KeyPressMsg{Code: 's', Text: "s"})
	if cmd == nil || m.canCheck() || !strings.Contains(screen(m), "Checking") {
		t.Fatalf("no check under way:\n%s", screen(m))
	}
	pressKey(m, tea.KeyDown)
	if strings.Contains(screen(m), "Checking") || !m.canCheck() {
		t.Fatalf("the check of the other row shows:\n%s", screen(m))
	}
	// The answer of the server is invented; the command itself would ask for it.
	m.Update(accessCheckedMsg{checks: m.access.checks, key: first.ID, check: m.access.checks[first.ID],
		reach: []core.GitAccessReach{{Access: first, Project: core.Project{Name: "shop"}, Problem: "refused"}}})
	if m.access.checks[second.ID] != nil || strings.Contains(screen(m), "does not reach") {
		t.Fatalf("on the wrong row:\n%s", screen(m))
	}
	pressKey(m, tea.KeyUp)
	if !strings.Contains(screen(m), "does not reach shop: refused") {
		t.Fatalf("no outcome:\n%s", screen(m))
	}
}

func TestTheSettingsOfAProjectAssignAndReleaseItsAccess(t *testing.T) {
	m, p := privateShop(t)
	whole := addAccess(t, m, core.GitAccess{Name: "whole"})
	addAccess(t, m, core.GitAccess{Name: "org", Paths: []string{"acme"}})
	openTab(m, p.ID, tabOptions, kit.ZoneRows)
	focusField(t, m, core.SettingGitAccess)
	if !strings.Contains(flat(m), "org, matches acme on git.example.com") {
		t.Fatalf("no reason:\n%s", screen(m))
	}
	choose(t, m, core.SettingGitAccess, kit.ChoiceID(whole.ID))
	// What a check finds marks the values and keeps what was chosen.
	if m.checkAccess() == nil {
		t.Fatal("no check")
	}
	c := m.access.projects[p.ID]
	m.Update(accessCheckedMsg{checks: m.access.projects, key: p.ID, check: c, reach: []core.GitAccessReach{{Access: whole, Project: p, Reached: true}}})
	if got := m.form.form.Values()[core.SettingGitAccess].Choice; got != kit.ChoiceID(whole.ID) || !m.formDirty() {
		t.Fatalf("chosen %q", got)
	}
	save(m)
	stored := func() string {
		p, err := m.store.FindProject(context.Background(), "shop")
		if err != nil {
			t.Fatal(err)
		}
		return p.GitAccess
	}
	if stored() != whole.ID || !strings.Contains(flat(m), "whole, assigned to the project") {
		t.Fatalf("assigned %q:\n%s", stored(), screen(m))
	}
	choose(t, m, core.SettingGitAccess, choiceAccessAuto)
	save(m)
	if stored() != "" {
		t.Fatalf("still assigned %q", stored())
	}
	m.Update(accessCheckedMsg{checks: m.access.projects, key: p.ID, check: c, err: errors.New("x")})
}

func TestTheOverviewLeadsToAnExpiringAccess(t *testing.T) {
	m := newStartModel(t)
	a := addAccess(t, m, core.GitAccess{Name: "old", Expires: "2020-01-01"})
	openArea(m, areaOverview)
	m.openDash()
	m.refresh()
	if !strings.Contains(screen(m), "expired") {
		t.Fatalf("no row:\n%s", screen(m))
	}
	rows := m.dashRows()
	rows[len(rows)-1].open()
	if got, ok := m.markedAccess(); !ok || got.ID != a.ID || m.page() != onAccess {
		t.Fatalf("on %s", m.page())
	}
}

func TestGoldenGitAccess(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
		m.now = func() time.Time { return at }
		openSettings(m, tabAccess, kit.ZoneRows)
		checkGolden(t, "access-empty."+lang.code+".golden", m)
		press(m, "n")
		m.refresh()
		checkGolden(t, "access-form."+lang.code+".golden", m)
		pressKey(m, tea.KeyEscape)
		// The IDs are random; the screens show fixed ones.
		for _, a := range []core.GitAccess{{Name: "work", Comment: "Company", Paths: []string{"acme"}, User: "sam", Expires: "2026-03-10"},
			{Name: "private"}} {
			a = addAccess(t, m, a)
			if _, err := m.store.SQL().Exec(`UPDATE git_accesses SET id = ? WHERE id = ?`,
				strings.Repeat(map[string]string{"work": "a1", "private": "b2"}[a.Name], 16), a.ID); err != nil {
				t.Fatal(err)
			}
		}
		m.reloadAccesses()
		m.access.list.Select(kit.ItemID(strings.Repeat("a1", 16)))
		m.hush()
		m.zone = kit.ZoneRows
		m.refresh()
		checkGolden(t, "access-list."+lang.code+".golden", m)

		all, err := m.store.GitAccesses(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		openArea(m, areaOverview)
		m.dash.Expiring, m.dash.now = all[1:], at
		m.refresh()
		checkGolden(t, "access-overview."+lang.code+".golden", m)

		shop, p := privateShop(t)
		shop.prefs.Language = lang.pref
		if err := shop.rebuildText(); err != nil {
			t.Fatal(err)
		}
		addAccess(t, shop, core.GitAccess{Name: "work", Paths: []string{"acme"}})
		openTab(shop, p.ID, tabOptions, kit.ZoneRows)
		focusField(t, shop, core.SettingGitAccess)
		shop.hush()
		shop.refresh()
		checkGolden(t, "access-project."+lang.code+".golden", shop)
	}
}

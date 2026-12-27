package tui

import (
	"context"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

var (
	fastRule = core.WatchRule{Branches: []string{"task/*"}, Recipe: "fast"}
	fullRule = core.WatchRule{Branches: []string{"main"}, Tags: []string{"v*"}, Recipe: "full"}
)

// rulesModel is the settings of shop with the rules.
func rulesModel(t *testing.T, rules ...core.WatchRule) *model {
	t.Helper()
	m := shopModel(t)
	if _, err := m.store.SetWatch(context.Background(), "shop", core.WatchChange{Rules: &rules}); err != nil {
		t.Fatal(err)
	}
	openTab(m, "shop", tabOptions, kit.ZoneRows)
	return m
}

func wantRules(t *testing.T, m *model, want ...core.WatchRule) {
	t.Helper()
	if p, _ := storedShop(t, m); !reflect.DeepEqual(p.Watch.Rules, want) {
		t.Fatalf("stored %+v, want %+v\n%s", p.Watch.Rules, want, screen(m))
	}
}

func TestRulesAreAddedMovedAndRemoved(t *testing.T) {
	m := rulesModel(t, fullRule)
	retype(t, m, "watch_branches.2", "task/*")
	retype(t, m, "watch_recipe.2", "fast")
	save(m)
	wantRules(t, m, fullRule, fastRule)
	// The new rule comes first.
	choose(t, m, "watch_place.2", "1")
	save(m)
	wantRules(t, m, fastRule, fullRule)
	if v := m.currentForm().Values(); v["watch_recipe"].Text != "fast" || v["watch_recipe.2"].Text != "full" || v["watch_recipe.3"].Text != "" {
		t.Fatalf("the form shows %+v", v)
	}
	choose(t, m, "watch_place", "2")
	save(m)
	wantRules(t, m, fullRule, fastRule)
	retype(t, m, "watch_branches", "")
	retype(t, m, "watch_tags", "")
	retype(t, m, "watch_recipe", "")
	save(m)
	wantRules(t, m, fastRule)
}

func TestARefusedRuleStaysAtItsField(t *testing.T) {
	for id, says := range map[string]string{"watch_branches.2": "each needs a pattern", "watch_recipe.2": "Automatic runs need a recipe"} {
		m := rulesModel(t, fullRule)
		other := map[string]string{"watch_branches.2": "watch_recipe.2", "watch_recipe.2": "watch_branches.2"}[id]
		retype(t, m, kit.FieldID(other), "x")
		save(m)
		if got := m.currentForm().Focused(); string(got) != id || !contains(screen(m), says) {
			t.Errorf("focus %q, want %q with %q:\n%s", got, id, says, screen(m))
		}
		wantRules(t, m, fullRule)
	}
}

func TestARuleKeepsItsTargetBranch(t *testing.T) {
	merged := fastRule
	merged.Target = "main"
	m := rulesModel(t, merged)
	retype(t, m, "watch_recipe", "full")
	save(m)
	merged.Recipe = "full"
	wantRules(t, m, merged)
	retype(t, m, "watch_target", "a..b")
	save(m)
	if got := m.currentForm().Focused(); got != "watch_target" {
		t.Errorf("focus %q:\n%s", got, screen(m))
	}
	wantRules(t, m, merged)
}

func TestGoldenRules(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 60})
		if _, err := m.store.SetWatch(context.Background(), "shop", core.WatchChange{Rules: &[]core.WatchRule{fastRule, fullRule}}); err != nil {
			t.Fatal(err)
		}
		openTab(m, "shop", tabOptions, kit.ZoneRows)
		focusField(t, m, "watch_place.2")
		checkGolden(t, "project-rules."+lang.code+".golden", m)
	}
}

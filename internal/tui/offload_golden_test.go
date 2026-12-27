package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

func TestGoldenOffload(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		invent(t, m)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		shape(m)
		withHosts(t, m)
		ctx := context.Background()
		patterns, order, own := "test,test-*", "build1,build2,:local", "lint"
		if _, err := m.store.SetOffload(ctx, core.OffloadChange{Patterns: &patterns, Order: &order}); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.SetProjectOffload(ctx, "shop", core.OffloadChange{Patterns: &own}); err != nil {
			t.Fatal(err)
		}
		openSettings(m, tabOffload, kit.ZoneRows)
		focusField(t, m, kit.FieldID(core.SettingOffloadOrder))
		m.refresh()
		checkGolden(t, "settings-offload."+lang.code+".golden", m)

		m.setArea(areaProjects)
		openTab(m, "shop", tabOptions, kit.ZoneRows)
		focusField(t, m, fieldPatternsMode)
		m.refresh()
		checkGolden(t, "project-offload."+lang.code+".golden", m)

		every := "*"
		if _, err := m.store.SetProjectOffload(ctx, "shop", core.OffloadChange{Patterns: &every}); err != nil {
			t.Fatal(err)
		}
		m.form = nil
		openTab(m, "shop", tabRecipes, kit.ZoneRows)
		shape(m)
		press(m, "down")
		m.openStart() // the preview is set below, its command never runs
		m.previewed(offloadPreviewMsg{seq: m.offload.seq, choice: client.Choice{
			Host: core.Host{Name: "build2"}, Commit: strings.Repeat("1a2b3c4d", 5),
			Skipped: []client.Skip{{Host: "build1", Why: errors.New(protocol.Restarting)}},
		}})
		m.refresh()
		checkGolden(t, "start-offload."+lang.code+".golden", m)
	}
}

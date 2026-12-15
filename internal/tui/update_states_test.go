package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/selfupdate"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

// updateStates are the states of the action Update: where its key does something and where it only names why not.
// The footer and the overview of the actions follow them.
func updateStates() []pageState {
	with := func(version string, set func(*model)) buildFunc {
		return func(t *testing.T) *model {
			m := newTestModel(t)
			m.upd.updater = offlineUpdater(t, version)
			set(m)
			m.refresh()
			return m
		}
	}
	return []pageState{
		{"update without an updater", onArea(areaProjects, nil)},
		{"update ready", with("v0.1.0", func(m *model) {})},
		{"update with a release found", with("v0.1.0", func(m *model) { m.upd.latest = "v0.1.1" })},
		{"update with the switch off", with("v0.1.0", func(m *model) { m.prefs.ReleaseCheck = false })},
		{"update in a development build", with("dev", func(m *model) {})},
		{"update while checking", with("v0.1.0", func(m *model) { m.upd.asking = true })},
		{"update while installing", with("v0.1.0", func(m *model) { m.upd.installing = true })},
		{"update waiting for the restart", with("v0.1.0", func(m *model) {
			m.upd.done, m.upd.doneVersion = &upgrade.Outcome{Service: daemon.UpdateNone}, "v0.1.1"
		})},
	}
}

func TestGoldenUpdate(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.upd.updater = offlineUpdater(t, "v0.1.0")
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.upd.latest = "v0.1.1"
		m.refresh()
		checkGolden(t, "update-mark."+lang.code+".golden", m)
		m.askUpdate(selfupdate.Consequences{Version: "v0.1.1", OtherProcesses: 2})
		m.refresh()
		checkGolden(t, "update-ask."+lang.code+".golden", m)
		m.projects.dialog, m.upd.dialog = nil, noUpdateDialog
		m.upd.done, m.upd.doneVersion = &upgrade.Outcome{Service: daemon.UpdateRestarts}, "v0.1.1"
		m.doneUpdate()
		m.refresh()
		checkGolden(t, "update-done."+lang.code+".golden", m)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		checkGolden(t, "update-pending."+lang.code+".golden", m)
	}
}

package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
)

func TestDataFormShowsTheDefaultsAndSavesWhatChanged(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabData, kit.ZoneRows)
	for _, want := range []string{"default: 14", "default: 90", "default: 30"} {
		if !strings.Contains(screen(m), want) {
			t.Fatalf("no %q:\n%s", want, screen(m))
		}
	}
	retype(t, m, "logs", "3")
	save(m)
	info, err := retention.Read(context.Background(), m.store)
	if err != nil || info.LogDays != 3 || info.HistoryDays != 90 || !slices.Equal(info.Custom, []string{retention.SettingLogs}) {
		t.Fatalf("stored %+v, %v", info, err)
	}
	if !strings.Contains(screen(m), "The periods are saved.") {
		t.Fatalf("no confirmation:\n%s", screen(m))
	}
	retype(t, m, "logs", "0")
	save(m)
	if info, _ = retention.Read(context.Background(), m.store); info.LogDays != 3 {
		t.Fatalf("an invalid value was stored: %+v", info)
	}
}

func TestCleanKeyRunsTheCleanUpAndShowsWhatItDeleted(t *testing.T) {
	m := newTestModel(t)
	// Two ended runs of one recipe, long ago: the older goes with its log, the latest stays.
	for _, r := range [][2]string{{"old", "2020-01-01T00:00:00Z"}, {"new", "2020-02-01T00:00:00Z"}} {
		log := t.TempDir() + "/" + r[0] + ".log"
		if err := writeFile(log, "output of a run that is long gone\n"); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path)
			VALUES (?, 'gone', 'check', 'just', ?, ?, 0, 'passed', ?)`, r[0], r[1], r[1], log); err != nil {
			t.Fatal(err)
		}
	}
	openSettings(m, tabData, kit.ZoneSubtabs)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if cmd == nil {
		t.Fatal("p did not start the clean-up")
	}
	m.Update(cmd())
	if !strings.Contains(screen(m), "Cleaned up. Deleted: 0 logs, 1 runs, 0 mirrors") {
		t.Fatalf("no result:\n%s", screen(m))
	}
}

func TestLogOfARunWithoutItsFileSaysItWasDeleted(t *testing.T) {
	m := newTestModel(t)
	if _, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path)
		VALUES ('r1', 'gone', 'check', 'just', '2026-01-02T03:04:05Z', '2026-01-02T03:04:07Z', 0, 'passed', ?)`, t.TempDir()+"/gone.log"); err != nil {
		t.Fatal(err)
	}
	openArea(m, areaTests)
	enter(m)
	if !strings.Contains(screen(m), "The log was deleted after its retention period.") {
		t.Fatalf("no notice:\n%s", screen(m))
	}
}

func TestGoldenSettingsData(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		openSettings(m, tabData, kit.ZoneRows)
		checkGolden(t, "settings-data."+lang.code+".golden", m)
		m.cleaned(cleanedMsg{res: retention.Result{Deleted: map[retention.Kind]int{retention.KindLogs: 3, retention.KindRuns: 2}, Bytes: 5 << 20, Skipped: 1}})
		m.refresh()
		checkGolden(t, "settings-pruned."+lang.code+".golden", m)
	}
}

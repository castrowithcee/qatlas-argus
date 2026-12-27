package tui

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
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
	// The last field is in reach below the others, above the space used.
	focusField(t, m, "files")
	m.refresh()
	if !strings.Contains(screen(m), "default: 200") {
		t.Fatalf("no size limit:\n%s", screen(m))
	}
	retype(t, m, "logs", "3")
	save(m)
	info, err := retention.Read(context.Background(), m.store)
	if err != nil || info.LogDays != 3 || info.HistoryDays != 90 || !slices.Equal(info.Custom, []string{retention.SettingLogs}) {
		t.Fatalf("stored %+v, %v", info, err)
	}
	if !strings.Contains(screen(m), "The settings are saved.") {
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
	drain(m, cmd)
	if !strings.Contains(m.toast.Text, "Cleaned up. Deleted: 0 logs, 1 runs, 0 mirrors") {
		t.Fatalf("no result:\n%s", screen(m))
	}
}

// drain runs a command and the commands of its outcome, and feeds what they return into the model.
func drain(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			drain(m, c)
		}
		return
	}
	drain(m, upd(m, msg))
}

func TestSpaceIsMeasuredInTheBackgroundOnce(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabData, kit.ZoneRows)
	first := upd(m, tea.WindowSizeMsg{Width: m.width, Height: m.height})
	if first == nil || !strings.Contains(screen(m), "calculating") {
		t.Fatalf("no measurement:\n%s", screen(m))
	}
	if again := upd(m, tea.WindowSizeMsg{Width: m.width, Height: m.height}); again != nil {
		t.Fatal("a second measurement runs at the same time")
	}
	retype(t, m, "logs", "3")
	drain(m, first)
	if m.usage == nil || m.measuring || !m.formDirty() || !strings.Contains(screen(m), "Space used in MB: ") || strings.Contains(screen(m), "calculating") {
		t.Fatalf("usage %v, measuring %v, dirty %v:\n%s", m.usage, m.measuring, m.formDirty(), screen(m))
	}
}

func TestLogOfARunShowsTheFilesOfTheRun(t *testing.T) {
	m := newTestModel(t)
	if _, err := m.store.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, ended_at, exit_code, state, log_path, files_removed, files_removed_bytes)
		VALUES ('r1', 'gone', 'check', 'just', '2026-01-02T03:04:05Z', '2026-01-02T03:04:07Z', 0, 'passed', ?, 2, 2048)`, t.TempDir()+"/gone.log"); err != nil {
		t.Fatal(err)
	}
	if err := m.store.MakeRunFiles("r1"); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(m.store.RunFilesDir("r1"), "shot.png"), "png"); err != nil {
		t.Fatal(err)
	}
	openArea(m, areaTests)
	enter(m)
	for _, want := range []string{"Files: 1, 3 B in", "shot.png (3 B)", "Removed: 2 files (2.0 KB)"} {
		if !strings.Contains(flat(m), want) {
			t.Fatalf("no %q:\n%s", want, screen(m))
		}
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
		m.usage = &core.Usage{Logs: 3 << 20, Files: 12 << 20, Caches: 250 << 20, Repos: 40 << 20, Database: 1 << 19}
		m.refresh()
		checkGolden(t, "settings-data."+lang.code+".golden", m)
		m.cleaned(cleanedMsg{res: retention.Result{Deleted: map[retention.Kind]int{retention.KindLogs: 3, retention.KindRuns: 2, retention.KindFiles: 1}, Bytes: 5 << 20, Skipped: 1}})
		m.refresh()
		checkGolden(t, "settings-pruned."+lang.code+".golden", m)
	}
}

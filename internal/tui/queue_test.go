package tui

import (
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

var epoch = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// inventQueue shows a made-up budget, queue and earlier run in the area Tests.
func inventQueue(m *model) {
	code := 0
	v := m.tests
	v.now = epoch
	v.budget = runs.BudgetInfo{Budget: runs.Budget{MaxRuns: 2, MemoryMB: 4096, Timeout: 15 * time.Minute}, Custom: []string{"memory"}}
	v.runs = []runs.Run{
		{ID: "a1", Project: "shop", Recipe: "check", Args: []string{}, State: runs.Running, Started: epoch.Add(-72 * time.Second)},
		{ID: "a2", Project: "blog", Recipe: "build", Args: []string{}, State: runs.Running, Started: epoch.Add(-5 * time.Second)},
		{ID: "a3", Project: "shop", Recipe: "e2e", Args: []string{}, State: runs.Queued, Position: 1, Started: epoch.Add(-3 * time.Second)},
		{ID: "a4", Project: "old", Recipe: "check", Args: []string{}, State: runs.Queued, Position: 2, Started: epoch.Add(-2 * time.Second)},
		{ID: "a5", Project: "shop", Recipe: "check", Args: []string{}, State: runs.Passed, ExitCode: &code, Started: epoch.Add(-time.Hour),
			Ended: epoch.Add(-time.Hour + 9*time.Second)},
	}
	v.running, v.waiting = 2, 2
	m.fillTests()
	m.refresh()
}

func TestGoldenQueue(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		openArea(m, areaTests)
		inventQueue(m)
		checkGolden(t, "queue."+lang.code+".golden", m)

		invent(t, m)
		m.test = &testView{
			handle: &runs.Handle{},
			run: runs.Run{ID: "1a2b3c4d5e6f", ProjectID: "shop", Project: "shop", Recipe: "check", Args: []string{}, Runner: "just", State: runs.Queued, Position: 2,
				Log: "/home/example/.qatlas/argus/logs/1a2b3c4d5e6f.log"},
			elapsed: 8 * time.Second,
		}
		t.Cleanup(func() { m.test = nil })
		openArea(m, areaProjects)
		openTab(m, "shop", tabRecipes, kit.ZoneRows)
		checkGolden(t, "test-queued."+lang.code+".golden", m)
		m.test.handle, m.test.run.State, m.test.run.Position = nil, runs.Failed, 0
		m.test.run.Reason, m.test.run.Notice = runs.ReasonTimeout, runs.NoticeLimitsUnavailable
		m.refresh()
		checkGolden(t, "test-timeout."+lang.code+".golden", m)
		m.test.run.State, m.test.run.Reason, m.test.run.Notice = runs.Cancelled, runs.ReasonSuperseded, ""
		m.refresh()
		checkGolden(t, "test-superseded."+lang.code+".golden", m)
		m.test.handle = &runs.Handle{}
		m.test.run.State, m.test.run.Reason = runs.Queued, runs.ReasonVaultLocked
		m.refresh()
		checkGolden(t, "test-vault-wait."+lang.code+".golden", m)
		m.test.handle, m.test.run.State, m.test.run.Reason = nil, runs.Passed, ""
		m.test.run.Variables = []string{"MAIL_TOKEN", "PAY_KEY"}
		m.refresh()
		checkGolden(t, "test-variables."+lang.code+".golden", m)
	}
}

func TestEveryNoticeHasATextInEveryLanguage(t *testing.T) {
	codes := []string{runs.NoticeLimitsUnavailable, runs.NoticeStatusCommandFailed, runs.NoticeCleanupFailed}
	for _, pref := range []string{uiprefs.LanguageEnglish, uiprefs.LanguageGerman} {
		m := newTestModel(t)
		m.prefs.Language = pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		for _, code := range codes {
			if got := m.noticeText(code); got == code {
				t.Fatalf("%s: no text for %q", pref, code)
			}
		}
	}
}

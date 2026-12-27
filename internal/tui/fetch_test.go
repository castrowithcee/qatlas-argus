package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func TestHostFilesOfARunByState(t *testing.T) {
	m := newStartModel(t)
	for _, c := range []struct {
		state runs.HostFilesState
		want  string
		can   bool
	}{
		{runs.HostFilesState{}, "", false},
		{runs.HostFilesState{Count: 2, Bytes: 9}, "not fetched yet", true},
		{runs.HostFilesState{Count: 2, Fetched: true}, "fetched", false},
		{runs.HostFilesState{Count: 2, Fetched: true, Omitted: 1}, "1 left out", true},
		{runs.HostFilesState{Count: 2, Gone: true}, "not there any more", false},
		{runs.HostFilesState{Removed: 3, RemovedBytes: 9}, "removed above the size limit: 3 files", false},
	} {
		r := runs.Run{ID: "r", Host: "ci", State: runs.Passed, HostFiles: c.state}
		got := strings.Join(m.hostFileLines(r), "\n")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) || m.canFetch(r) != c.can {
			t.Errorf("%+v: %q, can %v", c.state, got, m.canFetch(r))
		}
		r.State = runs.Pending
		if m.canFetch(r) {
			t.Errorf("%+v: a pending run can be fetched", c.state)
		}
	}
}

func TestFetchFailuresNameTheirCause(t *testing.T) {
	m := newStartModel(t)
	r := runs.Run{Host: "ci", State: runs.Passed}
	for err, want := range map[error]string{
		runs.ErrFilesBusy:     "Another qargus process",
		client.ErrOtherHost:   "Another qargus service",
		client.ErrHostTooOld:  "too old",
		client.ErrUnreachable: "cannot be reached",
	} {
		if got := m.fetchFailure(r, fmt.Errorf("x: %w", err)); !strings.Contains(got, want) {
			t.Errorf("%v: %q", err, got)
		}
	}
}

func TestGoldenFetch(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newTestModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		openArea(m, areaTests)
		at, exit := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local), 0
		m.tests.now = at.Add(time.Hour)
		m.tests.runs = []runs.Run{{ID: "1a2b3c4d5e6f", Host: "build1", Project: "shop", Recipe: "check", Args: []string{}, Runner: "just",
			State: runs.Passed, ExitCode: &exit, Started: at, Ended: at.Add(95 * time.Second),
			Log: "/home/example/.qatlas/argus/logs/1a2b3c4d5e6f.log", HostFiles: runs.HostFilesState{Count: 3, Bytes: 2 << 20}}}
		m.fillTests()
		m.zone = kit.ZoneRows
		fixBudget(m)
		checkGolden(t, "tests-hostfiles."+lang.code+".golden", m)
	}
}

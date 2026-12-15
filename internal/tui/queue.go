package tui

import (
	"fmt"
	"strings"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// junitDialog is the dialog that sets the pattern of the JUnit files; it comes after the dialogs of a test run.
const junitDialog = cancelDialog + 1

// stateText names the state of a run; a queued run names its place.
func (m *model) stateText(r runs.Run) string {
	if r.State == runs.Queued {
		return m.text.Lookup(textStateQueued, r.Position)
	}
	return m.text.Lookup(stateTexts[r.State])
}

func (m *model) limitText(n int, unit string) string {
	if n == 0 {
		return m.text.Lookup(textNoLimit)
	}
	return fmt.Sprintf("%d%s", n, unit)
}

// whole writes a duration without the zero parts the standard form keeps, 15m for 15m0s.
func whole(d time.Duration) string {
	s := d.Round(time.Second).String()
	if t, ok := strings.CutSuffix(s, "m0s"); ok {
		s = t + "m"
	}
	if t, ok := strings.CutSuffix(s, "h0m"); ok {
		s = t + "h"
	}
	return s
}

// budgetHead names the budget in two lines.
func (m *model) budgetHead() []string {
	b := m.tests.budget
	return []string{
		m.text.Lookup(textBudgetRuns, b.MaxRuns),
		m.text.Lookup(textBudgetLimits, m.limitText(b.CPUPercent, "%"), m.limitText(b.MemoryMB, " MB"), whole(b.Timeout)),
	}
}

var noticeTexts = map[string]kit.TextID{runs.NoticeLimitsUnavailable: textNoticeLimits}

// noticeText names a notice of a run in the language in force; a code the catalog does not know stands for itself.
func (m *model) noticeText(code string) string {
	if id, ok := noticeTexts[code]; ok {
		return m.text.Lookup(id)
	}
	return code
}

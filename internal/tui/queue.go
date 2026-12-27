package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// argsCellWidth is the most a list shows of the arguments of a run.
const argsCellWidth = 24

// recipeText names the recipe of a run with its arguments, as the command line takes them, or says that they are
// unknown. The arguments are foreign content, so the caller escapes the text.
func (m *model) recipeText(r runs.Run) string {
	return strings.TrimSuffix(r.Recipe+" "+m.argsText(r), " ")
}

func (m *model) argsText(r runs.Run) string {
	if r.Args == nil {
		return "(" + m.text.Lookup(textArgsUnknown) + ")"
	}
	return runs.ArgsText(r.Args)
}

// argsCell is the arguments of a run for a list, escaped and cut, so they leave room for the other columns.
func (m *model) argsCell(r runs.Run) string {
	return ansi.Truncate(kit.Escape(m.argsText(r)), argsCellWidth, "…")
}

// stateText names the state of a run; a queued run names its place, or that it waits for the vault.
func (m *model) stateText(r runs.Run) string {
	if r.AwaitsVault() {
		return m.text.Lookup(textStateVault)
	}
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

var reasonTexts = map[string]kit.TextID{runs.ReasonTimeout: textReasonTimeout, runs.ReasonSuperseded: textReasonSuperseded,
	runs.ReasonMergeConflict: textReasonConflict, runs.ReasonServiceStopped: textReasonStopped,
	runs.ReasonVaultLocked: textReasonVaultLocked, runs.ReasonVaultFailed: textReasonVaultFailed,
	runs.ReasonUnknownOnHost: textReasonUnknownHost}

// variablesWidth is the most a head of a run shows of the names of its variables.
const variablesWidth = 160

var noticeTexts = map[string]kit.TextID{runs.NoticeLimitsUnavailable: textNoticeLimits,
	runs.NoticeStatusCommandFailed: textNoticeStatus, runs.NoticeCleanupFailed: textNoticeCleanup}

// noticeText names a notice of a run in the language in force; a code the catalog does not know stands for itself.
func (m *model) noticeText(code string) string {
	if id, ok := noticeTexts[code]; ok {
		return m.text.Lookup(id)
	}
	return code
}

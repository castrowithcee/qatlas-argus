package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the budget and the queue in the area Tests.
const (
	textKeyBudget      kit.TextID = "argus.key.budget"
	textBudgetRuns     kit.TextID = "argus.budget.runs"
	textBudgetLimits   kit.TextID = "argus.budget.limits"
	textNoLimit        kit.TextID = "argus.budget.nolimit"
	textBudgetTitle    kit.TextID = "argus.budget.title"
	textBudgetQuestion kit.TextID = "argus.budget.question"
	textBudgetUsage    kit.TextID = "argus.budget.usage"
	textAnswerChange   kit.TextID = "argus.answer.change"
	textQueueEmpty     kit.TextID = "argus.queue.empty"
	textQueueRunning   kit.TextID = "argus.queue.running"
	textQueueWaiting   kit.TextID = "argus.queue.waiting"
	textStateQueued    kit.TextID = "argus.state.queued"
	textTestReason     kit.TextID = "argus.test.reason"
	textTestNotice     kit.TextID = "argus.test.notice"
	textReasonTimeout  kit.TextID = "argus.reason.timeout"
)

// queueTexts are the texts of the budget and the queue in one language.
func queueTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeyBudget:      "Budget ändern",
			textBudgetRuns:     "Budget:   %d Tests gleichzeitig",
			textBudgetLimits:   "Je Test:  CPU %s · Speicher %s · Zeit %s",
			textNoLimit:        "unbegrenzt",
			textBudgetTitle:    "Budget ändern",
			textBudgetQuestion: "Einstellung und Wert, etwa: runs 2, cpu 200, memory 4096, timeout 15m. Mit default zurücksetzen.",
			textBudgetUsage:    "Gib die Einstellung und den Wert an, etwa: runs 2",
			textAnswerChange:   "Ändern",
			textQueueEmpty:     "Kein Test läuft oder wartet.",
			textQueueRunning:   "läuft        %s · %s",
			textQueueWaiting:   "wartet (%d)   %s · %s",
			textStateQueued:    "wartet, Platz %d",
			textTestReason:     "Grund:    %s",
			textTestNotice:     "Hinweis:  %s",
			textReasonTimeout:  "Zeitüberschreitung",
		}
	}
	return map[kit.TextID]string{
		textKeyBudget:      "change budget",
		textBudgetRuns:     "Budget:   %d tests at a time",
		textBudgetLimits:   "Per test: CPU %s · memory %s · time %s",
		textNoLimit:        "no limit",
		textBudgetTitle:    "Change budget",
		textBudgetQuestion: "Setting and value, such as: runs 2, cpu 200, memory 4096, timeout 15m. Use default to reset.",
		textBudgetUsage:    "Give the setting and the value, such as: runs 2",
		textAnswerChange:   "Change",
		textQueueEmpty:     "No test is running or waiting.",
		textQueueRunning:   "running      %s · %s",
		textQueueWaiting:   "waiting (%d)  %s · %s",
		textStateQueued:    "waiting, place %d",
		textTestReason:     "Reason:   %s",
		textTestNotice:     "Notice:   %s",
		textReasonTimeout:  "time limit reached",
	}
}

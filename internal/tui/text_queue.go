package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the budget and the queue in the area Tests.
const (
	textBudgetRuns        kit.TextID = "argus.budget.runs"
	textBudgetLimits      kit.TextID = "argus.budget.limits"
	textNoLimit           kit.TextID = "argus.budget.nolimit"
	textNoticeLimits      kit.TextID = "argus.notice.limits"
	textNoticeCleanup     kit.TextID = "argus.notice.cleanup"
	textNoticeStatus      kit.TextID = "argus.notice.status"
	textTestsWaiting      kit.TextID = "argus.tests.waiting"
	textStateQueued       kit.TextID = "argus.state.queued"
	textTestReason        kit.TextID = "argus.test.reason"
	textTestNotice        kit.TextID = "argus.test.notice"
	textReasonTimeout     kit.TextID = "argus.reason.timeout"
	textReasonSuperseded  kit.TextID = "argus.reason.superseded"
	textReasonConflict    kit.TextID = "argus.reason.mergeconflict"
	textReasonStopped     kit.TextID = "argus.reason.servicestopped"
	textReasonVaultLocked kit.TextID = "argus.reason.vaultlocked"
	textReasonVaultFailed kit.TextID = "argus.reason.vaultfailed"
	textStateVault        kit.TextID = "argus.state.vault"
	textTestVariables     kit.TextID = "argus.test.variables"
	textStartVaultLocked  kit.TextID = "argus.start.vaultlocked"
	textVaultShortValue   kit.TextID = "argus.vault.shortvalue"
)

// queueTexts are the texts of the budget and the queue in one language.
func queueTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textBudgetRuns:        "Budget:   %d Tests gleichzeitig",
			textBudgetLimits:      "Je Test:  CPU %s · Speicher %s · Zeit %s",
			textNoLimit:           "unbegrenzt",
			textStateQueued:       "wartet, Platz %d",
			textTestReason:        "Grund:    %s",
			textTestNotice:        "Hinweis:  %s",
			textReasonTimeout:     "Zeitüberschreitung",
			textReasonSuperseded:  "durch einen neueren Commit ersetzt",
			textReasonConflict:    "Konflikt beim Zusammenführen mit dem Zielbranch",
			textNoticeCleanup:     "Das Aufräumrezept des Projekts ist gescheitert oder hat seine Zeitgrenze erreicht.",
			textNoticeLimits:      "Die Grenzen für CPU und Speicher greifen bei diesem Test nicht.",
			textNoticeStatus:      "Der Statusbefehl des Projekts ist gescheitert oder hat seine Zeitgrenze erreicht.",
			textTestsWaiting:      "Wartend: %d",
			textReasonStopped:     "der Dienst wurde beendet",
			textReasonVaultLocked: "Tresor gesperrt",
			textReasonVaultFailed: "die Werte des Tresors waren nicht lesbar",
			textStateVault:        "wartet auf Tresor",
			textTestVariables:     "Umgebung: %s",
			textStartVaultLocked:  "Der Tresor ist gesperrt. Entsperre ihn in den Einstellungen unter Tresor oder mit qargus vault unlock und starte den Test erneut.",
			textVaultShortValue:   "Gespeichert. Ein Wert unter %d Byte bleibt im Log eines Laufs lesbar.",
		}
	}
	return map[kit.TextID]string{
		textBudgetRuns:        "Budget:   %d tests at a time",
		textBudgetLimits:      "Per test: CPU %s · memory %s · time %s",
		textNoLimit:           "no limit",
		textStateQueued:       "waiting, place %d",
		textTestReason:        "Reason:   %s",
		textTestNotice:        "Notice:   %s",
		textReasonTimeout:     "time limit reached",
		textReasonSuperseded:  "replaced by a newer commit",
		textReasonConflict:    "merge conflict with the target branch",
		textNoticeCleanup:     "The cleanup recipe of the project failed or ran into its time limit.",
		textNoticeLimits:      "The limits of CPU and memory do not apply to this test.",
		textNoticeStatus:      "The status command of the project failed or ran into its time limit.",
		textTestsWaiting:      "Waiting: %d",
		textReasonStopped:     "the service stopped",
		textReasonVaultLocked: "vault locked",
		textReasonVaultFailed: "the values of the vault could not be read",
		textStateVault:        "waiting for vault",
		textTestVariables:     "Env vars: %s",
		textStartVaultLocked:  "The vault is locked. Unlock it in Settings, Vault, or with qargus vault unlock, then start the test again.",
		textVaultShortValue:   "Stored. A value under %d bytes stays readable in the log of a run.",
	}
}

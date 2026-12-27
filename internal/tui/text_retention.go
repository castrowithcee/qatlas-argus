package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the page Data, where this device keeps its own data within limits.
const (
	textTabData          kit.TextID = "argus.tab.data"
	textDataLead         kit.TextID = "argus.dataform.lead"
	textFieldLogDays     kit.TextID = "argus.dataform.logs"
	textFieldHistoryDays kit.TextID = "argus.dataform.history"
	textHintLogDays      kit.TextID = "argus.dataform.logshint"
	textHintHistoryDays  kit.TextID = "argus.dataform.historyhint"
	textFieldCacheDays   kit.TextID = "argus.dataform.cache"
	textHintCacheDays    kit.TextID = "argus.dataform.cachehint"
	textFieldFilesMB     kit.TextID = "argus.dataform.files"
	textHintFilesMB      kit.TextID = "argus.dataform.fileshint"
	textUsedFirst        kit.TextID = "argus.usage.first"
	textUsedRest         kit.TextID = "argus.usage.rest"
	textUsedMeasuring    kit.TextID = "argus.usage.measuring"
	textDataSaved        kit.TextID = "argus.dataform.saved"
	textKeyPrune         kit.TextID = "argus.key.prune"
	textExplainPrune     kit.TextID = "argus.explain.prune"
	textLogGone          kit.TextID = "argus.log.gone"
	textCleaned          kit.TextID = "argus.clean.done"
	textCleanedSkipped   kit.TextID = "argus.clean.skipped"
)

// dataTexts are the texts of the page Data and of its action in one language.
func dataTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textTabData:          "Daten",
			textDataLead:         "Wie lange dieser Rechner seine Daten behält. Der letzte Lauf je Projekt, Rezept und Ref bleibt immer. Mit default stellst du den Standard wieder her.",
			textFieldLogDays:     "Logs",
			textFieldHistoryDays: "Verlauf",
			textHintLogDays:      "Tage, bis ein Log gelöscht wird.",
			textHintHistoryDays:  "Tage, bis ein Lauf mit seinen Ergebnissen gelöscht wird.",
			textFieldCacheDays:   "Cache",
			textHintCacheDays:    "Tage ohne Lauf, bis der Cache eines Projekts gelöscht wird.",
			textFieldFilesMB:     "Dateien je Lauf (MB)",
			textHintFilesMB:      "MB je Lauf. Darüber gehen die größten zuerst.",
			textUsedFirst:        "Belegt in MB: Summe %s · Logs %s · Dateien der Läufe %s",
			textUsedRest:         "  Caches %s · Kopien der Repos %s · Datenbank %s",
			textUsedMeasuring:    "Belegter Platz: wird berechnet …",
			textDataSaved:        "Die Einstellungen sind gespeichert.",
			textKeyPrune:         "bereinigen",
			textExplainPrune:     "Räumt die Daten dieses Rechners jetzt auf und zeigt, was gelöscht wurde.",
			textLogGone:          "Das Log wurde nach seiner Frist gelöscht.",
			textCleaned:          "Aufgeräumt. Gelöscht: %d Logs, %d Läufe, %d Spiegel, %d Checkouts, %d Temp-Ordner, %d Caches, %d Dateiordner von Läufen. Frei geworden: %s.",
			textCleanedSkipped:   "%d gesperrt, beim nächsten Mal erneut.",
		}
	}
	return map[kit.TextID]string{
		textTabData:          "Data",
		textDataLead:         "How long this machine keeps its data. The latest run of each project, recipe and ref always stays. Enter default to go back to the default.",
		textFieldLogDays:     "Logs",
		textFieldHistoryDays: "History",
		textHintLogDays:      "Days until a log is deleted.",
		textHintHistoryDays:  "Days until a run with its results is deleted.",
		textFieldCacheDays:   "Cache",
		textHintCacheDays:    "Days without a run until the cache of a project is deleted.",
		textFieldFilesMB:     "Files per run (MB)",
		textHintFilesMB:      "MB per run. Above that the largest go first.",
		textUsedFirst:        "Space used in MB: total %s · logs %s · files of runs %s",
		textUsedRest:         "  caches %s · repository copies %s · database %s",
		textUsedMeasuring:    "Space used: calculating …",
		textDataSaved:        "The settings are saved.",
		textKeyPrune:         "prune",
		textExplainPrune:     "Cleans up the data of this machine now and shows what was deleted.",
		textLogGone:          "The log was deleted after its retention period.",
		textCleaned:          "Cleaned up. Deleted: %d logs, %d runs, %d mirrors, %d checkouts, %d temp directories, %d caches, %d run file folders. Freed: %s.",
		textCleanedSkipped:   "%d locked, tried again next time.",
	}
}

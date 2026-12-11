package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of test results and of the pattern of the JUnit files.
const (
	textKeyJUnit      kit.TextID = "argus.key.junit"
	textResultCounts  kit.TextID = "argus.result.counts"
	textResultFailed  kit.TextID = "argus.result.failed"
	textResultMore    kit.TextID = "argus.result.more"
	textDetailJUnit   kit.TextID = "argus.detail.junit"
	textJUnitNone     kit.TextID = "argus.junit.none"
	textJUnitTitle    kit.TextID = "argus.junit.title"
	textJUnitQuestion kit.TextID = "argus.junit.question"
	textAnswerSave    kit.TextID = "argus.answer.save"
)

// resultTexts are the texts of test results in one language.
func resultTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeyJUnit:      "JUnit-Muster ändern",
			textResultCounts:  "Tests:    %d bestanden, %d fehlgeschlagen, %d übersprungen",
			textResultFailed:  "Fehler:   %s",
			textResultMore:    "          … und %d weitere",
			textDetailJUnit:   "JUnit:    %s",
			textJUnitNone:     "nicht gesetzt",
			textJUnitTitle:    "JUnit-Dateien",
			textJUnitQuestion: "Muster der JUnit-XML-Dateien von %s, relativ zum Projekt (leer löscht es)",
			textAnswerSave:    "Speichern",
		}
	}
	return map[kit.TextID]string{
		textKeyJUnit:      "set JUnit pattern",
		textResultCounts:  "Tests:    %d passed, %d failed, %d skipped",
		textResultFailed:  "Failed:   %s",
		textResultMore:    "          … and %d more",
		textDetailJUnit:   "JUnit:    %s",
		textJUnitNone:     "not set",
		textJUnitTitle:    "JUnit files",
		textJUnitQuestion: "Pattern of the JUnit XML files of %s, relative to the project (empty clears it)",
		textAnswerSave:    "Save",
	}
}

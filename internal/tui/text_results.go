package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of test results and of the files of a run.
const (
	textResultCounts kit.TextID = "argus.result.counts"
	textResultFailed kit.TextID = "argus.result.failed"
	textResultMore   kit.TextID = "argus.result.more"

	textRunFiles        kit.TextID = "argus.run.files"
	textRunFile         kit.TextID = "argus.run.file"
	textRunFilesMore    kit.TextID = "argus.run.filesmore"
	textRunFilesRemoved kit.TextID = "argus.run.filesremoved"
)

// resultTexts are the texts of test results in one language.
func resultTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textResultCounts: "Tests:    %d bestanden, %d fehlgeschlagen, %d übersprungen",
			textResultFailed: "Fehler:   %s",
			textResultMore:   "          … und %d weitere",

			textRunFiles:        "Dateien:  %d, %s in %s",
			textRunFile:         "          %s (%s)",
			textRunFilesMore:    "          … und %d weitere",
			textRunFilesRemoved: "Entfernt: %d Dateien (%s) über der Höchstgröße, die größten zuerst",
		}
	}
	return map[kit.TextID]string{
		textResultCounts: "Tests:    %d passed, %d failed, %d skipped",
		textResultFailed: "Failed:   %s",
		textResultMore:   "          … and %d more",

		textRunFiles:        "Files:    %d, %s in %s",
		textRunFile:         "          %s (%s)",
		textRunFilesMore:    "          … and %d more",
		textRunFilesRemoved: "Removed:  %d files (%s) above the size limit, the largest first",
	}
}

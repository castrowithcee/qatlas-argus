package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of test results.
const (
	textResultCounts kit.TextID = "argus.result.counts"
	textResultFailed kit.TextID = "argus.result.failed"
	textResultMore   kit.TextID = "argus.result.more"
)

// resultTexts are the texts of test results in one language.
func resultTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textResultCounts: "Tests:    %d bestanden, %d fehlgeschlagen, %d übersprungen",
			textResultFailed: "Fehler:   %s",
			textResultMore:   "          … und %d weitere",
		}
	}
	return map[kit.TextID]string{
		textResultCounts: "Tests:    %d passed, %d failed, %d skipped",
		textResultFailed: "Failed:   %s",
		textResultMore:   "          … and %d more",
	}
}

package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the automatic runs.
const (
	textDetailWatchError kit.TextID = "argus.detail.watcherror"
	textTestOrigin       kit.TextID = "argus.test.origin"
	textOriginPoll       kit.TextID = "argus.origin.poll"
	textFieldTarget      kit.TextID = "argus.options.target"
	textHintTarget       kit.TextID = "argus.options.targethint"
)

// watchTexts are the texts of the automatic runs in one language.
func watchTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textDetailWatchError: "Abfrage:  zuletzt fehlgeschlagen: %s",
			textTestOrigin:       "Herkunft: %s",
			textOriginPoll:       "Abfrage",
			textFieldTarget:      "Zielbranch",
			textHintTarget:       "Branch des Remotes, mit dem jeder Commit vor dem Test zusammengeführt wird.",
		}
	}
	return map[kit.TextID]string{
		textDetailWatchError: "Polling:  failed last: %s",
		textTestOrigin:       "Origin:   %s",
		textOriginPoll:       "poll",
		textFieldTarget:      "Target branch",
		textHintTarget:       "Branch of the remote each commit is merged with before its test.",
	}
}

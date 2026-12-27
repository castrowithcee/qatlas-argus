package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the flaky tests and the repeat of a failed run.
const (
	textTabRuns          kit.TextID = "argus.tab.runs"
	textTabFlaky         kit.TextID = "argus.tab.flaky"
	textColCount         kit.TextID = "argus.col.count"
	textColFlakyLast     kit.TextID = "argus.col.flakylast"
	textEmptyFlaky       kit.TextID = "argus.empty.flaky"
	textFlakyHead        kit.TextID = "argus.flaky.head"
	textFlakyHost        kit.TextID = "argus.flaky.host"
	textFlakyWhole       kit.TextID = "argus.flaky.whole"
	textFlakyTimes       kit.TextID = "argus.flaky.times"
	textFlakyTest        kit.TextID = "argus.flaky.test"
	textFlakyFailed      kit.TextID = "argus.flaky.failed"
	textFlakyPassed      kit.TextID = "argus.flaky.passed"
	textDashFlaky        kit.TextID = "argus.dash.flaky"
	textTestRepeat       kit.TextID = "argus.test.repeat"
	textTestRepeatOf     kit.TextID = "argus.test.repeatof"
	textExplainFlakyRun  kit.TextID = "argus.explain.flakyrun"
	textFieldRepeat      kit.TextID = "argus.options.repeat"
	textHintRepeatFailed kit.TextID = "argus.options.repeathint"
)

// flakyTexts are the texts of the flaky tests in one language.
func flakyTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textTabRuns:          "Läufe",
			textTabFlaky:         "Instabil",
			textColCount:         "Fälle",
			textColFlakyLast:     "Zuletzt",
			textEmptyFlaky:       "Keine instabilen Tests.",
			textFlakyHead:        "Instabile Tests: %d",
			textFlakyHost:        "Instabile Tests werden nur für dieses Gerät gelesen, nicht für %s.",
			textFlakyWhole:       "(ganzes Rezept)",
			textFlakyTimes:       "%d×",
			textFlakyTest:        "Instabil:       %s",
			textFlakyFailed:      "Roter Lauf:     %s",
			textFlakyPassed:      "Grüner Lauf:    %s",
			textDashFlaky:        "Instabile Tests, letzte 7 Tage",
			textTestRepeat:       "Wiederholung: %s, %s",
			textTestRepeatOf:     "Wiederholt: %s",
			textExplainFlakyRun:  "Öffnet den roten Lauf des markierten Tests.",
			textFieldRepeat:      "Rote Läufe wiederholen",
			textHintRepeatFailed: "Prüft einmal, ob der Fehler instabil ist. Rot bleibt rot.",
		}
	}
	return map[kit.TextID]string{
		textTabRuns:          "Runs",
		textTabFlaky:         "Flaky",
		textColCount:         "Cases",
		textColFlakyLast:     "Last",
		textEmptyFlaky:       "No flaky tests.",
		textFlakyHead:        "Flaky tests: %d",
		textFlakyHost:        "Flaky tests are read for this device only, not for %s.",
		textFlakyWhole:       "(whole recipe)",
		textFlakyTimes:       "%d×",
		textFlakyTest:        "Flaky:    %s",
		textFlakyFailed:      "Failed:   %s",
		textFlakyPassed:      "Passed:   %s",
		textDashFlaky:        "Flaky tests, last 7 days",
		textTestRepeat:       "Repeat:   %s, %s",
		textTestRepeatOf:     "Repeats:  %s",
		textExplainFlakyRun:  "Opens the failed run of the marked test.",
		textFieldRepeat:      "Repeat failed runs",
		textHintRepeatFailed: "Tests once more whether a failure is flaky. Red stays red.",
	}
}

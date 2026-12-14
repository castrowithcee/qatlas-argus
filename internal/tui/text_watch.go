package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the automatic runs.
const (
	textKeyWatch         kit.TextID = "argus.key.watch"
	textWatchTitle       kit.TextID = "argus.watch.title"
	textWatchQuestion    kit.TextID = "argus.watch.question"
	textWatchFormat      kit.TextID = "argus.watch.format"
	textDetailWatch      kit.TextID = "argus.detail.watch"
	textDetailWatchError kit.TextID = "argus.detail.watcherror"
	textTestOrigin       kit.TextID = "argus.test.origin"
	textOriginPoll       kit.TextID = "argus.origin.poll"
)

// watchTexts are the texts of the automatic runs in one language.
func watchTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeyWatch:         "automatische Läufe ändern",
			textWatchTitle:       "Automatische Läufe",
			textWatchQuestion:    "Branch-Muster, Tag-Muster, Rezept und Abstand in Sekunden (mindestens 30) für %s, mit - für leer, zum Beispiel: main,release/* v* check 60",
			textWatchFormat:      "Vier Werte nötig: Branches, Tags, Rezept und Abstand als Zahl.",
			textDetailWatch:      "Abfrage:  Branches %s, Tags %s, Rezept %s, alle %d s",
			textDetailWatchError: "Meldung:  %s",
			textTestOrigin:       "Herkunft: %s",
			textOriginPoll:       "Abfrage",
		}
	}
	return map[kit.TextID]string{
		textKeyWatch:         "set automatic runs",
		textWatchTitle:       "Automatic runs",
		textWatchQuestion:    "Branch patterns, tag patterns, recipe and interval in seconds (at least 30) for %s, with - for empty, for example: main,release/* v* check 60",
		textWatchFormat:      "Four values needed: branches, tags, recipe and the interval as a number.",
		textDetailWatch:      "Polling:  branches %s, tags %s, recipe %s, every %d s",
		textDetailWatchError: "Message:  %s",
		textTestOrigin:       "Origin:   %s",
		textOriginPoll:       "poll",
	}
}

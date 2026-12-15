package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the area Overview.
const (
	textAreaOverview    kit.TextID = "argus.area.overview"
	textDashEmpty       kit.TextID = "argus.dash.empty"
	textDashAdd         kit.TextID = "argus.dash.add"
	textDashError       kit.TextID = "argus.dash.error"
	textDashMore        kit.TextID = "argus.dash.more"
	textDashRunning     kit.TextID = "argus.dash.running"
	textDashNoRuns      kit.TextID = "argus.dash.noruns"
	textDashFailed      kit.TextID = "argus.dash.failed"
	textDashNoFailed    kit.TextID = "argus.dash.nofailed"
	textDashFailedTests kit.TextID = "argus.dash.failedtests"
	textDashWatch       kit.TextID = "argus.dash.watch"
	textDashCode        kit.TextID = "argus.dash.code"
	textDashCodeOK      kit.TextID = "argus.dash.codeok"
	textDashReading     kit.TextID = "argus.dash.reading"
	textDashMissing     kit.TextID = "argus.dash.missing"
	textDashUnreadable  kit.TextID = "argus.dash.unreadable"
	textDashOver        kit.TextID = "argus.dash.over"
	textDashService     kit.TextID = "argus.dash.service"
	textDashByHand      kit.TextID = "argus.dash.byhand"
	textDashUnsupported kit.TextID = "argus.dash.unsupported"
	textAgoNow          kit.TextID = "argus.ago.now"
	textAgoMinutes      kit.TextID = "argus.ago.minutes"
	textAgoHours        kit.TextID = "argus.ago.hours"
	textAgoDays         kit.TextID = "argus.ago.days"
	textExplainOpenRow  kit.TextID = "argus.explain.openrow"
)

// dashTexts are the texts of the area Overview in one language.
func dashTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textAreaOverview:    "Übersicht",
			textDashEmpty:       "Noch keine Projekte. Ein Projekt ist ein Ordner, dessen Tests qargus startet und dessen Code es misst.",
			textDashAdd:         "{new} Projekt hinzufügen",
			textDashError:       "Die Übersicht ist nicht lesbar: %s",
			textDashMore:        "weitere Zeilen: %d darüber, %d darunter",
			textDashRunning:     "Läuft",
			textDashNoRuns:      "Kein Test läuft oder wartet.",
			textDashFailed:      "Zuletzt fehlgeschlagen",
			textDashNoFailed:    "Kein Rezept schlug zuletzt fehl.",
			textDashFailedTests: "%d von %d Tests",
			textDashWatch:       "Automatische Läufe",
			textDashCode:        "Code über Grenzwert",
			textDashCodeOK:      "Alle Projekte liegen unter ihren Grenzwerten.",
			textDashReading:     "wird gelesen",
			textDashMissing:     "Ordner fehlt",
			textDashUnreadable:  "nicht lesbar",
			textDashOver:        "%d über Grenzwert",
			textDashService:     "Lokaler Dienst",
			textDashByHand:      "läuft von Hand",
			textDashUnsupported: "nicht unterstützt",
			textAgoNow:          "gerade eben",
			textAgoMinutes:      "vor %d Min.",
			textAgoHours:        "vor %d Std.",
			textAgoDays:         "vor %d Tg.",
			textExplainOpenRow:  "Öffnet die Stelle der markierten Zeile: den Lauf, das Projekt, die Prüfung des Codes oder den Host.",
		}
	}
	return map[kit.TextID]string{
		textAreaOverview:    "Overview",
		textDashEmpty:       "No projects yet. A project is a folder whose tests qargus runs and whose code it measures.",
		textDashAdd:         "{new} add a project",
		textDashError:       "The overview cannot be read: %s",
		textDashMore:        "more lines: %d above, %d below",
		textDashRunning:     "Running",
		textDashNoRuns:      "No test is running or waiting.",
		textDashFailed:      "Failed last",
		textDashNoFailed:    "No recipe failed last.",
		textDashFailedTests: "%d of %d failed",
		textDashWatch:       "Automatic runs",
		textDashCode:        "Code over its limits",
		textDashCodeOK:      "All projects are within their limits.",
		textDashReading:     "reading",
		textDashMissing:     "folder is gone",
		textDashUnreadable:  "not readable",
		textDashOver:        "%d over the limit",
		textDashService:     "Local service",
		textDashByHand:      "started by hand",
		textDashUnsupported: "not supported",
		textAgoNow:          "just now",
		textAgoMinutes:      "%d min ago",
		textAgoHours:        "%d h ago",
		textAgoDays:         "%d d ago",
		textExplainOpenRow:  "Opens where the marked row belongs: the run, the project, the check of the code or the host.",
	}
}

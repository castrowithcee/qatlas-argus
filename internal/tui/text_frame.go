package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the frame: the marks of the header and the keys that move along its lines.
const (
	textHeaderHost    kit.TextID = "argus.header.host"
	textHeaderRunning kit.TextID = "argus.header.running"
	textHeaderWaiting kit.TextID = "argus.header.waiting"
	textHeaderFailed  kit.TextID = "argus.header.failed"
	textHeaderProblem kit.TextID = "argus.header.problem"
	textHeaderDevice  kit.TextID = "argus.header.device"
	textKeyZone       kit.TextID = "argus.key.zone"
	textKeyZoneBack   kit.TextID = "argus.key.zoneback"
	textKeyAdd        kit.TextID = "argus.key.add"
	textKeyRemove     kit.TextID = "argus.key.remove"
	textKeyOpen       kit.TextID = "argus.key.open"

	textExplainRemoveAll kit.TextID = "argus.explain.messagesclear"
)

// frameTexts are the texts of the frame in one language.
func frameTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textHeaderHost:       "Host: %s",
			textHeaderRunning:    "%d laufen",
			textHeaderWaiting:    "%d warten",
			textHeaderFailed:     "%d fehlgeschlagen",
			textHeaderProblem:    "Quelle nicht lesbar",
			textHeaderDevice:     "Probleme am Rechner: %d",
			textKeyZone:          "nächste Zeile",
			textKeyZoneBack:      "vorige Zeile",
			textKeyAdd:           "hinzufügen",
			textKeyRemove:        "entfernen",
			textKeyOpen:          "öffnen",
			textExplainRemoveAll: "Entfernt alle Meldungen.",
		}
	}
	return map[kit.TextID]string{
		textHeaderHost:       "host: %s",
		textHeaderRunning:    "%d running",
		textHeaderWaiting:    "%d waiting",
		textHeaderFailed:     "%d failed",
		textHeaderProblem:    "source not readable",
		textHeaderDevice:     "device problems: %d",
		textKeyZone:          "next line",
		textKeyZoneBack:      "previous line",
		textKeyAdd:           "add",
		textKeyRemove:        "remove",
		textKeyOpen:          "open",
		textExplainRemoveAll: "Removes every message.",
	}
}

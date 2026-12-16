package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The sentences of the action overview: what an action does, one sentence each.
const (
	textExplainMenu           kit.TextID = "argus.explain.menu"
	textExplainAddProject     kit.TextID = "argus.explain.addproject"
	textExplainRemoveProject  kit.TextID = "argus.explain.removeproject"
	textExplainAddHost        kit.TextID = "argus.explain.addhost"
	textExplainRemoveHost     kit.TextID = "argus.explain.removehost"
	textExplainUnexcept       kit.TextID = "argus.explain.unexcept"
	textExplainLog            kit.TextID = "argus.explain.log"
	textExplainUse            kit.TextID = "argus.explain.use"
	textExplainProject        kit.TextID = "argus.explain.project"
	textExplainProjectRun     kit.TextID = "argus.explain.projectrun"
	textExplainRecipeRun      kit.TextID = "argus.explain.reciperun"
	textExplainStepDown       kit.TextID = "argus.explain.stepdown"
	textExplainStart          kit.TextID = "argus.explain.start"
	textExplainStartHost      kit.TextID = "argus.explain.starthost"
	textExplainCancel         kit.TextID = "argus.explain.cancel"
	textExplainCancelHost     kit.TextID = "argus.explain.cancelhost"
	textExplainSort           kit.TextID = "argus.explain.sort"
	textExplainHistory        kit.TextID = "argus.explain.history"
	textExplainMark           kit.TextID = "argus.explain.mark"
	textExplainCheck          kit.TextID = "argus.explain.check"
	textExplainException      kit.TextID = "argus.explain.except"
	textExplainFreeze         kit.TextID = "argus.explain.freeze"
	textExplainLower          kit.TextID = "argus.explain.lower"
	textExplainServiceStart   kit.TextID = "argus.explain.service.start"
	textExplainServiceStop    kit.TextID = "argus.explain.service.stop"
	textExplainServiceRestart kit.TextID = "argus.explain.service.restart"
	textExplainServiceSetup   kit.TextID = "argus.explain.service.setup"
	textExplainServiceRemove  kit.TextID = "argus.explain.service.remove"
)

// explainTexts are the sentences of the action overview in one language.
func explainTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return explainGerman()
	}
	return explainEnglish()
}

func explainGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainMenu:           "Öffnet die Liste aller Seiten.",
		textExplainAddProject:     "Fügt ein Projekt über den Pfad seines Ordners hinzu.",
		textExplainRemoveProject:  "Entfernt das markierte Projekt aus der Liste. Seine Dateien bleiben.",
		textExplainAddHost:        "Trägt einen Host mit Name und Adresse ein.",
		textExplainRemoveHost:     "Entfernt den markierten Host aus der Liste.",
		textExplainUnexcept:       "Entfernt eine Ausnahme von den Grenzwerten.",
		textExplainLog:            "Zeigt das Log des markierten Laufs.",
		textExplainUse:            "Nimmt die markierte Zeile als Quelle der Tests.",
		textExplainStart:          "Startet das markierte Rezept als Test.",
		textExplainProject:        "Öffnet das markierte Projekt mit Übersicht, Rezepten und Einstellungen.",
		textExplainProjectRun:     "Öffnet den letzten Lauf des Projekts.",
		textExplainRecipeRun:      "Öffnet den letzten Lauf des markierten Rezepts.",
		textExplainStepDown:       "Bewegt den Fokus eine Zeile nach unten.",
		textExplainStartHost:      "Startet einen Test eines Projekts auf dem verwendeten Host.",
		textExplainCancel:         "Bricht den laufenden Test und alle seine Prozesse ab.",
		textExplainCancelHost:     "Bricht den markierten Test des Hosts ab.",
		textExplainSort:           "Ändert die Reihenfolge der Dateien.",
		textExplainHistory:        "Wechselt zwischen den Dateien und den aufgezeichneten Commits.",
		textExplainMark:           "Markiert den Commit, mit dem verglichen wird.",
		textExplainCheck:          "Wechselt zwischen den Dateien und der Prüfung der Grenzwerte.",
		textExplainException:      "Legt eine Ausnahme für eine Datei und Regel an.",
		textExplainFreeze:         "Friert die heutigen Überschreitungen ein.",
		textExplainLower:          "Senkt die eingefrorenen Werte auf den heutigen Stand.",
		textExplainServiceStart:   "Startet den Dienst dieses Rechners.",
		textExplainServiceStop:    "Stoppt den Dienst dieses Rechners. Fragt, bevor das Tests abbricht.",
		textExplainServiceRestart: "Startet den Dienst dieses Rechners neu. Fragt, bevor das Tests abbricht.",
		textExplainServiceSetup:   "Richtet den Dienst dieses Rechners nach einer Rückfrage ein.",
		textExplainServiceRemove:  "Entfernt den Dienst dieses Rechners nach einer Rückfrage.",
	}
}

func explainEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainMenu:           "Opens the list of all pages.",
		textExplainAddProject:     "Adds a project by the path of its folder.",
		textExplainRemoveProject:  "Forgets the marked project. Its files stay.",
		textExplainAddHost:        "Registers a host with its name and address.",
		textExplainRemoveHost:     "Forgets the marked host.",
		textExplainUnexcept:       "Removes an exception from the limits.",
		textExplainLog:            "Shows the log of the marked run.",
		textExplainUse:            "Takes the marked row as the source of the tests.",
		textExplainStart:          "Starts the marked recipe as a test.",
		textExplainProject:        "Opens the marked project with its overview, recipes and settings.",
		textExplainProjectRun:     "Opens the last run of the project.",
		textExplainRecipeRun:      "Opens the last run of the marked recipe.",
		textExplainStepDown:       "Moves the focus one line down.",
		textExplainStartHost:      "Starts a test of a project on the host in use.",
		textExplainCancel:         "Stops the running test and all of its processes.",
		textExplainCancelHost:     "Stops the marked test of the host.",
		textExplainSort:           "Changes the order of the files.",
		textExplainHistory:        "Switches between the files and the recorded commits.",
		textExplainMark:           "Marks the commit to compare with.",
		textExplainCheck:          "Switches between the files and the check of the limits.",
		textExplainException:      "Adds an exception for one file and rule.",
		textExplainFreeze:         "Freezes the current overruns.",
		textExplainLower:          "Lowers the frozen values to the current ones.",
		textExplainServiceStart:   "Starts the service of this device.",
		textExplainServiceStop:    "Stops the service of this device. Asks before that cancels tests.",
		textExplainServiceRestart: "Restarts the service of this device. Asks before that cancels tests.",
		textExplainServiceSetup:   "Sets up the service of this device after a question.",
		textExplainServiceRemove:  "Removes the service of this device after a question.",
	}
}

package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The sentences of the action overview: what an action does, one sentence each.
const (
	textExplainMenu          kit.TextID = "argus.explain.menu"
	textExplainTheme         kit.TextID = "argus.explain.theme"
	textExplainLanguage      kit.TextID = "argus.explain.language"
	textExplainAddProject    kit.TextID = "argus.explain.addproject"
	textExplainRemoveProject kit.TextID = "argus.explain.removeproject"
	textExplainAddHost       kit.TextID = "argus.explain.addhost"
	textExplainRemoveHost    kit.TextID = "argus.explain.removehost"
	textExplainUnexcept      kit.TextID = "argus.explain.unexcept"
	textExplainLog           kit.TextID = "argus.explain.log"
	textExplainUse           kit.TextID = "argus.explain.use"
	textExplainStart         kit.TextID = "argus.explain.start"
	textExplainStartHost     kit.TextID = "argus.explain.starthost"
	textExplainCancel        kit.TextID = "argus.explain.cancel"
	textExplainCancelHost    kit.TextID = "argus.explain.cancelhost"
	textExplainSort          kit.TextID = "argus.explain.sort"
	textExplainHistory       kit.TextID = "argus.explain.history"
	textExplainMark          kit.TextID = "argus.explain.mark"
	textExplainJUnit         kit.TextID = "argus.explain.junit"
	textExplainStatus        kit.TextID = "argus.explain.status"
	textExplainWatch         kit.TextID = "argus.explain.watch"
	textExplainBudget        kit.TextID = "argus.explain.budget"
	textExplainCheck         kit.TextID = "argus.explain.check"
	textExplainLimit         kit.TextID = "argus.explain.limit"
	textExplainException     kit.TextID = "argus.explain.except"
	textExplainFreeze        kit.TextID = "argus.explain.freeze"
	textExplainLower         kit.TextID = "argus.explain.lower"
	textExplainService       kit.TextID = "argus.explain.service"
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
		textExplainMenu:          "Öffnet die Liste aller Seiten.",
		textExplainTheme:         "Wechselt zum nächsten Thema.",
		textExplainLanguage:      "Wechselt zwischen Englisch und Deutsch.",
		textExplainAddProject:    "Fügt ein Projekt über den Pfad seines Ordners hinzu.",
		textExplainRemoveProject: "Entfernt das markierte Projekt aus der Liste. Seine Dateien bleiben.",
		textExplainAddHost:       "Trägt einen Host mit Name und Adresse ein.",
		textExplainRemoveHost:    "Entfernt den markierten Host aus der Liste.",
		textExplainUnexcept:      "Entfernt eine Ausnahme von den Grenzwerten.",
		textExplainLog:           "Zeigt das Log des markierten Laufs.",
		textExplainUse:           "Nimmt die markierte Zeile als Quelle der Tests.",
		textExplainStart:         "Startet ein Rezept des markierten Projekts als Test.",
		textExplainStartHost:     "Startet einen Test eines Projekts auf dem verwendeten Host.",
		textExplainCancel:        "Bricht den laufenden Test und alle seine Prozesse ab.",
		textExplainCancelHost:    "Bricht den markierten Test des Hosts ab.",
		textExplainSort:          "Ändert die Reihenfolge der Dateien.",
		textExplainHistory:       "Wechselt zwischen den Dateien und den aufgezeichneten Commits.",
		textExplainMark:          "Markiert den Commit, mit dem verglichen wird.",
		textExplainJUnit:         "Setzt das Muster der JUnit-Dateien des Projekts.",
		textExplainStatus:        "Setzt den Statusbefehl des Projekts.",
		textExplainWatch:         "Setzt die automatischen Läufe des Projekts.",
		textExplainBudget:        "Ändert, wie viele Tests gleichzeitig laufen, und ihre Grenzen.",
		textExplainCheck:         "Wechselt zwischen den Dateien und der Prüfung der Grenzwerte.",
		textExplainLimit:         "Ändert den Grenzwert einer Regel.",
		textExplainException:     "Legt eine Ausnahme für eine Datei und Regel an.",
		textExplainFreeze:        "Friert die heutigen Überschreitungen ein.",
		textExplainLower:         "Senkt die eingefrorenen Werte auf den heutigen Stand.",
		textExplainService:       "Richtet den Dienst dieses Rechners ein, startet, stoppt oder entfernt ihn.",
	}
}

func explainEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainMenu:          "Opens the list of all pages.",
		textExplainTheme:         "Switches to the next theme.",
		textExplainLanguage:      "Switches between English and German.",
		textExplainAddProject:    "Adds a project by the path of its folder.",
		textExplainRemoveProject: "Forgets the marked project. Its files stay.",
		textExplainAddHost:       "Registers a host with its name and address.",
		textExplainRemoveHost:    "Forgets the marked host.",
		textExplainUnexcept:      "Removes an exception from the limits.",
		textExplainLog:           "Shows the log of the marked run.",
		textExplainUse:           "Takes the marked row as the source of the tests.",
		textExplainStart:         "Starts a recipe of the marked project as a test.",
		textExplainStartHost:     "Starts a test of a project on the host in use.",
		textExplainCancel:        "Stops the running test and all of its processes.",
		textExplainCancelHost:    "Stops the marked test of the host.",
		textExplainSort:          "Changes the order of the files.",
		textExplainHistory:       "Switches between the files and the recorded commits.",
		textExplainMark:          "Marks the commit to compare with.",
		textExplainJUnit:         "Sets the pattern of the JUnit files of the project.",
		textExplainStatus:        "Sets the status command of the project.",
		textExplainWatch:         "Sets the automatic runs of the project.",
		textExplainBudget:        "Changes how many tests run at a time, and their limits.",
		textExplainCheck:         "Switches between the files and the check of the limits.",
		textExplainLimit:         "Changes the limit of a rule.",
		textExplainException:     "Adds an exception for one file and rule.",
		textExplainFreeze:        "Freezes the current overruns.",
		textExplainLower:         "Lowers the frozen values to the current ones.",
		textExplainService:       "Sets up, starts, stops or removes the service of this device.",
	}
}

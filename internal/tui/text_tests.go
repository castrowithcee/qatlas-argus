package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the area Tests.
const (
	textEmptyRuns    kit.TextID = "argus.empty.runs"
	textHintLog      kit.TextID = "argus.hint.log"
	textColProject   kit.TextID = "argus.col.project"
	textColRecipe    kit.TextID = "argus.col.recipe"
	textColState     kit.TextID = "argus.col.state"
	textColTime      kit.TextID = "argus.col.time"
	textColExit      kit.TextID = "argus.col.exit"
	textColStarted   kit.TextID = "argus.col.started"
	textTestsRunning kit.TextID = "argus.tests.running"
	textTestsEarlier kit.TextID = "argus.tests.earlier"
)

// testsTexts are the texts of the area Tests in one language.
func testsTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textEmptyRuns:    "Noch keine Tests gelaufen.",
			textHintLog:      "Log ansehen",
			textColProject:   "Projekt",
			textColRecipe:    "Rezept",
			textColState:     "Zustand",
			textColTime:      "Dauer",
			textColExit:      "Exit",
			textColStarted:   "Gestartet",
			textTestsRunning: "Laufende Tests: %d",
			textTestsEarlier: "Frühere Läufe: %d",
		}
	}
	return map[kit.TextID]string{
		textEmptyRuns:    "No tests have run yet.",
		textHintLog:      "show log",
		textColProject:   "Project",
		textColRecipe:    "Recipe",
		textColState:     "State",
		textColTime:      "Time",
		textColExit:      "Exit",
		textColStarted:   "Started",
		textTestsRunning: "Running tests: %d",
		textTestsEarlier: "Earlier runs: %d",
	}
}

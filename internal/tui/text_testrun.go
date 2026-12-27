package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of a test run started from the recipes of a project.
const (
	textKeyStart          kit.TextID = "argus.key.start"
	textKeyCancel         kit.TextID = "argus.key.cancel"
	textStartTitle        kit.TextID = "argus.start.title"
	textStartArgs         kit.TextID = "argus.start.args"
	textArgsQuote         kit.TextID = "argus.start.quote"
	textTestBusy          kit.TextID = "argus.test.busy"
	textAnswerStart       kit.TextID = "argus.answer.start"
	textCancelTitle       kit.TextID = "argus.cancel.title"
	textCancelQuestion    kit.TextID = "argus.cancel.question"
	textCancelConsequence kit.TextID = "argus.cancel.consequence"
	textAnswerStop        kit.TextID = "argus.answer.stop"
	textAnswerKeep        kit.TextID = "argus.answer.keep"
	textTestRecipe        kit.TextID = "argus.test.recipe"
	textTestState         kit.TextID = "argus.test.state"
	textTestExit          kit.TextID = "argus.test.exit"
	textTestCommit        kit.TextID = "argus.test.commit"
	textTestTarget        kit.TextID = "argus.test.target"
	textTestLog           kit.TextID = "argus.test.log"
	textTestNoOutput      kit.TextID = "argus.test.nooutput"
	textStateRunning      kit.TextID = "argus.state.running"
	textStatePassed       kit.TextID = "argus.state.passed"
	textStateFailed       kit.TextID = "argus.state.failed"
	textStateCancelled    kit.TextID = "argus.state.cancelled"
	textStateLost         kit.TextID = "argus.state.lost"
)

// testRunTexts are the texts of a test run in one language.
func testRunTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeyStart:          "Test starten",
			textKeyCancel:         "Test abbrechen",
			textStartTitle:        "Test starten",
			textStartArgs:         "Argumente für %s: %s. Trenne sie mit Leerzeichen und setze eines mit Leerzeichen in Anführungszeichen.",
			textArgsQuote:         "Ein Anführungszeichen ist nicht geschlossen.",
			textTestBusy:          "Der Test %s von %s läuft noch. Er steht bei den Rezepten dieses Projekts, dort kannst du ihn abbrechen.",
			textAnswerStart:       "Starten",
			textCancelTitle:       "Test abbrechen",
			textCancelQuestion:    "Den Test \"%s\" abbrechen?",
			textCancelConsequence: "Alle Prozesse des Tests werden beendet.",
			textAnswerStop:        "Abbrechen",
			textAnswerKeep:        "Weiterlaufen",
			textTestRecipe:        "Test:     %s › %s %s",
			textTestState:         "Zustand:  %s · %s",
			textTestExit:          "Exitcode: %d",
			textTestCommit:        "Commit:   %s",
			textTestTarget:        "Ziel:     %s bei %s",
			textTestLog:           "Log:      %s",
			textTestNoOutput:      "Noch keine Ausgabe.",
			textStateRunning:      "läuft",
			textStatePassed:       "bestanden",
			textStateFailed:       "fehlgeschlagen",
			textStateCancelled:    "abgebrochen",
			textStateLost:         "verloren",
		}
	}
	return map[kit.TextID]string{
		textKeyStart:          "start test",
		textKeyCancel:         "cancel test",
		textStartTitle:        "Start test",
		textStartArgs:         "Arguments for %s: %s. Separate them with spaces and put one that has spaces in quotes.",
		textArgsQuote:         "A quote is not closed.",
		textTestBusy:          "The test %s of %s is still running. It is with the recipes of that project, where you can cancel it.",
		textAnswerStart:       "Start",
		textCancelTitle:       "Cancel test",
		textCancelQuestion:    "Cancel the test \"%s\"?",
		textCancelConsequence: "All processes of the test are ended.",
		textAnswerStop:        "Cancel test",
		textAnswerKeep:        "Keep running",
		textTestRecipe:        "Test:     %s › %s %s",
		textTestState:         "State:    %s · %s",
		textTestExit:          "Exit:     %d",
		textTestCommit:        "Commit:   %s",
		textTestTarget:        "Target:   %s at %s",
		textTestLog:           "Log:      %s",
		textTestNoOutput:      "No output yet.",
		textStateRunning:      "running",
		textStatePassed:       "passed",
		textStateFailed:       "failed",
		textStateCancelled:    "cancelled",
		textStateLost:         "lost",
	}
}

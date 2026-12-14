package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the program. The IDs are stable and untranslated; a text names the key of an action as
// "{action}", so a rebinding shows in every text.
const (
	textProduct kit.TextID = "argus.product"

	textAreaProjects kit.TextID = "argus.area.projects"
	textAreaTests    kit.TextID = "argus.area.tests"
	textAreaCode     kit.TextID = "argus.area.code"

	textEmptyProjects kit.TextID = "argus.empty.projects"
	textEmptyTests    kit.TextID = "argus.empty.tests"
	textEmptyCode     kit.TextID = "argus.empty.code"

	textKeyArea     kit.TextID = "argus.key.area"
	textKeyTheme    kit.TextID = "argus.key.theme"
	textKeyLanguage kit.TextID = "argus.key.language"
	textHintStep    kit.TextID = "argus.hint.step"

	textStatusTheme    kit.TextID = "argus.status.theme"
	textStatusLanguage kit.TextID = "argus.status.language"
	textTooSmall       kit.TextID = "argus.toosmall"
)

// catalog returns the texts of the program in English and German.
func catalog() i18n.Catalogs[kit.TextID] {
	c := i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textProduct:        "qargus",
			textAreaProjects:   "Projects",
			textAreaTests:      "Tests",
			textAreaCode:       "Code",
			textEmptyProjects:  "No projects yet. Press {new} to add one.",
			textEmptyTests:     "No tests have run yet.\nStart one in Projects with {test.start}.",
			textEmptyCode:      "No project marked.\nMark a project in Projects to see its code here.",
			textKeyArea:        "open area",
			textKeyTheme:       "switch theme",
			textKeyLanguage:    "switch language",
			textHintStep:       "change area",
			textStatusTheme:    "theme: %s",
			textStatusLanguage: "language: %s",
			textTooSmall:       "The terminal is too small.",
		},
		i18n.German: {
			textProduct:        "qargus",
			textAreaProjects:   "Projekte",
			textAreaTests:      "Tests",
			textAreaCode:       "Code",
			textEmptyProjects:  "Noch keine Projekte. Mit {new} fügst du eins hinzu.",
			textEmptyTests:     "Noch keine Tests gelaufen.\nStarte einen in Projekte mit {test.start}.",
			textEmptyCode:      "Kein Projekt markiert.\nMarkiere in Projekte ein Projekt, um hier seinen Code zu sehen.",
			textKeyArea:        "Bereich öffnen",
			textKeyTheme:       "Thema wechseln",
			textKeyLanguage:    "Sprache wechseln",
			textHintStep:       "Bereich wechseln",
			textStatusTheme:    "Thema: %s",
			textStatusLanguage: "Sprache: %s",
			textTooSmall:       "Das Terminal ist zu klein.",
		},
	}
	for lang, texts := range c {
		maps.Copy(texts, projectTexts(lang))
		maps.Copy(texts, recipeTexts(lang))
		maps.Copy(texts, testRunTexts(lang))
		maps.Copy(texts, queueTexts(lang))
		maps.Copy(texts, testsTexts(lang))
		maps.Copy(texts, codeTexts(lang))
		maps.Copy(texts, historyTexts(lang))
		maps.Copy(texts, checkTexts(lang))
		maps.Copy(texts, testFileTexts(lang))
		maps.Copy(texts, funcTexts(lang))
		maps.Copy(texts, resultTexts(lang))
		maps.Copy(texts, watchTexts(lang))
		maps.Copy(texts, hostsTexts(lang))
	}
	return c
}

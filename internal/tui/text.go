package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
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

	textTooSmall kit.TextID = "argus.toosmall"
)

// catalog returns the texts of the program in English and German.
func catalog() i18n.Catalogs[kit.TextID] {
	c := i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textProduct:       "qargus",
			textAreaProjects:  "Projects",
			textAreaTests:     "Tests",
			textAreaCode:      "Code",
			textEmptyProjects: "No projects yet. Press {new} to add one.",
			textEmptyTests:    "No tests have run yet.\nOpen a project in Projects and start one of its recipes with {test.start}.",
			textEmptyCode:     "No project marked.\nMark a project in Projects to see its code here.",
			textTooSmall:      "The terminal is too small.",
		},
		i18n.German: {
			textProduct:       "qargus",
			textAreaProjects:  "Projekte",
			textAreaTests:     "Tests",
			textAreaCode:      "Code",
			textEmptyProjects: "Noch keine Projekte. Mit {new} fügst du eins hinzu.",
			textEmptyTests:    "Noch keine Tests gelaufen.\nÖffne in Projekte ein Projekt und starte eines seiner Rezepte mit {test.start}.",
			textEmptyCode:     "Kein Projekt markiert.\nMarkiere in Projekte ein Projekt, um hier seinen Code zu sehen.",
			textTooSmall:      "Das Terminal ist zu klein.",
		},
	}
	for lang, texts := range c {
		maps.Copy(texts, dashTexts(lang))
		maps.Copy(texts, projectTexts(lang))
		maps.Copy(texts, recipeTexts(lang))
		maps.Copy(texts, testRunTexts(lang))
		maps.Copy(texts, queueTexts(lang))
		maps.Copy(texts, testsTexts(lang))
		maps.Copy(texts, flakyTexts(lang))
		maps.Copy(texts, codeTexts(lang))
		maps.Copy(texts, historyTexts(lang))
		maps.Copy(texts, checkTexts(lang))
		maps.Copy(texts, testFileTexts(lang))
		maps.Copy(texts, codeTabTexts(lang))
		maps.Copy(texts, funcTexts(lang))
		maps.Copy(texts, resultTexts(lang))
		maps.Copy(texts, watchTexts(lang))
		maps.Copy(texts, hostedTexts(lang))
		maps.Copy(texts, fetchTexts(lang))
		maps.Copy(texts, hostsTexts(lang))
		maps.Copy(texts, frameTexts(lang))
		maps.Copy(texts, explainTexts(lang))
		maps.Copy(texts, moveTexts(lang))
		maps.Copy(texts, settingsTexts(lang))
		maps.Copy(texts, optionTexts(lang))
		maps.Copy(texts, portTexts(lang))
		maps.Copy(texts, limitTexts(lang))
		maps.Copy(texts, projectPageTexts(lang))
		maps.Copy(texts, commandTexts(lang))
		maps.Copy(texts, updateTexts(lang))
		maps.Copy(texts, doctorTexts(lang))
		maps.Copy(texts, doctorview.Catalog()[lang])
		maps.Copy(texts, vaultTexts(lang))
		maps.Copy(texts, accessTexts(lang))
	}
	return c
}

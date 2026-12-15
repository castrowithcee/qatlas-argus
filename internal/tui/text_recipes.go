package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the recipes of a project.
const (
	textEmptyRecipes   kit.TextID = "argus.empty.recipes"
	textColRunner      kit.TextID = "argus.col.runner"
	textColLast        kit.TextID = "argus.col.last"
	textColAbout       kit.TextID = "argus.col.about"
	textRecipeParams   kit.TextID = "argus.recipes.params"
	textParamsNone     kit.TextID = "argus.recipes.params.none"
	textRecipeAbout    kit.TextID = "argus.recipes.about"
	textRecipeHidden   kit.TextID = "argus.recipes.hidden"
	textRecipeOpen     kit.TextID = "argus.recipes.open"
	textRecipeFailed   kit.TextID = "argus.recipes.failed"
	textArgsUnknown    kit.TextID = "argus.recipes.args.unknown"
	textNoteMissing    kit.TextID = "argus.recipes.note.missing"
	textNoteUnreadable kit.TextID = "argus.recipes.note.unreadable"
)

// recipeTexts are the texts of the recipes in one language.
func recipeTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textEmptyRecipes:   "Keine Rezepte gefunden. Sie kommen aus dem justfile und dem Makefile des Projekts.",
			textColRunner:      "Runner",
			textColLast:        "Letzter Lauf",
			textColAbout:       "Beschreibung",
			textRecipeParams:   "Argumente:    %s",
			textParamsNone:     "keine",
			textRecipeAbout:    "Beschreibung: %s",
			textRecipeHidden:   "Auch just hat ein Rezept mit diesem Namen, und qargus startet das von just.",
			textRecipeOpen:     "offene Fehlschläge: %d",
			textRecipeFailed:   "Noch offen:   %s",
			textArgsUnknown:    "Argumente unbekannt",
			textNoteMissing:    "%s ist nicht installiert, seine Rezepte fehlen",
			textNoteUnreadable: "%s konnte die Datei nicht lesen, seine Rezepte fehlen",
		}
	}
	return map[kit.TextID]string{
		textEmptyRecipes:   "No recipes found. They come from the justfile and the Makefile of the project.",
		textColRunner:      "Runner",
		textColLast:        "Last run",
		textColAbout:       "Description",
		textRecipeParams:   "Arguments:   %s",
		textParamsNone:     "none",
		textRecipeAbout:    "Description: %s",
		textRecipeHidden:   "just has a recipe of this name too, and qargus starts the one of just.",
		textRecipeOpen:     "open failures: %d",
		textRecipeFailed:   "Still open:  %s",
		textArgsUnknown:    "arguments unknown",
		textNoteMissing:    "%s is not installed, its recipes are missing",
		textNoteUnreadable: "%s could not read the file, its recipes are missing",
	}
}

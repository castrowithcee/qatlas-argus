package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the recipes in the detail of a project.
const (
	textDetailRecipes  kit.TextID = "argus.detail.recipes"
	textRecipesNone    kit.TextID = "argus.recipes.none"
	textRecipesMore    kit.TextID = "argus.recipes.more"
	textNoteMissing    kit.TextID = "argus.recipes.note.missing"
	textNoteUnreadable kit.TextID = "argus.recipes.note.unreadable"
)

// recipeTexts are the texts of the recipes in one language.
func recipeTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textDetailRecipes:  "Rezepte:",
			textRecipesNone:    "keine gefunden",
			textRecipesMore:    "… und %d weitere",
			textNoteMissing:    "%s ist nicht installiert, seine Rezepte fehlen",
			textNoteUnreadable: "%s konnte die Datei nicht lesen, seine Rezepte fehlen",
		}
	}
	return map[kit.TextID]string{
		textDetailRecipes:  "Recipes:",
		textRecipesNone:    "none found",
		textRecipesMore:    "… and %d more",
		textNoteMissing:    "%s is not installed, its recipes are missing",
		textNoteUnreadable: "%s could not read the file, its recipes are missing",
	}
}

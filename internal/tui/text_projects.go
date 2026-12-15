package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the area Projects.
const (
	textHintAdd           kit.TextID = "argus.hint.add"
	textHintRemove        kit.TextID = "argus.hint.remove"
	textHintProject       kit.TextID = "argus.hint.project"
	textHintLastRun       kit.TextID = "argus.hint.lastrun"
	textTabRecipes        kit.TextID = "argus.tab.recipes"
	textDetailLast        kit.TextID = "argus.detail.last"
	textLastNone          kit.TextID = "argus.last.none"
	textColName           kit.TextID = "argus.col.name"
	textColPath           kit.TextID = "argus.col.path"
	textColGit            kit.TextID = "argus.col.git"
	textDetailName        kit.TextID = "argus.detail.name"
	textDetailPath        kit.TextID = "argus.detail.path"
	textDetailGit         kit.TextID = "argus.detail.git"
	textDetailRunners     kit.TextID = "argus.detail.runners"
	textDetailMissing     kit.TextID = "argus.detail.missing"
	textGitNone           kit.TextID = "argus.git.none"
	textGitDetached       kit.TextID = "argus.git.detached"
	textGitNoCommit       kit.TextID = "argus.git.nocommit"
	textRunnersNone       kit.TextID = "argus.runners.none"
	textAddTitle          kit.TextID = "argus.add.title"
	textAddQuestion       kit.TextID = "argus.add.question"
	textRemoveTitle       kit.TextID = "argus.remove.title"
	textRemoveQuestion    kit.TextID = "argus.remove.question"
	textRemoveConsequence kit.TextID = "argus.remove.consequence"
	textAnswerAdd         kit.TextID = "argus.answer.add"
	textAnswerRemove      kit.TextID = "argus.answer.remove"
	textAnswerCancel      kit.TextID = "argus.answer.cancel"
)

// projectTexts are the texts of the area Projects in one language.
func projectTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textColName:           "Name",
			textColPath:           "Pfad",
			textColGit:            "Git",
			textDetailName:        "Name:     %s",
			textDetailPath:        "Pfad:     %s",
			textDetailGit:         "Git:      %s",
			textDetailRunners:     "Runner:   %s",
			textDetailMissing:     "Das Verzeichnis fehlt.",
			textGitNone:           "kein Git-Repository",
			textGitDetached:       "losgelöst bei",
			textGitNoCommit:       "noch kein Commit",
			textRunnersNone:       "keine gefunden",
			textAddTitle:          "Projekt hinzufügen",
			textAddQuestion:       "Pfad des Projektverzeichnisses",
			textRemoveTitle:       "Projekt entfernen",
			textRemoveQuestion:    "Das Projekt \"%s\" entfernen?",
			textRemoveConsequence: "Nur der Eintrag wird entfernt. Die Dateien des Projekts bleiben.",
			textAnswerAdd:         "Hinzufügen",
			textAnswerRemove:      "Entfernen",
			textAnswerCancel:      "Abbrechen",
			textHintProject:       "Projekt öffnen",
			textHintAdd:           "Projekt hinzufügen",
			textHintRemove:        "Projekt entfernen",
		}
	}
	return map[kit.TextID]string{
		textColName:           "Name",
		textColPath:           "Path",
		textColGit:            "Git",
		textDetailName:        "Name:     %s",
		textDetailPath:        "Path:     %s",
		textDetailGit:         "Git:      %s",
		textDetailRunners:     "Runners:  %s",
		textDetailMissing:     "The directory is missing.",
		textGitNone:           "not a Git repository",
		textGitDetached:       "detached at",
		textGitNoCommit:       "no commit yet",
		textRunnersNone:       "none found",
		textAddTitle:          "Add project",
		textAddQuestion:       "Path of the project directory",
		textRemoveTitle:       "Remove project",
		textRemoveQuestion:    "Remove the project \"%s\"?",
		textRemoveConsequence: "Only the entry is removed. The files of the project stay.",
		textAnswerAdd:         "Add",
		textAnswerRemove:      "Remove",
		textAnswerCancel:      "Cancel",
		textHintProject:       "open project",
		textHintAdd:           "add project",
		textHintRemove:        "remove project",
	}
}

// projectPageTexts are the texts of the pages of a project in one language.
func projectPageTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textHintLastRun: "letzter Lauf",
			textTabRecipes:  "Rezepte",
			textDetailLast:  "Zuletzt:  %s",
			textLastNone:    "noch kein Lauf",
		}
	}
	return map[kit.TextID]string{
		textHintLastRun: "last run",
		textTabRecipes:  "Recipes",
		textDetailLast:  "Last run: %s",
		textLastNone:    "no run yet",
	}
}

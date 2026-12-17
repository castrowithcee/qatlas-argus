package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the area Settings and of the forms.
const (
	textAreaSettings kit.TextID = "argus.area.settings"
	textTabGeneral   kit.TextID = "argus.tab.general"
	textTabBudget    kit.TextID = "argus.tab.budget"

	textGeneralLead   kit.TextID = "argus.general.lead"
	textFieldTheme    kit.TextID = "argus.field.theme"
	textFieldLanguage kit.TextID = "argus.field.language"
	textFieldStart    kit.TextID = "argus.field.start"
	textFieldMouse    kit.TextID = "argus.field.mouse"
	textFieldIcons    kit.TextID = "argus.field.icons"
	textFieldFooter   kit.TextID = "argus.field.footer"
	textHintTheme     kit.TextID = "argus.fieldhint.theme"
	textHintLanguage  kit.TextID = "argus.fieldhint.language"
	textHintStart     kit.TextID = "argus.fieldhint.start"
	textHintMouse     kit.TextID = "argus.fieldhint.mouse"
	textHintIcons     kit.TextID = "argus.fieldhint.icons"
	textHintFooter    kit.TextID = "argus.fieldhint.footer"
	textLangEnglish   kit.TextID = "argus.lang.english"
	textLangGerman    kit.TextID = "argus.lang.german"
	textLangSystem    kit.TextID = "argus.lang.system"
	textMouseOn       kit.TextID = "argus.mouse.on"
	textMouseOff      kit.TextID = "argus.mouse.off"
	textIconsUnicode  kit.TextID = "argus.icons.unicode"
	textIconsNerdFont kit.TextID = "argus.icons.nerdfont"
	textIconsNone     kit.TextID = "argus.icons.none"
	textFooterOne     kit.TextID = "argus.footer.one"
	textFooterTwo     kit.TextID = "argus.footer.two"
	textSettingsSaved kit.TextID = "argus.settings.saved"
	textSettingsStart kit.TextID = "argus.settings.savedstart"
	textBudgetLead    kit.TextID = "argus.budgetform.lead"
	textBudgetDefault kit.TextID = "argus.budgetform.default"
	textFieldRuns     kit.TextID = "argus.budgetform.runs"
	textFieldCPU      kit.TextID = "argus.budgetform.cpu"
	textFieldMemory   kit.TextID = "argus.budgetform.memory"
	textFieldTimeout  kit.TextID = "argus.budgetform.timeout"
	textHintRuns      kit.TextID = "argus.budgetform.runshint"
	textHintCPU       kit.TextID = "argus.budgetform.cpuhint"
	textHintMemory    kit.TextID = "argus.budgetform.memoryhint"
	textHintTimeout   kit.TextID = "argus.budgetform.timeouthint"
	textBudgetSaved   kit.TextID = "argus.budgetform.saved"
	textFormFix       kit.TextID = "argus.form.fix"
	textLeaveTitle    kit.TextID = "argus.leave.title"
	textLeaveQuestion kit.TextID = "argus.leave.question"
	textLeaveCons     kit.TextID = "argus.leave.consequence"
	textAnswerDiscard kit.TextID = "argus.answer.discard"
	textAnswerEdit    kit.TextID = "argus.answer.edit"
	textExplainForm   kit.TextID = "argus.explain.form"
)

// settingsTexts are the texts of the area Settings in one language.
func settingsTexts(lang i18n.Lang) map[kit.TextID]string {
	out := generalTexts(lang)
	maps.Copy(out, choiceTexts(lang))
	maps.Copy(out, budgetTexts(lang))
	maps.Copy(out, dataTexts(lang))
	maps.Copy(out, formTexts(lang))
	return out
}

// generalTexts are the texts of the area and the labels of the page General in one language.
func generalTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textAreaSettings:  "Einstellungen",
			textTabGeneral:    "Allgemein",
			textTabBudget:     "Testbudget",
			textGeneralLead:   "Diese Einstellungen gehören zu diesem Gerät.",
			textFieldTheme:    "Design",
			textFieldLanguage: "Sprache",
			textFieldStart:    "Startseite",
			textFieldMouse:    "Maus",
			textFieldIcons:    "Symbole",
			textFieldFooter:   "Fußzeile",
			textHintTheme:     "Die Farben der Oberfläche.",
			textHintLanguage:  "System folgt der Sprache dieses Geräts.",
			textHintStart:     "Die Seite, auf der qargus startet. Sie gilt ab dem nächsten Start.",
			textHintMouse:     "Klicken auf dem Bildschirm. Die Tasten gehen immer.",
			textHintIcons:     "Nerd Font braucht eine gepatchte Schrift. Ein Terminal ohne UTF-8 zeigt keine Symbole.",
			textHintFooter:    "Wie viele Zeilen die Tasten unten belegen dürfen.",
		}
	}
	return map[kit.TextID]string{
		textAreaSettings:  "Settings",
		textTabGeneral:    "General",
		textTabBudget:     "Test budget",
		textGeneralLead:   "These settings belong to this device.",
		textFieldTheme:    "Theme",
		textFieldLanguage: "Language",
		textFieldStart:    "Start page",
		textFieldMouse:    "Mouse",
		textFieldIcons:    "Icons",
		textFieldFooter:   "Footer",
		textHintTheme:     "The colours of the interface.",
		textHintLanguage:  "System follows the language of this device.",
		textHintStart:     "The page qargus opens on. It applies from the next start.",
		textHintMouse:     "Clicking on the screen. The keys always work.",
		textHintIcons:     "Nerd Font needs a patched font. A terminal without UTF-8 shows no icons.",
		textHintFooter:    "How many lines the keys at the bottom may take.",
	}
}

// choiceTexts are the texts of the values of the fields of the page General and the messages of saving it in one language.
func choiceTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textLangEnglish:   "Englisch",
			textLangGerman:    "Deutsch",
			textLangSystem:    "System",
			textMouseOn:       "an",
			textMouseOff:      "aus",
			textIconsUnicode:  "Unicode",
			textIconsNerdFont: "Nerd Font",
			textIconsNone:     "keine",
			textFooterOne:     "1 Zeile",
			textFooterTwo:     "2 Zeilen",
			textSettingsSaved: "Gespeichert.",
			textSettingsStart: "Gespeichert. Die Startseite gilt ab dem nächsten Start.",
		}
	}
	return map[kit.TextID]string{
		textLangEnglish:   "English",
		textLangGerman:    "German",
		textLangSystem:    "System",
		textMouseOn:       "on",
		textMouseOff:      "off",
		textIconsUnicode:  "Unicode",
		textIconsNerdFont: "Nerd Font",
		textIconsNone:     "none",
		textFooterOne:     "1 line",
		textFooterTwo:     "2 lines",
		textSettingsSaved: "Saved.",
		textSettingsStart: "Saved. The start page applies from the next start.",
	}
}

// budgetTexts are the texts of the page Test budget in one language.
func budgetTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textBudgetLead:    "Das Budget dieses Rechners. Es gilt auch, wenn unter Tests ein Host verwendet wird. Mit default stellst du den Standard wieder her.",
			textBudgetDefault: "Standard: %s",
			textFieldRuns:     "Gleichzeitige Tests",
			textFieldCPU:      "CPU je Test",
			textFieldMemory:   "Speicher je Test",
			textFieldTimeout:  "Zeit je Test",
			textHintRuns:      "Wie viele Tests gleichzeitig laufen, mindestens 1.",
			textHintCPU:       "Prozent eines Kerns, 200 für zwei Kerne. 0 heißt unbegrenzt.",
			textHintMemory:    "In MB. 0 heißt unbegrenzt.",
			textHintTimeout:   "Eine Dauer in ganzen Sekunden, etwa 90s oder 15m.",
			textBudgetSaved:   "Das Budget ist gespeichert.",
		}
	}
	return map[kit.TextID]string{
		textBudgetLead:    "The budget of this machine. It also applies while a host is in use for tests. Enter default to go back to the standard.",
		textBudgetDefault: "default: %s",
		textFieldRuns:     "Tests at a time",
		textFieldCPU:      "CPU per test",
		textFieldMemory:   "Memory per test",
		textFieldTimeout:  "Time per test",
		textHintRuns:      "How many tests run at the same time, at least 1.",
		textHintCPU:       "Percent of one core, 200 for two cores. 0 is no limit.",
		textHintMemory:    "In MB. 0 is no limit.",
		textHintTimeout:   "A duration in whole seconds, such as 90s or 15m.",
		textBudgetSaved:   "The budget is saved.",
	}
}

// formTexts are the texts of the forms and the question on leaving one in one language.
func formTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textFormFix:       "Korrigiere den Wert und speichere erneut.",
			textLeaveTitle:    "Ungespeicherte Änderungen",
			textLeaveQuestion: "Die ungespeicherten Änderungen verwerfen?",
			textLeaveCons:     "Was du auf dieser Seite geändert hast, geht verloren.",
			textAnswerDiscard: "Verwerfen",
			textAnswerEdit:    "Weiter bearbeiten",
			textExplainForm:   "Geht zum Formular und öffnet das Feld im Fokus.",
		}
	}
	return map[kit.TextID]string{
		textFormFix:       "Correct the value and save again.",
		textLeaveTitle:    "Unsaved changes",
		textLeaveQuestion: "Discard the unsaved changes?",
		textLeaveCons:     "What you changed on this page is lost.",
		textAnswerDiscard: "Discard",
		textAnswerEdit:    "Keep editing",
		textExplainForm:   "Moves down to the form and opens the field in focus.",
	}
}

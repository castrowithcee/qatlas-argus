package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The sentences of the moves, of the keys of a dialog or the help and of the second ways.
const (
	textExplainUp          kit.TextID = "argus.explain.up"
	textExplainDown        kit.TextID = "argus.explain.down"
	textExplainLeft        kit.TextID = "argus.explain.left"
	textExplainRight       kit.TextID = "argus.explain.right"
	textExplainPageUp      kit.TextID = "argus.explain.pageup"
	textExplainPageDown    kit.TextID = "argus.explain.pagedown"
	textExplainFirst       kit.TextID = "argus.explain.first"
	textExplainLast        kit.TextID = "argus.explain.last"
	textExplainEnter       kit.TextID = "argus.explain.enter"
	textExplainNext        kit.TextID = "argus.explain.next"
	textExplainPrev        kit.TextID = "argus.explain.prev"
	textExplainToggle      kit.TextID = "argus.explain.toggle"
	textExplainSuggestUp   kit.TextID = "argus.explain.suggestup"
	textExplainSuggestDown kit.TextID = "argus.explain.suggestdown"
	textExplainConfirm     kit.TextID = "argus.explain.confirm"
	textExplainOutline     kit.TextID = "argus.explain.outline"
	textExplainRestart     kit.TextID = "argus.explain.restart"
)

// moveExplains name these sentences in the key table. None of their actions is listed for a page by them alone.
var moveExplains = map[kit.ActionID]kit.TextID{
	actUp:          textExplainUp,
	actDown:        textExplainDown,
	actLeft:        textExplainLeft,
	actRight:       textExplainRight,
	actPageUp:      textExplainPageUp,
	actPageDown:    textExplainPageDown,
	actFirst:       textExplainFirst,
	actLast:        textExplainLast,
	actEnter:       textExplainEnter,
	actNext:        textExplainNext,
	actPrev:        textExplainPrev,
	actToggle:      textExplainToggle,
	actSuggestUp:   textExplainSuggestUp,
	actSuggestDown: textExplainSuggestDown,
	actConfirm:     textExplainConfirm,
	actOutline:     textExplainOutline,
	actRestart:     textExplainRestart,
}

// moveTexts are these sentences in one language.
func moveTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return moveGerman()
	}
	return moveEnglish()
}

func moveGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainUp:          "Geht eine Zeile nach oben oder in die Leiste darüber.",
		textExplainDown:        "Geht eine Zeile nach unten oder in den Bereich darunter.",
		textExplainLeft:        "Geht zur Seite oder zum Wert links.",
		textExplainRight:       "Geht zur Seite oder zum Wert rechts.",
		textExplainPageUp:      "Geht um einen Bildschirm oder Abschnitt nach oben.",
		textExplainPageDown:    "Geht um einen Bildschirm oder Abschnitt nach unten.",
		textExplainFirst:       "Geht zur ersten Zeile oder an den Anfang des Textes.",
		textExplainLast:        "Geht zur letzten Zeile oder ans Ende des Textes.",
		textExplainEnter:       "Öffnet das Markierte oder gibt die markierte Antwort.",
		textExplainNext:        "Geht zum nächsten Bereich der Seite oder zum nächsten Feld.",
		textExplainPrev:        "Geht zum vorigen Bereich der Seite oder zum vorigen Feld.",
		textExplainToggle:      "Schaltet die markierte Auswahl ein oder aus.",
		textExplainSuggestUp:   "Markiert den Vorschlag darüber.",
		textExplainSuggestDown: "Markiert den Vorschlag darunter.",
		textExplainConfirm:     "Beantwortet eine Frage mit Ja.",
		textExplainOutline:     "Zeigt die Überschriften der Hilfeseite.",
		textExplainRestart:     "Startet den Dienst dieses Rechners neu.",
	}
}

func moveEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainUp:          "Moves up one row, or to the line above.",
		textExplainDown:        "Moves down one row, or to the line below.",
		textExplainLeft:        "Goes to the page or value on the left.",
		textExplainRight:       "Goes to the page or value on the right.",
		textExplainPageUp:      "Moves up by one screen or section.",
		textExplainPageDown:    "Moves down by one screen or section.",
		textExplainFirst:       "Goes to the first row or the start of the text.",
		textExplainLast:        "Goes to the last row or the end of the text.",
		textExplainEnter:       "Opens what is marked, or gives the marked answer.",
		textExplainNext:        "Goes to the next part of the page or the next field.",
		textExplainPrev:        "Goes to the previous part of the page or the previous field.",
		textExplainToggle:      "Switches the marked choice on or off.",
		textExplainSuggestUp:   "Marks the suggestion above.",
		textExplainSuggestDown: "Marks the suggestion below.",
		textExplainConfirm:     "Answers a question with yes.",
		textExplainOutline:     "Shows the headings of the help page.",
		textExplainRestart:     "Restarts the service of this device.",
	}
}

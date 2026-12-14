package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// The texts of the check view of the area Code.
const (
	textKeyCheck          kit.TextID = "argus.key.check"
	textHintCheck         kit.TextID = "argus.hint.check"
	textKeyLimit          kit.TextID = "argus.key.limit"
	textHintLimit         kit.TextID = "argus.hint.limit"
	textKeyException      kit.TextID = "argus.key.except"
	textHintException     kit.TextID = "argus.hint.except"
	textHintUnexcept      kit.TextID = "argus.hint.unexcept"
	textKeyFreeze         kit.TextID = "argus.key.freeze"
	textHintFreeze        kit.TextID = "argus.hint.freeze"
	textKeyLower          kit.TextID = "argus.key.lower"
	textHintLower         kit.TextID = "argus.hint.lower"
	textEmptyCheck        kit.TextID = "argus.empty.check"
	textColRule           kit.TextID = "argus.col.rule"
	textColValue          kit.TextID = "argus.col.value"
	textColLimit          kit.TextID = "argus.col.limit"
	textColOrigin         kit.TextID = "argus.col.origin"
	textOriginDefault     kit.TextID = "argus.origin.default"
	textOriginProject     kit.TextID = "argus.origin.project"
	textOriginException   kit.TextID = "argus.origin.exception"
	textOriginFrozen      kit.TextID = "argus.origin.frozen"
	textCheckSummary      kit.TextID = "argus.check.summary"
	textCheckFrozen       kit.TextID = "argus.check.frozen"
	textCheckLimits       kit.TextID = "argus.check.limits"
	textCheckLimitsMore   kit.TextID = "argus.check.limitsmore"
	textCheckNote         kit.TextID = "argus.check.note"
	textCheckNotice       kit.TextID = "argus.check.notice"
	textCheckMore         kit.TextID = "argus.check.more"
	textLowered           kit.TextID = "argus.check.lowered"
	textLimitTitle        kit.TextID = "argus.limit.title"
	textLimitQuestion     kit.TextID = "argus.limit.question"
	textLimitUsage        kit.TextID = "argus.limit.usage"
	textExceptTitle       kit.TextID = "argus.except.title"
	textExceptQuestion    kit.TextID = "argus.except.question"
	textExceptUsage       kit.TextID = "argus.except.usage"
	textUnexceptTitle     kit.TextID = "argus.unexcept.title"
	textUnexceptQuestion  kit.TextID = "argus.unexcept.question"
	textUnexceptUsage     kit.TextID = "argus.unexcept.usage"
	textFreezeTitle       kit.TextID = "argus.freeze.title"
	textFreezeQuestion    kit.TextID = "argus.freeze.question"
	textFreezeConsequence kit.TextID = "argus.freeze.consequence"
	textAnswerFreeze      kit.TextID = "argus.answer.freeze"
)

// originTexts names the origins of a limit.
var originTexts = map[code.Origin]kit.TextID{code.OriginDefault: textOriginDefault, code.OriginProject: textOriginProject,
	code.OriginException: textOriginException, code.OriginFrozen: textOriginFrozen}

// checkTexts are the texts of the check view in one language.
func checkTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return germanCheckTexts()
	}
	return englishCheckTexts()
}

func germanCheckTexts() map[kit.TextID]string {
	return map[kit.TextID]string{
		textKeyCheck:          "Prüfung der Grenzwerte zeigen",
		textHintCheck:         "prüfen",
		textKeyLimit:          "Grenzwert ändern",
		textHintLimit:         "Grenzwert",
		textKeyException:      "Ausnahme anlegen",
		textHintException:     "Ausnahme",
		textHintUnexcept:      "Ausnahme entfernen",
		textKeyFreeze:         "Überschreitungen einfrieren",
		textHintFreeze:        "einfrieren",
		textKeyLower:          "eingefrorene Werte senken",
		textHintLower:         "senken",
		textEmptyCheck:        "Keine Verstöße.",
		textColRule:           "Regel",
		textColValue:          "Wert",
		textColLimit:          "Grenze",
		textColOrigin:         "Herkunft",
		textOriginDefault:     "Standard",
		textOriginProject:     "Projekt",
		textOriginException:   "Ausnahme",
		textOriginFrozen:      "eingefroren",
		textCheckSummary:      "Prüfung:  %d Verstöße, %d Hinweise",
		textCheckFrozen:       "Listen:   %d eingefroren, %d Ausnahmen",
		textCheckLimits:       "Grenzen:  %s",
		textCheckLimitsMore:   "          %s",
		textCheckNote:         "          * für das Projekt gesetzt",
		textCheckNotice:       "Hinweis:  Ausnahme für %s (%s) trifft keine Datei oder Funktion mehr: %s",
		textCheckMore:         "Hinweis:  und %d weitere",
		textLowered:           "Eingefroren: %d gesenkt, %d entfernt.",
		textLimitTitle:        "Grenzwert ändern",
		textLimitQuestion:     "Regel und Wert, etwa: lines-code 400, lines-markdown off. Mit default zurücksetzen. Regeln: %s.",
		textLimitUsage:        "Gib die Regel und den Wert an, etwa: lines-code 400",
		textExceptTitle:       "Ausnahme anlegen",
		textExceptQuestion:    "Datei, Regel, Wert oder off und der Grund, etwa: src/big.go lines-code 800 erzeugte Tabelle. Bei func-Regeln lautet die Datei <Datei>:<Funktion>. Regeln: %s.",
		textExceptUsage:       "Gib Datei, Regel, Wert und Grund an, etwa: src/big.go lines-code 800 erzeugte Tabelle",
		textUnexceptTitle:     "Ausnahme entfernen",
		textUnexceptQuestion:  "Datei und optional die Regel, etwa: src/big.go lines-code. Ohne Regel entfallen alle Ausnahmen der Datei. Bei func-Regeln lautet die Datei <Datei>:<Funktion>. Regeln: %s.",
		textUnexceptUsage:     "Gib die Datei an, optional mit Regel, etwa: src/big.go lines-code",
		textFreezeTitle:       "Überschreitungen einfrieren",
		textFreezeQuestion:    "Alle heutigen Verstöße mit ihrem heutigen Wert einfrieren?",
		textFreezeConsequence: "Das geht nur bei leerer Liste. Danach lässt sich die Liste nur senken, nie erweitern.",
		textAnswerFreeze:      "Einfrieren",
	}
}

func englishCheckTexts() map[kit.TextID]string {
	return map[kit.TextID]string{
		textKeyCheck:          "show the check of the limits",
		textHintCheck:         "check",
		textKeyLimit:          "change a limit",
		textHintLimit:         "limit",
		textKeyException:      "add an exception",
		textHintException:     "exception",
		textHintUnexcept:      "remove exception",
		textKeyFreeze:         "freeze current overruns",
		textHintFreeze:        "freeze",
		textKeyLower:          "lower the frozen values",
		textHintLower:         "lower",
		textEmptyCheck:        "No violations.",
		textColRule:           "Rule",
		textColValue:          "Value",
		textColLimit:          "Limit",
		textColOrigin:         "Origin",
		textOriginDefault:     "default",
		textOriginProject:     "project",
		textOriginException:   "exception",
		textOriginFrozen:      "frozen",
		textCheckSummary:      "Check:    %d violations, %d notices",
		textCheckFrozen:       "Lists:    %d frozen, %d exceptions",
		textCheckLimits:       "Limits:   %s",
		textCheckLimitsMore:   "          %s",
		textCheckNote:         "          * set for the project",
		textCheckNotice:       "Notice:   the exception for %s (%s) matches no file or function any more: %s",
		textCheckMore:         "Notice:   and %d more",
		textLowered:           "Frozen: %d lowered, %d removed.",
		textLimitTitle:        "Change a limit",
		textLimitQuestion:     "Rule and value, such as: lines-code 400, lines-markdown off. Use default to reset. Rules: %s.",
		textLimitUsage:        "Give the rule and the value, such as: lines-code 400",
		textExceptTitle:       "Add an exception",
		textExceptQuestion:    "File, rule, value or off, and the reason, such as: src/big.go lines-code 800 generated table. For func rules the file is <file>:<function>. Rules: %s.",
		textExceptUsage:       "Give the file, rule, value and reason, such as: src/big.go lines-code 800 generated table",
		textUnexceptTitle:     "Remove an exception",
		textUnexceptQuestion:  "File and optionally the rule, such as: src/big.go lines-code. Without a rule all exceptions of the file go. For func rules the file is <file>:<function>. Rules: %s.",
		textUnexceptUsage:     "Give the file, optionally with a rule, such as: src/big.go lines-code",
		textFreezeTitle:       "Freeze overruns",
		textFreezeQuestion:    "Freeze all violations of today with their value of today?",
		textFreezeConsequence: "This works only while the list is empty. Afterwards the list can only be lowered, never extended.",
		textAnswerFreeze:      "Freeze",
	}
}

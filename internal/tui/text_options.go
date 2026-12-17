package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the settings of a project.
const (
	textSectionWatch       kit.TextID = "argus.options.watch"
	textSectionLimits      kit.TextID = "argus.options.limits"
	textFieldJUnit         kit.TextID = "argus.options.junit"
	textFieldRemote        kit.TextID = "argus.options.remote"
	textFieldStatus        kit.TextID = "argus.options.status"
	textFieldStatusQueued  kit.TextID = "argus.options.statusqueued"
	textFieldBranches      kit.TextID = "argus.options.branches"
	textFieldTags          kit.TextID = "argus.options.tags"
	textFieldWatchRecipe   kit.TextID = "argus.options.recipe"
	textFieldInterval      kit.TextID = "argus.options.interval"
	textFieldCancelRunning kit.TextID = "argus.options.cancelrunning"
	textHintCancelRunning  kit.TextID = "argus.options.cancelrunninghint"
	textHintJUnit          kit.TextID = "argus.options.junithint"
	textHintRemote         kit.TextID = "argus.options.remotehint"
	textHintStatus         kit.TextID = "argus.options.statushint"
	textHintStatusQueued   kit.TextID = "argus.options.statusqueuedhint"
	textHintBranches       kit.TextID = "argus.options.brancheshint"
	textHintTags           kit.TextID = "argus.options.tagshint"
	textHintWatchRecipe    kit.TextID = "argus.options.recipehint"
	textHintInterval       kit.TextID = "argus.options.intervalhint"
	textHintRule           kit.TextID = "argus.options.rulehint"
	textRuleDefault        kit.TextID = "argus.options.ruledefault"
	textRuleLinesCode      kit.TextID = "argus.options.linescode"
	textRuleLinesTest      kit.TextID = "argus.options.linestest"
	textRuleLinesMarkdown  kit.TextID = "argus.options.linesmarkdown"
	textRuleLinesOther     kit.TextID = "argus.options.linesother"
	textRuleCommentRatio   kit.TextID = "argus.options.commentratio"
	textRuleCommentBlock   kit.TextID = "argus.options.commentblock"
	textRuleFuncLines      kit.TextID = "argus.options.funclines"
	textRuleFuncComplex    kit.TextID = "argus.options.funccomplexity"
	textWatchNeedsRecipe   kit.TextID = "argus.options.needsrecipe"
	textWatchNeedsPattern  kit.TextID = "argus.options.needspattern"
	textFieldPlace         kit.TextID = "argus.options.place"
	textHintPlace          kit.TextID = "argus.options.placehint"
	textRuleNumber         kit.TextID = "argus.options.rulenumber"
	textRuleNew            kit.TextID = "argus.options.rulenew"
	textWatchSeconds       kit.TextID = "argus.options.seconds"
	textFieldPorts         kit.TextID = "argus.options.ports"
	textHintPorts          kit.TextID = "argus.options.portshint"
	textPortsNumber        kit.TextID = "argus.options.portsnumber"
	textFieldCleanup       kit.TextID = "argus.options.cleanup"
	textHintCleanup        kit.TextID = "argus.options.cleanuphint"
)

// optionTexts are the texts of the settings of a project in one language.
func optionTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textSectionWatch:       "Automatische Läufe",
			textFieldJUnit:         "JUnit-Dateien",
			textFieldRemote:        "Remote",
			textFieldStatus:        "Statusbefehl",
			textFieldStatusQueued:  "Wartende Läufe melden",
			textFieldBranches:      "Branches",
			textFieldTags:          "Tags",
			textFieldWatchRecipe:   "Rezept",
			textFieldInterval:      "Abstand in Sekunden",
			textFieldCancelRunning: "Laufende ersetzen",
			textHintCancelRunning:  "Auch laufende ältere Läufe des Branches abbrechen.",
			textHintJUnit:          "Muster relativ zum Projekt, etwa reports/*.xml.",
			textHintRemote:         "Das Git-Remote, dessen Commits getestet werden.",
			textHintStatus:         "Programm ohne Argumente, das jeden Lauf auf einem Commit meldet.",
			textHintStatusQueued:   "Meldet auch einen wartenden Lauf, als queued.",
			textHintBranches:       "Muster mit Komma getrennt, etwa main,release/*. Neue Commits starten das Rezept.",
			textHintTags:           "Muster mit Komma getrennt, etwa v*. Neue Tags starten das Rezept.",
			textHintWatchRecipe:    "Das Rezept, das für einen neuen Commit startet.",
			textHintInterval:       "Pause zwischen zwei Abfragen des Remotes, mindestens 30.",
			textWatchNeedsRecipe:   "Automatische Läufe brauchen ein Rezept.",
			textWatchNeedsPattern:  "Bei mehreren Regeln braucht jede ein Muster für Branches oder Tags.",
			textFieldPlace:         "Platz",
			textHintPlace:          "Passen mehrere Regeln auf einen Branch oder Tag, zählt nur die erste.",
			textRuleNumber:         "Regel %d",
			textRuleNew:            "neue Regel",
			textWatchSeconds:       "Der Abstand ist eine ganze Zahl von Sekunden.",
		}
	}
	return map[kit.TextID]string{
		textSectionWatch:       "Automatic runs",
		textFieldJUnit:         "JUnit files",
		textFieldRemote:        "Remote",
		textFieldStatus:        "Status command",
		textFieldStatusQueued:  "Report queued runs",
		textFieldBranches:      "Branches",
		textFieldTags:          "Tags",
		textFieldWatchRecipe:   "Recipe",
		textFieldInterval:      "Interval in seconds",
		textFieldCancelRunning: "Replace running",
		textHintCancelRunning:  "Also cancel older runs of the branch that run.",
		textHintJUnit:          "Pattern relative to the project, such as reports/*.xml.",
		textHintRemote:         "The Git remote whose commits are tested.",
		textHintStatus:         "Program without arguments that reports every run on a commit.",
		textHintStatusQueued:   "Also reports a run that waits, as queued.",
		textHintBranches:       "Patterns separated by commas, such as main,release/*. New commits start the recipe.",
		textHintTags:           "Patterns separated by commas, such as v*. New tags start the recipe.",
		textHintWatchRecipe:    "The recipe that starts for a new commit.",
		textHintInterval:       "The pause between two queries of the remote, at least 30.",
		textWatchNeedsRecipe:   "Automatic runs need a recipe.",
		textWatchNeedsPattern:  "With several rules each needs a pattern for branches or tags.",
		textFieldPlace:         "Place",
		textHintPlace:          "Where several rules match a branch or tag, only the first one counts.",
		textRuleNumber:         "rule %d",
		textRuleNew:            "new rule",
		textWatchSeconds:       "The interval is a whole number of seconds.",
	}
}

// limitTexts are the texts of the limits in the settings of a project in one language.
func limitTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textSectionLimits:     "Grenzwerte für Code",
			textHintRule:          "Der höchste erlaubte Wert, off schaltet die Regel ab.",
			textRuleDefault:       "Standard: %s · %s",
			textRuleLinesCode:     "Zeilen je Codedatei",
			textRuleLinesTest:     "Zeilen je Testdatei",
			textRuleLinesMarkdown: "Zeilen je Markdown",
			textRuleLinesOther:    "Zeilen je anderer Datei",
			textRuleCommentRatio:  "Kommentare in Prozent",
			textRuleCommentBlock:  "Zeilen je Kommentar",
			textRuleFuncLines:     "Zeilen je Funktion",
			textRuleFuncComplex:   "Komplexität je Funktion",
		}
	}
	return map[kit.TextID]string{
		textSectionLimits:     "Limits for code",
		textHintRule:          "The highest value allowed, off switches the rule off.",
		textRuleDefault:       "default: %s · %s",
		textRuleLinesCode:     "Lines per code file",
		textRuleLinesTest:     "Lines per test file",
		textRuleLinesMarkdown: "Lines per Markdown file",
		textRuleLinesOther:    "Lines per other file",
		textRuleCommentRatio:  "Comment share in percent",
		textRuleCommentBlock:  "Lines per comment block",
		textRuleFuncLines:     "Lines per function",
		textRuleFuncComplex:   "Complexity per function",
	}
}

// portTexts are the texts of the ports of a run in the settings of a project in one language.
func portTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textFieldCleanup: "Aufräumrezept",
			textHintCleanup:  "Startet nach jedem Lauf, in jedem Endzustand.",
			textFieldPorts:   "Ports je Lauf",
			textHintPorts:    "0 bis 10 freie Ports auf 127.0.0.1, als QARGUS_PORT_1 und folgende im Rezept.",
			textPortsNumber:  "Die Zahl der Ports ist eine ganze Zahl von 0 bis 10.",
		}
	}
	return map[kit.TextID]string{
		textFieldCleanup: "Cleanup recipe",
		textHintCleanup:  "Runs after every run, whatever its end.",
		textFieldPorts:   "Ports per run",
		textHintPorts:    "0 to 10 free ports on 127.0.0.1, given to the recipe as QARGUS_PORT_1 and on.",
		textPortsNumber:  "The number of ports is a whole number from 0 to 10.",
	}
}

package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the offload setting: its page, the fields of a project, the start of a test and the removal of a host.
const (
	textTabOffload          kit.TextID = "argus.tab.offload"
	textOffloadLead         kit.TextID = "argus.offload.lead"
	textFieldOffloadPattern kit.TextID = "argus.offload.patterns"
	textHintOffloadPattern  kit.TextID = "argus.offload.patternshint"
	textFieldOffloadOrder   kit.TextID = "argus.offload.order"
	textHintOffloadOrder    kit.TextID = "argus.offload.orderhint"
	textFieldOffloadInTurn  kit.TextID = "argus.offload.inturn"
	textFieldOffloadHosts   kit.TextID = "argus.offload.hosts"
	textOffloadNoMachine    kit.TextID = "argus.offload.nomachine"
	textThisMachine         kit.TextID = "argus.offload.thismachine"
	textNothing             kit.TextID = "argus.offload.nothing"
	textOffloadSaved        kit.TextID = "argus.offload.saved"

	textFieldPatternsMode kit.TextID = "argus.offload.patternsmode"
	textHintPatternsMode  kit.TextID = "argus.offload.patternsmodehint"
	textFieldOrderMode    kit.TextID = "argus.offload.ordermode"
	textHintOrderMode     kit.TextID = "argus.offload.ordermodehint"
	textModeInherit       kit.TextID = "argus.offload.inherit"
	textModeNever         kit.TextID = "argus.offload.never"
	textModeOwn           kit.TextID = "argus.offload.own"
	textFieldOwnPatterns  kit.TextID = "argus.offload.ownpatterns"
	textFieldOwnOrder     kit.TextID = "argus.offload.ownorder"
	textOffloadNeedsOwn   kit.TextID = "argus.offload.needsown"

	textStartQuestion    kit.TextID = "argus.offload.startquestion"
	textStartOffloaded   kit.TextID = "argus.offload.startoffloaded"
	textAnswerMachine    kit.TextID = "argus.offload.machine"
	textPreviewChecking  kit.TextID = "argus.offload.checking"
	textPreviewHere      kit.TextID = "argus.offload.here"
	textPreviewHost      kit.TextID = "argus.offload.host"
	textPreviewSkipped   kit.TextID = "argus.offload.skipped"
	textPreviewUnchecked kit.TextID = "argus.offload.unchecked"
	textPickHere         kit.TextID = "argus.offload.pickhere"
	textPickHost         kit.TextID = "argus.offload.pickhost"
	textStartingHost     kit.TextID = "argus.offload.starting"
	textStartChanged     kit.TextID = "argus.offload.changed"
	textChangedHere      kit.TextID = "argus.offload.changedhere"
	textSearching        kit.TextID = "argus.offload.searching"
	textRemedySubdir     kit.TextID = "argus.offload.remedysubdir"
	textRemedyPush       kit.TextID = "argus.offload.remedypush"
	textRemedyNoMachine  kit.TextID = "argus.offload.remedynone"

	textHostTaken         kit.TextID = "argus.offload.hosttaken"
	textHostTakenDevice   kit.TextID = "argus.offload.takendevice"
	textHostTakenProjects kit.TextID = "argus.offload.takenprojects"
	textHostEmptied       kit.TextID = "argus.offload.emptied"
)

// offloadTexts are the texts of the settings of the offload in one language.
func offloadTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textTabOffload:          "Auslagern",
			textOffloadLead:         "Welche Rezepte dieser Rechner auf andere Rechner auslagert. Gilt für jedes Projekt, das nicht abweicht.",
			textFieldOffloadPattern: "Rezepte",
			textHintOffloadPattern:  "Muster mit Komma getrennt, * steht für beliebige Zeichen. Leer lagert nichts aus.",
			textFieldOffloadOrder:   "Reihenfolge",
			textHintOffloadOrder:    "Eingetragene Hosts mit Komma getrennt, :local ist dieser Rechner. Der erste, der den Lauf nimmt, bekommt ihn.",
			textFieldOffloadInTurn:  "Der Reihe nach",
			textFieldOffloadHosts:   "Eingetragene Hosts",
			textOffloadNoMachine:    "Kein Rechner: ausgelagerte Rezepte starten nicht.",
			textThisMachine:         "dieser Rechner",
			textNothing:             "keine",
			textOffloadSaved:        "Die Einstellungen sind gespeichert.",

			textFieldPatternsMode: "Ausgelagerte Rezepte",
			textHintPatternsMode:  "Erben, nie auslagern oder ein eigener Wert für dieses Projekt.",
			textFieldOrderMode:    "Reihenfolge der Rechner",
			textHintOrderMode:     "Erben oder eine eigene Reihenfolge für dieses Projekt.",
			textModeInherit:       "Geerbt: %s",
			textModeNever:         "Nie auslagern",
			textModeOwn:           "Eigener Wert",
			textFieldOwnPatterns:  "Eigene Rezepte",
			textFieldOwnOrder:     "Eigene Reihenfolge",
			textOffloadNeedsOwn:   "Wähle darüber zuerst Eigener Wert.",
		}
	}
	return map[kit.TextID]string{
		textTabOffload:          "Offload",
		textOffloadLead:         "Which recipes this machine hands to other machines. Holds for every project that does not deviate.",
		textFieldOffloadPattern: "Recipes",
		textHintOffloadPattern:  "Patterns separated by commas, * stands for any characters. Empty offloads nothing.",
		textFieldOffloadOrder:   "Order",
		textHintOffloadOrder:    "Registered hosts separated by commas, :local is this machine. The first that takes a run gets it.",
		textFieldOffloadInTurn:  "In turn",
		textFieldOffloadHosts:   "Registered hosts",
		textOffloadNoMachine:    "No machine: offloaded recipes do not start.",
		textThisMachine:         "this machine",
		textNothing:             "none",
		textOffloadSaved:        "The settings are saved.",

		textFieldPatternsMode: "Offloaded recipes",
		textHintPatternsMode:  "Inherit, never offload, or a value of its own for this project.",
		textFieldOrderMode:    "Order of machines",
		textHintOrderMode:     "Inherit, or an order of its own for this project.",
		textModeInherit:       "Inherited: %s",
		textModeNever:         "Never offload",
		textModeOwn:           "Own value",
		textFieldOwnPatterns:  "Own recipes",
		textFieldOwnOrder:     "Own order",
		textOffloadNeedsOwn:   "Choose Own value above first.",
	}
}

// offloadStartTexts are the texts of the start of an offloaded recipe in one language.
func offloadStartTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textStartQuestion:    "%s starten?",
			textStartOffloaded:   "Das Rezept wird ausgelagert.",
			textAnswerMachine:    "anderer Rechner",
			textPreviewChecking:  "Die Hosts werden geprüft …",
			textPreviewHere:      "Läuft auf: diesem Rechner",
			textPreviewHost:      "Läuft auf: Host %s, Commit %.12s",
			textPreviewSkipped:   "Ausgelassen: %s: %s",
			textPreviewUnchecked: "Vorläufig: %s kann noch nicht sagen, ob er das Projekt kennt.",
			textPickHere:         "Gewählt: dieser Rechner",
			textPickHost:         "Gewählt: Host %s, er testet seinen Projektordner ohne Commit",
			textStartingHost:     "%s startet auf Host %s.",
			textStartChanged:     "Anders als gezeigt: %s startet jetzt auf Host %s.",
			textChangedHere:      "Anders als gezeigt: %s läuft jetzt auf diesem Rechner.",
			textSearching:        "Für %s wird ein Rechner gesucht …",
			textRemedySubdir:     "Starte erneut und wähle diesen Rechner, oder trage das Wurzelverzeichnis des Repositorys als Projekt ein.",
			textRemedyPush:       "Committe und pushe, dann starte erneut, oder wähle diesen Rechner.",
			textRemedyNoMachine:  "Prüfe die Hosts und die Reihenfolge (Einstellungen, Auslagern), oder wähle diesen Rechner.",
		}
	}
	return map[kit.TextID]string{
		textStartQuestion:    "Start %s?",
		textStartOffloaded:   "The recipe is offloaded.",
		textAnswerMachine:    "other machine",
		textPreviewChecking:  "Checking the hosts …",
		textPreviewHere:      "Runs on: this machine",
		textPreviewHost:      "Runs on: host %s, commit %.12s",
		textPreviewSkipped:   "Left out: %s: %s",
		textPreviewUnchecked: "Provisional: %s cannot tell yet whether it has the project.",
		textPickHere:         "Chosen: this machine",
		textPickHost:         "Chosen: host %s, it tests its project folder without a commit",
		textStartingHost:     "%s is starting on host %s.",
		textStartChanged:     "Not as shown: %s is starting on host %s now.",
		textChangedHere:      "Not as shown: %s runs on this machine now.",
		textSearching:        "Looking for a machine for %s …",
		textRemedySubdir:     "Start again and choose this machine, or register the root of the repository as the project.",
		textRemedyPush:       "Commit and push, then start again, or choose this machine.",
		textRemedyNoMachine:  "Check the hosts and the order (Settings, Offload), or choose this machine.",
	}
}

// offloadHostTexts are the texts of the removal of a host from the orders in one language.
func offloadHostTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textHostTaken:         "%s wurde entfernt aus %s.",
			textHostTakenDevice:   "der Reihenfolge dieses Rechners",
			textHostTakenProjects: "der Reihenfolge der Projekte %s",
			textHostEmptied:       "Leer ist jetzt %s: ausgelagerte Rezepte starten dort nicht mehr.",
		}
	}
	return map[kit.TextID]string{
		textHostTaken:         "%s was taken out of %s.",
		textHostTakenDevice:   "the order of this machine",
		textHostTakenProjects: "the order of the projects %s",
		textHostEmptied:       "Now empty: %s. Offloaded recipes no longer start there.",
	}
}

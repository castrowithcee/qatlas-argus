package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the command line: the names and sentences of the commands and why one is not possible now. A
// name is lower case words separated by single blanks, as the command line requires.
const (
	textCmdProject     kit.TextID = "argus.cmd.project"
	textCmdArea        kit.TextID = "argus.cmd.area"
	textCmdTab         kit.TextID = "argus.cmd.tab"
	textCmdEntry       kit.TextID = "argus.cmd.entry"
	textCmdProjectDesc kit.TextID = "argus.cmd.projectdesc"
	textCmdOpenProject kit.TextID = "argus.cmd.openproject"
	textCmdProjectGone kit.TextID = "argus.cmd.projectgone"

	textCmdAddName      kit.TextID = "argus.cmd.add.name"
	textCmdAddDesc      kit.TextID = "argus.cmd.add.desc"
	textCmdStartName    kit.TextID = "argus.cmd.start.name"
	textCmdStartDesc    kit.TextID = "argus.cmd.start.desc"
	textCmdCancelName   kit.TextID = "argus.cmd.cancel.name"
	textCmdCancelDesc   kit.TextID = "argus.cmd.cancel.desc"
	textCmdCheckName    kit.TextID = "argus.cmd.check.name"
	textCmdCheckDesc    kit.TextID = "argus.cmd.check.desc"
	textCmdInstallName  kit.TextID = "argus.cmd.install.name"
	textCmdInstallDesc  kit.TextID = "argus.cmd.install.desc"
	textCmdSStartName   kit.TextID = "argus.cmd.sstart.name"
	textCmdSStartDesc   kit.TextID = "argus.cmd.sstart.desc"
	textCmdSStopName    kit.TextID = "argus.cmd.sstop.name"
	textCmdSStopDesc    kit.TextID = "argus.cmd.sstop.desc"
	textCmdSRestartName kit.TextID = "argus.cmd.srestart.name"
	textCmdSRestartDesc kit.TextID = "argus.cmd.srestart.desc"
	textCmdSRemoveName  kit.TextID = "argus.cmd.sremove.name"
	textCmdSRemoveDesc  kit.TextID = "argus.cmd.sremove.desc"

	textCmdStartWhere  kit.TextID = "argus.cmd.why.startwhere"
	textCmdStartTests  kit.TextID = "argus.cmd.why.starttests"
	textCmdMarkRecipe  kit.TextID = "argus.cmd.why.markrecipe"
	textCmdTestShown   kit.TextID = "argus.cmd.why.testshown"
	textCmdCancelWhere kit.TextID = "argus.cmd.why.cancelwhere"
	textCmdCancelMark  kit.TextID = "argus.cmd.why.cancelmark"
	textCmdCheckWhere  kit.TextID = "argus.cmd.why.checkwhere"

	textCmdServiceUnsupported kit.TextID = "argus.cmd.why.serviceunsupported"
	textCmdServiceUnread      kit.TextID = "argus.cmd.why.serviceunread"
	textCmdServiceError       kit.TextID = "argus.cmd.why.serviceerror"
	textCmdServiceRuns        kit.TextID = "argus.cmd.why.serviceruns"
	textCmdServiceBusy        kit.TextID = "argus.cmd.service.busy"
	textCmdServiceDown        kit.TextID = "argus.cmd.why.servicedown"
	textCmdServiceNotSet      kit.TextID = "argus.cmd.why.servicenotset"
)

// commandTexts are the texts of the command line in one language.
func commandTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return commandGerman()
	}
	return commandEnglish()
}

func commandGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCmdProject:     "projekt",
		textCmdArea:        "Öffnet den Bereich %s.",
		textCmdTab:         "Öffnet %s in %s.",
		textCmdEntry:       "Öffnet %s des offenen Projekts.",
		textCmdProjectDesc: "Öffnet das Projekt %s.",
		textCmdOpenProject: "Öffne zuerst ein Projekt in Projekte.",
		textCmdProjectGone: "Das Projekt ist nicht mehr eingetragen.",

		textCmdAddName:      "neues projekt",
		textCmdAddDesc:      "Fügt ein Projekt über den Pfad seines Ordners hinzu.",
		textCmdStartName:    "test starten",
		textCmdStartDesc:    "Startet das markierte Rezept oder einen Test auf dem Host.",
		textCmdCancelName:   "test abbrechen",
		textCmdCancelDesc:   "Bricht den laufenden Test ab.",
		textCmdCheckName:    "code prüfen",
		textCmdCheckDesc:    "Prüft den Code des markierten Projekts gegen seine Grenzwerte.",
		textCmdInstallName:  "dienst einrichten",
		textCmdInstallDesc:  "Richtet den Dienst dieses Rechners ein.",
		textCmdSStartName:   "dienst starten",
		textCmdSStartDesc:   "Startet den Dienst dieses Rechners.",
		textCmdSStopName:    "dienst stoppen",
		textCmdSStopDesc:    "Stoppt den Dienst dieses Rechners.",
		textCmdSRestartName: "dienst neu starten",
		textCmdSRestartDesc: "Startet den Dienst dieses Rechners neu.",
		textCmdSRemoveName:  "dienst entfernen",
		textCmdSRemoveDesc:  "Entfernt den Dienst dieses Rechners.",

		textCmdStartWhere:  "Öffne in Projekte ein Projekt, gehe zu Rezepte und markiere ein Rezept. Tests eines Hosts startest du in Tests.",
		textCmdStartTests:  "Wähle zuerst in Hosts einen Host. Tests dieses Rechners startest du bei den Rezepten eines Projekts.",
		textCmdMarkRecipe:  "Markiere zuerst ein Rezept in der Liste.",
		textCmdTestShown:   "Der Test dieses Projekts steht an Stelle der Rezepte. Schließe ihn zuerst.",
		textCmdCancelWhere: "Ein Test lässt sich dort abbrechen, wo er läuft: bei den Rezepten seines Projekts oder markiert in Tests auf einem Host.",
		textCmdCancelMark:  "Markiere zuerst einen laufenden oder wartenden Test des Hosts.",
		textCmdCheckWhere:  "Der Code wird in Code geprüft. Markiere zuerst in Projekte ein Projekt und öffne dann Code.",

		textCmdServiceUnsupported: "Der Dienst wird auf diesem System noch nicht unterstützt.",
		textCmdServiceUnread:      "Der Zustand des Dienstes ist noch nicht gelesen. Öffne Hosts und versuche es dann erneut.",
		textCmdServiceError:       "Der Zustand des Dienstes ist nicht lesbar: %s",
		textCmdServiceRuns:        "Der Dienst läuft schon.",
		textCmdServiceBusy:        "Der letzte Schritt des Dienstes ist noch nicht fertig.",
		textCmdServiceDown:        "Der Dienst läuft nicht.",
		textCmdServiceNotSet:      "Der Dienst ist nicht eingerichtet. Richte ihn zuerst ein.",
	}
}

func commandEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCmdProject:     "project",
		textCmdArea:        "Opens the area %s.",
		textCmdTab:         "Opens %s in %s.",
		textCmdEntry:       "Opens %s of the open project.",
		textCmdProjectDesc: "Opens the project %s.",
		textCmdOpenProject: "Open a project in Projects first.",
		textCmdProjectGone: "The project is no longer registered.",

		textCmdAddName:      "add project",
		textCmdAddDesc:      "Adds a project by the path of its folder.",
		textCmdStartName:    "start test",
		textCmdStartDesc:    "Starts the marked recipe, or a test on the host.",
		textCmdCancelName:   "cancel test",
		textCmdCancelDesc:   "Cancels the running test.",
		textCmdCheckName:    "check code",
		textCmdCheckDesc:    "Checks the code of the marked project against its limits.",
		textCmdInstallName:  "service setup",
		textCmdInstallDesc:  "Sets up the service of this device.",
		textCmdSStartName:   "service start",
		textCmdSStartDesc:   "Starts the service of this device.",
		textCmdSStopName:    "service stop",
		textCmdSStopDesc:    "Stops the service of this device.",
		textCmdSRestartName: "service restart",
		textCmdSRestartDesc: "Restarts the service of this device.",
		textCmdSRemoveName:  "service remove",
		textCmdSRemoveDesc:  "Removes the service of this device.",

		textCmdStartWhere:  "Open a project in Projects, go to Recipes and mark a recipe. Tests of a host start in Tests.",
		textCmdStartTests:  "Choose a host in Hosts first. Tests of this device start in the recipes of a project.",
		textCmdMarkRecipe:  "Mark a recipe in the list first.",
		textCmdTestShown:   "The test of this project stands in place of the recipes. Close it first.",
		textCmdCancelWhere: "A test cancels where it runs: in the recipes of its project, or marked in Tests on a host.",
		textCmdCancelMark:  "Mark a running or waiting test of the host first.",
		textCmdCheckWhere:  "The code is checked in Code. Mark a project in Projects first, then open Code.",

		textCmdServiceUnsupported: "The service is not supported on this system yet.",
		textCmdServiceUnread:      "The state of the service is not read yet. Open Hosts and try again.",
		textCmdServiceError:       "The state of the service cannot be read: %s",
		textCmdServiceRuns:        "The service is already running.",
		textCmdServiceBusy:        "The last step of the service is not done yet.",
		textCmdServiceDown:        "The service is not running.",
		textCmdServiceNotSet:      "The service is not set up. Set it up first.",
	}
}

package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the update: the setting, the mark in the header, the command, the questions and the messages.
const (
	textFieldRelease kit.TextID = "argus.field.release"
	textHintRelease  kit.TextID = "argus.fieldhint.release"

	textCmdUpdateName kit.TextID = "argus.cmd.update.name"
	textCmdUpdateDesc kit.TextID = "argus.cmd.update.desc"

	textHeaderUpdate   kit.TextID = "argus.header.update"
	textHeaderUpdating kit.TextID = "argus.header.updating"
	textHeaderRestart  kit.TextID = "argus.header.restart"

	textUpdateNone        kit.TextID = "argus.update.none"
	textUpdateDevelopment kit.TextID = "argus.update.development"
	textUpdateBusy        kit.TextID = "argus.update.busy"
	textUpdateOff         kit.TextID = "argus.update.off"
	textUpdateChecking    kit.TextID = "argus.update.checking"
	textUpdateCheckFailed kit.TextID = "argus.update.checkfailed"
	textUpdateCurrent     kit.TextID = "argus.update.current"
	textUpdateTitle       kit.TextID = "argus.update.title"
	textUpdateAsk         kit.TextID = "argus.update.ask"
	textUpdateOlder       kit.TextID = "argus.update.older"
	textUpdatePre         kit.TextID = "argus.update.pre"
	textUpdateRenames     kit.TextID = "argus.update.renames"
	textUpdateOthers      kit.TextID = "argus.update.others"
	textUpdateService     kit.TextID = "argus.update.service"
	textUpdateTest        kit.TextID = "argus.update.test"
	textUpdateInstalling  kit.TextID = "argus.update.installing"
	textUpdateFailed      kit.TextID = "argus.update.failed"
	textUpdateInstalled   kit.TextID = "argus.update.installed"
	textUpdateDone        kit.TextID = "argus.update.done"
	textUpdateRestart     kit.TextID = "argus.update.restart"

	textUpdateServiceRestarts kit.TextID = "argus.update.service.restarts"
	textUpdateServiceByHand   kit.TextID = "argus.update.service.byhand"
	textUpdateServiceNone     kit.TextID = "argus.update.service.none"
	textUpdateServiceFailed   kit.TextID = "argus.update.service.failed"
	textUpdateTransitions     kit.TextID = "argus.update.transitions"

	textAnswerUpdate kit.TextID = "argus.answer.update"
	textAnswerQuit   kit.TextID = "argus.answer.quit"
	textAnswerClose  kit.TextID = "argus.answer.close"
)

// updateTexts are the texts of the update in one language.
func updateTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return updateGerman()
	}
	return updateEnglish()
}

func updateGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textFieldRelease: "Auf Updates prüfen",
		textHintRelease:  "Fragt beim Start und danach höchstens einmal am Tag den Release-Server, ob es eine neuere Version gibt. Aus sendet nichts.",

		textCmdUpdateName: "update",
		textCmdUpdateDesc: "Sucht nach einer neuen Version und installiert sie nach einer Rückfrage.",

		textHeaderUpdate:   "Update %s",
		textHeaderUpdating: "Installiere %s",
		textHeaderRestart:  "Neustart nötig",

		textUpdateNone:        "Dieses Programm kann sich nicht selbst aktualisieren.",
		textUpdateDevelopment: "Ein Entwicklungsstand ohne Version kann sich nicht aktualisieren. Installiere zuerst ein Release.",
		textUpdateBusy:        "Ein Update wird gerade installiert.",
		textUpdateOff:         "Die Prüfung auf Updates ist ausgeschaltet. Schalte sie unter Einstellungen in Allgemein ein, dann sendet qargus Anfragen an den Release-Server.",
		textUpdateChecking:    "Suche nach einer neuen Version.",
		textUpdateCheckFailed: "Die Suche nach einer neuen Version ist fehlgeschlagen: %s",
		textUpdateCurrent:     "qargus %s ist aktuell.",
		textUpdateTitle:       "Update",
		textUpdateAsk:         "qargus von %s auf %s aktualisieren?",
		textUpdateOlder:       "Das ist ein älteres Release als das laufende.",
		textUpdatePre:         "Das ist ein Pre-Release.",
		textUpdateRenames:     "Das laufende Programm wird beiseitegelegt und beim nächsten Start von qargus gelöscht.",
		textUpdateOthers:      "%d andere qargus-Prozesse laufen mit der alten Version weiter, bis sie neu starten.",
		textUpdateService:     "Ein eingerichteter Dienst bringt seine laufenden und wartenden Tests zu Ende und startet dann neu. Ein von Hand gestarteter Dienst behält die alte Version.",
		textUpdateTest:        "Der Test, den diese Oberfläche gestartet hat, wird beim Beenden abgebrochen.",
		textUpdateInstalling:  "Installiere %s. Die Oberfläche bleibt bedienbar.",
		textUpdateFailed:      "Das Update ist fehlgeschlagen: %s. Die Installation bleibt unverändert, sofern die Meldung nichts anderes sagt.",
		textUpdateInstalled:   "qargus %s ist installiert. Starte qargus neu.",
		textUpdateDone:        "qargus %s ist installiert.",
		textUpdateRestart:     "Diese Oberfläche läuft noch mit der alten Version. Beende qargus und starte es neu.",

		textUpdateServiceRestarts: "Der Dienst startet mit der neuen Version neu, sobald seine laufenden und wartenden Tests zu Ende sind.",
		textUpdateServiceByHand:   "Ein mit qargus serve gestarteter Dienst behält die alte Version. Beende ihn und starte ihn selbst neu.",
		textUpdateServiceNone:     "Kein Dienst dieses Rechners war erreichbar.",
		textUpdateServiceFailed:   "Der Dienst ließ sich nicht zum Neustart auffordern und behält die alte Version: %s. Führe qargus service restart aus, sobald seine Tests zu Ende sind.",
		textUpdateTransitions:     "Die Übergänge des neuen Releases sind nicht alle gelaufen: %s. Führe qargus update %s aus, um es erneut zu versuchen.",

		textAnswerUpdate: "Aktualisieren",
		textAnswerQuit:   "Beenden",
		textAnswerClose:  "Schließen",
	}
}

func updateEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textFieldRelease: "Check for updates",
		textHintRelease:  "Asks the release server at the start, then at most once a day, whether a newer version exists. Off sends nothing.",

		textCmdUpdateName: "update",
		textCmdUpdateDesc: "Looks for a new version and installs it after a question.",

		textHeaderUpdate:   "Update %s",
		textHeaderUpdating: "Installing %s",
		textHeaderRestart:  "Restart needed",

		textUpdateNone:        "This program cannot update itself.",
		textUpdateDevelopment: "A development build without a version cannot update. Install a release first.",
		textUpdateBusy:        "An update is being installed right now.",
		textUpdateOff:         "Checking for updates is switched off. Switch it on in Settings under General, and qargus will contact the release server.",
		textUpdateChecking:    "Looking for a new version.",
		textUpdateCheckFailed: "Looking for a new version failed: %s",
		textUpdateCurrent:     "qargus %s is up to date.",
		textUpdateTitle:       "Update",
		textUpdateAsk:         "Update qargus from %s to %s?",
		textUpdateOlder:       "This is an older release than the one running.",
		textUpdatePre:         "This is a pre-release.",
		textUpdateRenames:     "The running program is moved aside and removed the next time qargus starts.",
		textUpdateOthers:      "%d other qargus processes keep running the old version until they restart.",
		textUpdateService:     "A service that is set up finishes its running and waiting tests, then restarts. A service started by hand keeps the old version.",
		textUpdateTest:        "The test this interface started is cancelled when you quit.",
		textUpdateInstalling:  "Installing %s. The interface stays usable.",
		textUpdateFailed:      "The update failed: %s. The installation is unchanged unless the message says otherwise.",
		textUpdateInstalled:   "qargus %s is installed. Restart qargus.",
		textUpdateDone:        "qargus %s is installed.",
		textUpdateRestart:     "This interface still runs the old version. Quit qargus and start it again.",

		textUpdateServiceRestarts: "The service restarts with the new version as soon as its running and waiting tests are done.",
		textUpdateServiceByHand:   "A service started with qargus serve keeps the old version. Stop it and start it again yourself.",
		textUpdateServiceNone:     "No service of this device was reachable.",
		textUpdateServiceFailed:   "The service could not be asked to restart and keeps the old version: %s. Run qargus service restart once its tests are done.",
		textUpdateTransitions:     "The transitions of the new release did not all run: %s. Run qargus update %s to retry.",

		textAnswerUpdate: "Update",
		textAnswerQuit:   "Quit",
		textAnswerClose:  "Close",
	}
}

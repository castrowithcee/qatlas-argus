package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the service of this device in the area Hosts.
const (
	textKeyServiceStart          kit.TextID = "argus.key.service.start"
	textKeyServiceStop           kit.TextID = "argus.key.service.stop"
	textKeyServiceRestart        kit.TextID = "argus.key.service.restart"
	textKeyServiceSetup          kit.TextID = "argus.key.service.setup"
	textKeyServiceRemove         kit.TextID = "argus.key.service.remove"
	textServiceTitle             kit.TextID = "argus.service.title"
	textServiceState             kit.TextID = "argus.service.state"
	textServiceUnsupported       kit.TextID = "argus.service.unsupported"
	textServiceInstalled         kit.TextID = "argus.service.installed"
	textServiceNotInstalled      kit.TextID = "argus.service.notinstalled"
	textServiceRunning           kit.TextID = "argus.service.running"
	textServiceStopped           kit.TextID = "argus.service.stopped"
	textServiceByHand            kit.TextID = "argus.service.byhand"
	textServiceProcess           kit.TextID = "argus.service.process"
	textServiceVersion           kit.TextID = "argus.service.version"
	textServiceTests             kit.TextID = "argus.service.tests"
	textServiceRestarting        kit.TextID = "argus.service.restarting"
	textServiceLingerOn          kit.TextID = "argus.service.linger.on"
	textServiceLingerOff         kit.TextID = "argus.service.linger.off"
	textServicePath              kit.TextID = "argus.service.path"
	textServicePathMore          kit.TextID = "argus.service.path.more"
	textServiceConsequence       kit.TextID = "argus.service.consequence"
	textServiceInstall           kit.TextID = "argus.service.install"
	textServiceStop              kit.TextID = "argus.service.stop"
	textServiceRestart           kit.TextID = "argus.service.restart"
	textServiceSetupQuestion     kit.TextID = "argus.service.setup.question"
	textServiceRemoveQuestion    kit.TextID = "argus.service.remove.question"
	textServiceRemoveConsequence kit.TextID = "argus.service.remove.consequence"
	textServiceCancelQuestion    kit.TextID = "argus.service.cancel.question"
	textServiceCancelConsequence kit.TextID = "argus.service.cancel.consequence"
	textServiceLingerOffer       kit.TextID = "argus.service.linger.offer"
	textServiceInstallLinger     kit.TextID = "argus.service.install.linger"
	textServiceInstallOnly       kit.TextID = "argus.service.install.only"
	textServiceLingerStays       kit.TextID = "argus.service.linger.stays"
)

// serviceTexts are the texts of the service in one language.
func serviceTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return serviceGerman()
	}
	return serviceEnglish()
}

func serviceGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textKeyServiceStart:          "starten",
		textKeyServiceStop:           "stoppen",
		textKeyServiceRestart:        "neu starten",
		textKeyServiceSetup:          "einrichten",
		textKeyServiceRemove:         "entfernen",
		textServiceTitle:             "Dienst dieses Rechners",
		textServiceState:             "Dienst:   %s",
		textServiceUnsupported:       "auf diesem System noch nicht unterstützt",
		textServiceInstalled:         "eingerichtet",
		textServiceNotInstalled:      "nicht eingerichtet",
		textServiceRunning:           "läuft",
		textServiceStopped:           "läuft nicht",
		textServiceByHand:            "von Hand mit qargus serve gestartet",
		textServiceProcess:           "Prozess %s",
		textServiceVersion:           "Version %s",
		textServiceTests:             "Tests: %s",
		textServiceRestarting:        "          Nach einem Update: startet neu, sobald seine Tests fertig sind",
		textServiceLingerOn:          "Linger:   an, läuft auch ohne Anmeldung",
		textServiceLingerOff:         "Linger:   aus, läuft nur während einer Anmeldung. Dauerhaft mit:\n          %s",
		textServicePath:              "Suchpfad: %s",
		textServicePathMore:          "… ganz mit qargus service status",
		textServiceConsequence:       "Einrichten übernimmt den Suchpfad dieses Terminals. Ein laufender Dienst nutzt ihn nach einem Neustart.",
		textServiceInstall:           "Einrichten",
		textServiceStop:              "Stoppen",
		textServiceRestart:           "Neu starten",
		textServiceSetupQuestion:     "Den Dienst dieses Rechners einrichten?",
		textServiceRemoveQuestion:    "Den Dienst dieses Rechners entfernen?",
		textServiceRemoveConsequence: "Ein laufender Dienst endet und bricht seine Tests ab.",
		textServiceCancelQuestion:    "Das bricht laufende und wartende Tests des Dienstes ab: %d. Fortfahren?",
		textServiceCancelConsequence: "Nur Tests des Dienstes enden. Tests aus einem Terminal laufen weiter.",
		textServiceLingerOffer:       "Linger ist aus: Der Dienst endet mit deiner letzten Abmeldung. Es einzuschalten betrifft alle deine Benutzerdienste, sudo fragt eventuell nach dem Passwort.",
		textServiceInstallLinger:     "Mit Linger",
		textServiceInstallOnly:       "Ohne Linger",
		textServiceLingerStays:       "Linger bleibt aus. Führe es selbst aus: %s",
	}
}

func serviceEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textKeyServiceStart:          "start",
		textKeyServiceStop:           "stop",
		textKeyServiceRestart:        "restart",
		textKeyServiceSetup:          "set up",
		textKeyServiceRemove:         "remove",
		textServiceTitle:             "Service of this device",
		textServiceState:             "Service:  %s",
		textServiceUnsupported:       "not supported on this system yet",
		textServiceInstalled:         "set up",
		textServiceNotInstalled:      "not set up",
		textServiceRunning:           "running",
		textServiceStopped:           "not running",
		textServiceByHand:            "started by hand with qargus serve",
		textServiceProcess:           "process %s",
		textServiceVersion:           "version %s",
		textServiceTests:             "tests: %s",
		textServiceRestarting:        "          After an update: restarts as soon as its tests are done",
		textServiceLingerOn:          "Linger:   on, runs without a login too",
		textServiceLingerOff:         "Linger:   off, runs only while you are logged in. To keep it running:\n          %s",
		textServicePath:              "Path:     %s",
		textServicePathMore:          "… in full with qargus service status",
		textServiceConsequence:       "Setting up takes over the search path of this terminal. A running service uses it after a restart.",
		textServiceInstall:           "Set up",
		textServiceStop:              "Stop",
		textServiceRestart:           "Restart",
		textServiceSetupQuestion:     "Set up the service of this device?",
		textServiceRemoveQuestion:    "Remove the service of this device?",
		textServiceRemoveConsequence: "A running service ends and cancels its tests.",
		textServiceCancelQuestion:    "This cancels running and waiting tests of the service: %d. Continue?",
		textServiceCancelConsequence: "Only tests of the service end. Tests from a terminal go on.",
		textServiceLingerOffer:       "Linger is off: the service ends with your last logout. Turning it on affects all your user services, and sudo may ask for your password.",
		textServiceInstallLinger:     "With linger",
		textServiceInstallOnly:       "Without linger",
		textServiceLingerStays:       "Linger stays off. Run it yourself: %s",
	}
}

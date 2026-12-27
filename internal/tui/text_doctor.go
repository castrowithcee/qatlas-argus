package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
)

// The texts of the checks of this device in the area Hosts.
const (
	textKeyCheck      kit.TextID = "argus.key.check.device"
	textExplainDevice kit.TextID = "argus.explain.check.device"
	textDoctorTitle   kit.TextID = "argus.doctor.view.title"
	textCmdDoctorDesc kit.TextID = "argus.cmd.doctor.desc"
	textExplainRepair kit.TextID = "argus.explain.repair"
	textExplainNo     kit.TextID = "argus.explain.no"
	textRepairBusy    kit.TextID = "argus.doctor.view.busy"
)

// doctorText is the ID of a text of the checks in the catalog.
func doctorText(id doctor.MessageID) kit.TextID { return kit.TextID("argus.doctor." + string(id)) }

// doctorTexts are the texts of the checks in one language; package doctor holds the English ones of the checks.
func doctorTexts(lang i18n.Lang) map[kit.TextID]string {
	texts, checks := map[kit.TextID]string{
		textKeyCheck:      "check device",
		textExplainDevice: "Checks this device, its service and the projects.",
		textDoctorTitle:   "Checks of this device",
		textCmdDoctorDesc: "Checks this device, its service and the projects",
		textExplainRepair: "Repairs the marked finding, after a question.",
		textExplainNo:     "Answers a question with no.",
		textRepairBusy:    "another change of this device is under way, try again once it is done",
	}, doctor.English()
	// The interface repairs itself, where the command line is named elsewhere.
	checks[doctor.NextInstallOffer] = "Repair it here to install %s, which asks first, or install it by hand: %s"
	checks[doctor.NextLingerOffer] = "Repair it here to turn it on, which asks first, or run `loginctl enable-linger` once."
	if lang == i18n.German {
		texts, checks = map[kit.TextID]string{
			textKeyCheck:      "Rechner prüfen",
			textExplainDevice: "Prüft diesen Rechner, seinen Dienst und die Projekte.",
			textDoctorTitle:   "Prüfung dieses Rechners",
			textCmdDoctorDesc: "Prüft diesen Rechner, seinen Dienst und die Projekte",
			textExplainRepair: "Repariert den markierten Befund nach einer Rückfrage.",
			textExplainNo:     "Beantwortet eine Rückfrage mit Nein.",
			textRepairBusy:    "Eine andere Änderung an diesem Rechner läuft, versuche es danach erneut",
		}, doctorGerman()
	}
	for id, text := range checks {
		texts[doctorText(id)] = text
	}
	return texts
}

func doctorGerman() map[doctor.MessageID]string {
	texts := machineGerman()
	maps.Copy(texts, projectsGerman())
	return texts
}

// machineGerman are the titles and the texts of the checks of the machine.
func machineGerman() map[doctor.MessageID]string {
	return map[doctor.MessageID]string{
		doctor.AreaMachine: "Rechner", doctor.AreaService: "Dienst", doctor.AreaProjects: "Projekte",

		doctor.TitleGit: "git", doctor.TitleDataDir: "Datenordner", doctor.TitleDisk: "Freier Speicherplatz",
		doctor.TitleState: "Datenbank", doctor.TitleJust: "just", doctor.TitleMake: "make", doctor.TitleBudget: "Budget",
		doctor.TitleUserManager: "Benutzer-Manager von systemd", doctor.TitleService: "Benutzerdienst",
		doctor.TitleLinger: "Linger", doctor.TitleContainer: "Container-Laufzeit", doctor.TitleRemote: "Remotes",
		doctor.TitleStatusCommand: "Status-Befehle", doctor.TitleRecipes: "Rezepte der Watch-Regeln",

		doctor.CauseNotFound:        "%s liegt nicht im Suchpfad",
		doctor.NextInstall:          "Installiere %s und sorge dafür, dass es im PATH liegt.",
		doctor.NextInstallByHand:    "Installiere %s von Hand und sorge dafür, dass es im PATH liegt: %s",
		doctor.NextInstallOffer:     "Repariere es hier, um %s nach einer Rückfrage zu installieren, oder installiere es von Hand: %s",
		doctor.CauseNewPath:         "Es wurde gerade installiert, dieser Prozess kennt aber nur den alten Suchpfad",
		doctor.NextNewPath:          "Öffne ein neues Terminal und führe dort noch einmal `qargus doctor` aus.",
		doctor.CauseRunnerNeeded:    "Das Projekt hat eine Datei für %s, das nicht im Suchpfad liegt",
		doctor.CauseRunnerOptional:  "%s liegt nicht im Suchpfad, kein Projekt braucht es",
		doctor.CauseDataDirNotDir:   "Das ist kein Ordner",
		doctor.CauseDataDirReadOnly: "Nicht beschreibbar: %s",
		doctor.CauseDataDirAbsent:   "Er existiert noch nicht. Der erste Befehl, der ihn braucht, legt ihn an",
		doctor.NextDataDir:          "Gib deinem Benutzer Schreibrechte oder setze QARGUS_DATA_DIR auf einen beschreibbaren Ordner.",
		doctor.CauseDisk:            "Nur %d MiB sind frei, weniger als %d MiB",
		doctor.NextDisk:             "Schaffe Platz, zum Beispiel mit `qargus retention prune`.",
		doctor.CauseStateSchema:     "%s",
		doctor.NextStateSchema:      "Führe `qargus project list` mit dem neuesten qargus aus, um die Datenbank zu aktualisieren.",
		doctor.CauseStateUnreadable: "Nicht lesbar: %s",
		doctor.NextState:            "Prüfe die Datei im Datenordner. Eine Sicherung liegt in seinem Ordner backups.",

		doctor.CauseBudgetRuns:     "%d Läufe gleichzeitig auf %d Kernen",
		doctor.CauseBudgetCPU:      "%d Läufe mit je %d%% eines Kerns brauchen mehr als die %d Kerne",
		doctor.CauseBudgetMemory:   "%d Läufe mit je %d MiB brauchen mehr als die %d MiB Arbeitsspeicher",
		doctor.CauseBudgetNoLimits: "Die Grenzen für CPU und Speicher sind gesetzt, dieses System kann sie aber nicht durchsetzen",
		doctor.NextBudget:          "Ändere es mit `qargus test budget set`.",
	}
}

// projectsGerman are the texts of the checks of the service, the containers and the projects.
func projectsGerman() map[doctor.MessageID]string {
	return map[doctor.MessageID]string{
		doctor.ReasonNotLinux:     "Der Dienst läuft nur unter Linux",
		doctor.CauseNoUserManager: "Kein Benutzer-Manager von systemd ist erreichbar, daher gelten die Grenzen für CPU und Speicher nicht und der Dienst lässt sich nicht einrichten",
		doctor.NextUserManager:    "Melde dich als dieser Benutzer an, nicht über su oder sudo, auf einem System mit systemd.",
		doctor.CauseNotInstalled:  "Der Dienst ist nicht so eingerichtet, dass er bei der Anmeldung startet",
		doctor.NextInstallService: "Führe `qargus service install` aus oder bei Bedarf `qargus serve` in einem Terminal.",
		doctor.CauseServiceUnit:   "Sein Zustand ist nicht lesbar: %s",
		doctor.CauseNoLinger:      "Der Dienst endet nach der letzten Abmeldung",
		doctor.NextLinger:         "Führe einmal `loginctl enable-linger` aus.",
		doctor.NextLingerOffer:    "Repariere es hier, um es nach einer Rückfrage einzuschalten, oder führe einmal `loginctl enable-linger` aus.",
		doctor.ReasonNoLoginctl:   "loginctl ist nicht verfügbar",

		doctor.RepairInstall:    "%s mit %s installieren",
		doctor.RepairLinger:     "Linger für deinen Benutzer einschalten, das betrifft alle deine Benutzerdienste",
		doctor.StepIfRefused:    "Nur wenn das System das ablehnt: %s",
		doctor.RepairNotCarried: "Die Paketverwaltung führt %s nicht. Installiere es von Hand: %s",
		doctor.RepairFailed:     "%s. Führe es selbst in einem Terminal aus: `%s`",

		doctor.CauseNoContainer:    "Weder docker noch podman ist installiert, qargus braucht keines davon",
		doctor.NextNoContainer:     "Installiere nur dann eines, wenn deine Rezepte Container brauchen.",
		doctor.CauseRootful:        "Sie läuft mit root, daher haben ihre Gruppe oder ihr Benutzer praktisch root-Rechte",
		doctor.NextRootful:         "Erwäge den Betrieb der Laufzeit ohne root.",
		doctor.CauseContainerVM:    "Sie läuft auf diesem System in einer virtuellen Maschine",
		doctor.ReasonContainerDown: "Die Laufzeit antwortet nicht",

		doctor.NoProjectsRemote: "Kein Projekt hat ein Remote",
		doctor.NoProjectsStatus: "Kein Projekt hat einen Status-Befehl",
		doctor.NoProjectsWatch:  "Kein Projekt überwacht sein Remote",
		doctor.SubjectProject:   "%s",
		doctor.SubjectRecipe:    "%s: Rezept %s",
		doctor.CauseProjectGone: "Der Ordner %s des Projekts fehlt",
		doctor.NextProjectGone:  "Stelle den Ordner wieder her oder entferne das Projekt mit `qargus project remove`.",
		doctor.CauseRemote:      "%s",
		doctor.NextRemote:       "Prüfe die Adresse mit `git ls-remote`. Ein privates Repo braucht einen Git-Zugang (`qargus git-access add`) oder über SSH einen Schlüssel ohne Passphrase. Liegt das Token im Tresor, entsperre ihn (`qargus vault unlock`).",
		doctor.CauseStatus:      "Der Status-Befehl %s fehlt oder ist nicht ausführbar",
		doctor.NextStatus:       "Setze mit `qargus project set --status-command` ein vorhandenes Programm oder mache es ausführbar.",
		doctor.CauseNoRecipe:    "Der Projektordner hat kein Rezept %s für die Watch-Regel",
		doctor.NextNoRecipe:     "Lege das Rezept an oder ändere die Regel mit `qargus project set`.",
		doctor.ReasonRecipes:    "Die Rezepte von %s lassen sich nicht lesen",
	}
}

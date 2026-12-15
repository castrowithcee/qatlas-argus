package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the area Hosts and of the area Tests on a host.
const (
	textAreaHosts             kit.TextID = "argus.area.hosts"
	textEmptyHosts            kit.TextID = "argus.empty.hosts"
	textEmptyHostRuns         kit.TextID = "argus.empty.hostruns"
	textHintUse               kit.TextID = "argus.hint.use"
	textHintAddHost           kit.TextID = "argus.hint.addhost"
	textHintRemoveHost        kit.TextID = "argus.hint.removehost"
	textColAddress            kit.TextID = "argus.col.address"
	textColVersion            kit.TextID = "argus.col.version"
	textColRunning            kit.TextID = "argus.col.running"
	textColWaiting            kit.TextID = "argus.col.waiting"
	textHostLocal             kit.TextID = "argus.host.local"
	textHostThis              kit.TextID = "argus.host.this"
	textHostReachable         kit.TextID = "argus.host.reachable"
	textHostUnreachable       kit.TextID = "argus.host.unreachable"
	textHostIncompatible      kit.TextID = "argus.host.incompatible"
	textHostChecking          kit.TextID = "argus.host.checking"
	textHostAddress           kit.TextID = "argus.host.address"
	textHostProblem           kit.TextID = "argus.host.problem"
	textHostAddTitle          kit.TextID = "argus.host.add.title"
	textHostAddQuestion       kit.TextID = "argus.host.add.question"
	textHostAddUsage          kit.TextID = "argus.host.add.usage"
	textHostRemoveTitle       kit.TextID = "argus.host.remove.title"
	textHostRemoveQuestion    kit.TextID = "argus.host.remove.question"
	textHostRemoveConsequence kit.TextID = "argus.host.remove.consequence"
	textHostStartQuestion     kit.TextID = "argus.host.start.question"
	textHostStartUsage        kit.TextID = "argus.host.start.usage"
	textStartOnHost           kit.TextID = "argus.host.startonhost"
	textTestsSource           kit.TextID = "argus.tests.source"
)

// hostsTexts are the texts of the hosts in one language.
func hostsTexts(lang i18n.Lang) map[kit.TextID]string {
	texts := hostListTexts(lang)
	maps.Copy(texts, hostDialogTexts(lang))
	maps.Copy(texts, serviceTexts(lang))
	return texts
}

// hostListTexts are the labels of the area Hosts and of the source in the area Tests.
func hostListTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textAreaHosts:        "Hosts",
			textEmptyHosts:       "Noch keine Hosts. Mit {new} trägst du einen ein.",
			textEmptyHostRuns:    "Auf diesem Host läuft und wartet kein Test.\nStarte einen mit {test.start}.",
			textHintUse:          "Host verwenden",
			textHintAddHost:      "Host eintragen",
			textHintRemoveHost:   "Host entfernen",
			textColAddress:       "Adresse",
			textColVersion:       "Version",
			textColRunning:       "Laufend",
			textColWaiting:       "Wartend",
			textHostLocal:        "Lokal",
			textHostThis:         "dieser Rechner",
			textHostReachable:    "erreichbar",
			textHostUnreachable:  "nicht erreichbar",
			textHostIncompatible: "Protokoll passt nicht",
			textHostChecking:     "wird geprüft",
			textHostAddress:      "Adresse:  %s",
			textHostProblem:      "Problem:  %s",
			textTestsSource:      "Quelle:   %s",
		}
	}
	return map[kit.TextID]string{
		textAreaHosts:        "Hosts",
		textEmptyHosts:       "No hosts yet. Press {new} to add one.",
		textEmptyHostRuns:    "No test is running or waiting on this host.\nStart one with {test.start}.",
		textHintUse:          "use host",
		textHintAddHost:      "add host",
		textHintRemoveHost:   "remove host",
		textColAddress:       "Address",
		textColVersion:       "Version",
		textColRunning:       "Running",
		textColWaiting:       "Waiting",
		textHostLocal:        "Local",
		textHostThis:         "this device",
		textHostReachable:    "reachable",
		textHostUnreachable:  "not reachable",
		textHostIncompatible: "incompatible",
		textHostChecking:     "checking",
		textHostAddress:      "Address:  %s",
		textHostProblem:      "Problem:  %s",
		textTestsSource:      "Source:   %s",
	}
}

// hostDialogTexts are the texts of the dialogs of the hosts.
func hostDialogTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textHostAddTitle:          "Host eintragen",
			textHostAddQuestion:       "Name und Adresse, etwa: build1 127.0.0.1:7777 oder build1 /pfad/zum/socket",
			textHostAddUsage:          "Gib Name und Adresse an, etwa: build1 127.0.0.1:7777",
			textHostRemoveTitle:       "Host entfernen",
			textHostRemoveQuestion:    "Den Host \"%s\" entfernen?",
			textHostRemoveConsequence: "Nur der Eintrag verschwindet. Tests auf dem Host laufen weiter.",
			textHostStartQuestion:     "Projekt und Rezept auf %s, etwa: shop check",
			textHostStartUsage:        "Gib Projekt und Rezept an, etwa: shop check",
			textStartOnHost:           "Projekte liegen auf diesem Rechner. Starte Tests eines Hosts im Bereich Tests.",
		}
	}
	return map[kit.TextID]string{
		textHostAddTitle:          "Add a host",
		textHostAddQuestion:       "Name and address, such as: build1 127.0.0.1:7777 or build1 /path/to/socket",
		textHostAddUsage:          "Give the name and the address, such as: build1 127.0.0.1:7777",
		textHostRemoveTitle:       "Remove a host",
		textHostRemoveQuestion:    "Remove the host \"%s\"?",
		textHostRemoveConsequence: "Only the entry goes. Tests on the host go on.",
		textHostStartQuestion:     "Project and recipe on %s, such as: shop check",
		textHostStartUsage:        "Give the project and the recipe, such as: shop check",
		textStartOnHost:           "Projects are on this device. Start tests of a host in the area Tests.",
	}
}

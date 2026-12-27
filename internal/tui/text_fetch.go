package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the files of a run on a host and of their fetch.
const (
	textKeyFetch            kit.TextID = "argus.key.fetch"
	textExplainFetch        kit.TextID = "argus.explain.fetch"
	textHostFilesOpen       kit.TextID = "argus.hostfiles.open"
	textHostFilesFetched    kit.TextID = "argus.hostfiles.fetched"
	textHostFilesPartly     kit.TextID = "argus.hostfiles.partly"
	textHostFilesFetching   kit.TextID = "argus.hostfiles.fetching"
	textHostFilesGone       kit.TextID = "argus.hostfiles.gone"
	textHostFilesRemoved    kit.TextID = "argus.hostfiles.removed"
	textHostFilesAllRemoved kit.TextID = "argus.hostfiles.allremoved"
	textFetchStarted        kit.TextID = "argus.fetch.started"
	textFetchDone           kit.TextID = "argus.fetch.done"
	textFetchOmitted        kit.TextID = "argus.fetch.omitted"
	textFetchHostRemoved    kit.TextID = "argus.fetch.hostremoved"
	textFetchGone           kit.TextID = "argus.fetch.gone"
	textOmitTooLarge        kit.TextID = "argus.omit.toolarge"
	textOmitUnsafeName      kit.TextID = "argus.omit.unsafename"
	textOmitCollision       kit.TextID = "argus.omit.collision"
	textOmitTooMany         kit.TextID = "argus.omit.toomany"
	textOmitUnreadable      kit.TextID = "argus.omit.unreadable"
	textFetchBusy           kit.TextID = "argus.fetch.busy"
	textFetchOtherHost      kit.TextID = "argus.fetch.otherhost"
	textFetchOldHost        kit.TextID = "argus.fetch.oldhost"
	textFetchUnreachable    kit.TextID = "argus.fetch.unreachable"
	textFetchNoHost         kit.TextID = "argus.fetch.nohost"
	textFetchOpen           kit.TextID = "argus.fetch.open"
	textFetchFailed         kit.TextID = "argus.fetch.failed"
)

// fetchTexts are these texts in one language.
func fetchTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textKeyFetch:            "Dateien holen",
			textExplainFetch:        "Holt die Dateien des markierten Laufs vom Host auf dieses Gerät.",
			textHostFilesOpen:       "Am Host:  %d Dateien, %s, noch nicht geholt",
			textHostFilesFetched:    "Am Host:  %d Dateien, %s, geholt",
			textHostFilesPartly:     "Am Host:  %d Dateien, %s, geholt, %d weggelassen",
			textHostFilesFetching:   "Am Host:  %d Dateien, %s, werden geholt …",
			textHostFilesGone:       "Am Host:  die Dateien sind dort nicht mehr vorhanden",
			textHostFilesRemoved:    "          dort über der Höchstgröße entfernt: %d Dateien (%s)",
			textHostFilesAllRemoved: "Am Host:  über der Höchstgröße entfernt: %d Dateien (%s)",
			textFetchStarted:        "Dateien werden vom Host %s geholt.",
			textFetchDone:           "Dateien von %s: %d geholt (%s), %d schon vorhanden.",
			textFetchOmitted:        "Weggelassen: %d Dateien (%s), %s.",
			textFetchHostRemoved:    "Der Host hatte %d Dateien über seiner Höchstgröße entfernt.",
			textFetchGone:           "Der Host %s hat die Dateien nicht mehr.",
			textOmitTooLarge:        "weil sie nicht in die Höchstgröße von %s je Lauf dieses Geräts passen",
			textOmitUnsafeName:      "weil ihr Name nicht auf jedem System sicher geschrieben werden kann",
			textOmitCollision:       "weil ihr Name auf manchen Systemen einem anderen gleicht",
			textOmitTooMany:         "weil es mehr Dateien sind, als von einem Lauf genommen werden",
			textOmitUnreadable:      "weil der Host ihren Namen nicht senden kann",
			textFetchBusy:           "Ein anderer qargus-Prozess holt gerade die Dateien dieses Laufs. Versuche es danach erneut.",
			textFetchOtherHost:      "Am Host %s antwortet ein anderer qargus-Dienst als der des Laufs.",
			textFetchOldHost:        "qargus auf dem Host %s ist zu alt, um Dateien zu senden. Aktualisiere es dort mit qargus update und starte den Dienst neu.",
			textFetchUnreachable:    "Der Host %s ist nicht erreichbar. Versuche es erneut, sobald er antwortet.",
			textFetchNoHost:         "Der Host %s ist nicht mehr eingetragen. Trage ihn unter Hosts ein.",
			textFetchOpen:           "Der Lauf ist noch nicht beendet, es gibt noch keine Dateien zu holen.",
			textFetchFailed:         "Die Dateien wurden nicht vollständig geholt, ein erneutes Holen setzt fort: %s",
		}
	}
	return map[kit.TextID]string{
		textKeyFetch:            "fetch files",
		textExplainFetch:        "Fetches the files of the marked run from its host to this device.",
		textHostFilesOpen:       "On host:  %d files, %s, not fetched yet",
		textHostFilesFetched:    "On host:  %d files, %s, fetched",
		textHostFilesPartly:     "On host:  %d files, %s, fetched, %d left out",
		textHostFilesFetching:   "On host:  %d files, %s, being fetched …",
		textHostFilesGone:       "On host:  the files are not there any more",
		textHostFilesRemoved:    "          removed there above the size limit: %d files (%s)",
		textHostFilesAllRemoved: "On host:  removed above the size limit: %d files (%s)",
		textFetchStarted:        "Fetching the files from the host %s.",
		textFetchDone:           "Files of %s: %d fetched (%s), %d here already.",
		textFetchOmitted:        "Left out: %d files (%s), %s.",
		textFetchHostRemoved:    "The host had removed %d files above its size limit.",
		textFetchGone:           "The host %s no longer has the files.",
		textOmitTooLarge:        "not fitting within the limit of %s per run on this device",
		textOmitUnsafeName:      "a name that cannot be written safely on every system",
		textOmitCollision:       "a name that is the same as another on some system",
		textOmitTooMany:         "more files than are taken from one run",
		textOmitUnreadable:      "a name the host cannot send",
		textFetchBusy:           "Another qargus process is fetching the files of this run. Try again afterwards.",
		textFetchOtherHost:      "Another qargus service than the one of the run answers at the host %s.",
		textFetchOldHost:        "qargus on the host %s is too old to send files. Update it there with qargus update and restart the service.",
		textFetchUnreachable:    "The host %s cannot be reached. Try again once it answers.",
		textFetchNoHost:         "The host %s is not registered any more. Add it in Hosts.",
		textFetchOpen:           "The run has not ended yet, so there are no files to fetch.",
		textFetchFailed:         "The files were not all fetched, fetching again goes on: %s",
	}
}

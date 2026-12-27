package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the runs started on hosts.
const (
	textOnHost            kit.TextID = "argus.host.on"
	textTestHost          kit.TextID = "argus.test.host"
	textHostGone          kit.TextID = "argus.host.gone"
	textNotKept           kit.TextID = "argus.host.notkept"
	textStatePending      kit.TextID = "argus.state.pending"
	textReasonUnknownHost kit.TextID = "argus.reason.unknownonhost"
)

// hostedTexts are the texts of the runs started on hosts in one language.
func hostedTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textOnHost:            "auf %s",
			textTestHost:          "Host:     %s",
			textHostGone:          "Der Host %s ist nicht mehr eingetragen. Trage ihn unter Hosts ein, um den Test dort erneut zu starten.",
			textNotKept:           "Der Lauf steht nicht vollständig im Verlauf dieses Geräts: %s",
			textStatePending:      "ausstehend",
			textReasonUnknownHost: "der Host kennt den Lauf nicht mehr",
		}
	}
	return map[kit.TextID]string{
		textOnHost:            "on %s",
		textTestHost:          "Host:     %s",
		textHostGone:          "The host %s is not registered any more. Add it in Hosts to start the test there again.",
		textNotKept:           "The history of this device does not hold the whole run: %s",
		textStatePending:      "pending",
		textReasonUnknownHost: "the host no longer knows the run",
	}
}

package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the Git accesses: the tab of the Settings, the field of a project and the rows of the overview.
const (
	textTabAccess             kit.TextID = "argus.access.tab"
	textColServer             kit.TextID = "argus.access.col.server"
	textColAppliesTo          kit.TextID = "argus.access.col.appliesto"
	textColExpires            kit.TextID = "argus.access.col.expires"
	textEmptyAccess           kit.TextID = "argus.access.empty"
	textAccessWholeServer     kit.TextID = "argus.access.wholeserver"
	textAccessExpired         kit.TextID = "argus.access.expired"
	textAccessExpiresToday    kit.TextID = "argus.access.expirestoday"
	textAccessExpiresTomorrow kit.TextID = "argus.access.expirestomorrow"
	textAccessExpiresIn       kit.TextID = "argus.access.expiresin"
	textDashAccess            kit.TextID = "argus.access.dash"
	textDetailAccessID        kit.TextID = "argus.access.detail.id"
	textDetailAccessComment   kit.TextID = "argus.access.detail.comment"
	textDetailAccessHelper    kit.TextID = "argus.access.detail.helper"
	textDetailAccessAddress   kit.TextID = "argus.access.detail.address"
	textDetailAccessUser      kit.TextID = "argus.access.detail.user"

	textAccessRemoveTitle    kit.TextID = "argus.access.remove.title"
	textAccessRemoveQuestion kit.TextID = "argus.access.remove.question"
	textAccessRemoveUnused   kit.TextID = "argus.access.remove.unused"
	textAccessRemoveUsed     kit.TextID = "argus.access.remove.used"
	textAccessRemoved        kit.TextID = "argus.access.removed"
	textAccessSaved          kit.TextID = "argus.access.saved"
	textAccessNewLead        kit.TextID = "argus.access.form.new"
	textAccessEditLead       kit.TextID = "argus.access.form.edit"
	textFieldAccessID        kit.TextID = "argus.access.field.id"
	textFieldAccessName      kit.TextID = "argus.access.field.name"
	textHintAccessName       kit.TextID = "argus.access.field.namehint"
	textFieldAccessComment   kit.TextID = "argus.access.field.comment"
	textHintAccessComment    kit.TextID = "argus.access.field.commenthint"
	textFieldAccessServer    kit.TextID = "argus.access.field.server"
	textHintAccessServer     kit.TextID = "argus.access.field.serverhint"
	textFieldAccessPaths     kit.TextID = "argus.access.field.paths"
	textHintAccessPaths      kit.TextID = "argus.access.field.pathshint"
	textFieldAccessHelper    kit.TextID = "argus.access.field.helper"
	textHintAccessHelper     kit.TextID = "argus.access.field.helperhint"
	textFieldAccessAddress   kit.TextID = "argus.access.field.address"
	textHintAccessAddress    kit.TextID = "argus.access.field.addresshint"
	textFieldAccessUser      kit.TextID = "argus.access.field.user"
	textHintAccessUser       kit.TextID = "argus.access.field.userhint"
	textFieldAccessExpires   kit.TextID = "argus.access.field.expires"
	textHintAccessExpires    kit.TextID = "argus.access.field.expireshint"

	textHintAddAccess       kit.TextID = "argus.access.hint.add"
	textHintRemoveAccess    kit.TextID = "argus.access.hint.remove"
	textHintChangeAccess    kit.TextID = "argus.access.hint.change"
	textKeyCheckAccess      kit.TextID = "argus.access.hint.check"
	textExplainAddAccess    kit.TextID = "argus.access.explain.add"
	textExplainRemoveAccess kit.TextID = "argus.access.explain.remove"
	textExplainChangeAccess kit.TextID = "argus.access.explain.change"
	textExplainCheckAccess  kit.TextID = "argus.access.explain.check"
	textExplainCheckProject kit.TextID = "argus.access.explain.checkproject"

	textAccessChecking    kit.TextID = "argus.access.check.running"
	textAccessChecked     kit.TextID = "argus.access.check.done"
	textAccessNoProject   kit.TextID = "argus.access.check.noproject"
	textAccessReached     kit.TextID = "argus.access.check.reached"
	textAccessReachedUsed kit.TextID = "argus.access.check.used"
	textAccessNotReached  kit.TextID = "argus.access.check.failed"

	textFieldAccess         kit.TextID = "argus.access.project.field"
	textHintAccess          kit.TextID = "argus.access.project.hint"
	textFieldAccessNow      kit.TextID = "argus.access.project.now"
	textFieldAccessReach    kit.TextID = "argus.access.project.reach"
	textAccessAuto          kit.TextID = "argus.access.project.auto"
	textAccessChoiceReaches kit.TextID = "argus.access.project.choicereaches"
	textAccessChoiceFails   kit.TextID = "argus.access.project.choicefails"
	textAccessAssigned      kit.TextID = "argus.access.project.assigned"
	textAccessMatchesServer kit.TextID = "argus.access.project.matchesserver"
	textAccessMatchesPath   kit.TextID = "argus.access.project.matchespath"
	textAccessNobody        kit.TextID = "argus.access.project.nobody"
	textAccessNoServer      kit.TextID = "argus.access.project.noserver"
	textAccessNoMatch       kit.TextID = "argus.access.project.nomatch"
	textAccessAmbiguous     kit.TextID = "argus.access.project.ambiguous"
	textAccessMissing       kit.TextID = "argus.access.project.missing"
	textAccessRemoteless    kit.TextID = "argus.access.project.remoteless"
	textAccessElsewhere     kit.TextID = "argus.access.project.elsewhere"
	textAccessNoneOnServer  kit.TextID = "argus.access.project.noneonserver"
	textAccessNoneReaches   kit.TextID = "argus.access.project.nonereaches"
)

// accessTexts are the texts of the Git accesses in one language.
func accessTexts(lang i18n.Lang) map[kit.TextID]string {
	texts := accessListTexts(lang)
	maps.Copy(texts, accessFormTexts(lang))
	maps.Copy(texts, accessActionTexts(lang))
	maps.Copy(texts, accessProjectTexts(lang))
	return texts
}

func accessListTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textTabAccess:             "Git-Zugänge",
			textColServer:             "Server",
			textColAppliesTo:          "Gilt für",
			textColExpires:            "Ablauf",
			textEmptyAccess:           "Noch keine Git-Zugänge. Mit {new} legst du einen an.",
			textAccessWholeServer:     "ganzer Server",
			textAccessExpired:         "abgelaufen",
			textAccessExpiresToday:    "läuft heute ab",
			textAccessExpiresTomorrow: "läuft morgen ab",
			textAccessExpiresIn:       "läuft in %d Tagen ab",
			textDashAccess:            "Git-Zugänge",
			textDetailAccessID:        "ID:  %s",
			textDetailAccessComment:   "Kommentar:  %s",
			textDetailAccessHelper:    "Credential Helper:  %s",
			textDetailAccessAddress:   "HTTPS-Adresse:  %s",
			textDetailAccessUser:      "Benutzername:  %s",
			textAccessRemoveTitle:     "Git-Zugang entfernen",
			textAccessRemoveQuestion:  "Git-Zugang %s entfernen?",
			textAccessRemoveUnused:    "Kein Projekt nutzt ihn. Das Token im Credential Helper bleibt.",
			textAccessRemoveUsed:      "Diese Projekte nutzen ihn: %s. Das Token im Credential Helper bleibt.",
			textAccessRemoved:         "Git-Zugang %s entfernt.",
			textAccessSaved:           "Git-Zugang %s gespeichert.",
		}
	}
	return map[kit.TextID]string{
		textTabAccess:             "Git accesses",
		textColServer:             "Server",
		textColAppliesTo:          "Applies to",
		textColExpires:            "Expires",
		textEmptyAccess:           "No Git accesses yet. Press {new} to add one.",
		textAccessWholeServer:     "whole server",
		textAccessExpired:         "expired",
		textAccessExpiresToday:    "expires today",
		textAccessExpiresTomorrow: "expires tomorrow",
		textAccessExpiresIn:       "expires in %d days",
		textDashAccess:            "Git accesses",
		textDetailAccessID:        "ID:  %s",
		textDetailAccessComment:   "Comment:  %s",
		textDetailAccessHelper:    "Credential helper:  %s",
		textDetailAccessAddress:   "HTTPS address:  %s",
		textDetailAccessUser:      "User name:  %s",
		textAccessRemoveTitle:     "Remove Git access",
		textAccessRemoveQuestion:  "Remove the Git access %s?",
		textAccessRemoveUnused:    "No project uses it. The token in your credential helper stays.",
		textAccessRemoveUsed:      "These projects use it: %s. The token in your credential helper stays.",
		textAccessRemoved:         "Git access %s removed.",
		textAccessSaved:           "Git access %s saved.",
	}
}

func accessFormTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textAccessNewLead:      "Neuer Git-Zugang. qargus speichert kein Token, der Credential Helper liefert es.",
			textAccessEditLead:     "Git-Zugang ändern. ID und Zuordnungen bleiben.",
			textFieldAccessID:      "ID",
			textFieldAccessName:    "Name",
			textHintAccessName:     "Eindeutiger Name, etwa work.",
			textFieldAccessComment: "Kommentar",
			textHintAccessComment:  "Wofür der Zugang da ist.",
			textFieldAccessServer:  "Server",
			textHintAccessServer:   "Hostname wie in den Remotes, etwa git.example.com.",
			textFieldAccessPaths:   "Gilt für",
			textHintAccessPaths:    "Eigentümer oder Repositorys durch Kommas, etwa acme. Leer heißt ganzer Server.",
			textFieldAccessHelper:  "Credential Helper",
			textHintAccessHelper:   "Wie credential.helper von Git, etwa manager.",
			textFieldAccessAddress: "HTTPS-Adresse",
			textHintAccessAddress:  "Nur bei anderem Host oder Port: https://host:port.",
			textFieldAccessUser:    "Benutzername",
			textHintAccessUser:     "Nach ihm fragt Git den Helper. Leer lässt ihn wählen.",
			textFieldAccessExpires: "Ablaufdatum",
			textHintAccessExpires:  "Tag, an dem das Token abläuft, als JJJJ-MM-TT.",
		}
	}
	return map[kit.TextID]string{
		textAccessNewLead:      "New Git access. qargus stores no token, the credential helper gives it.",
		textAccessEditLead:     "Change the Git access. Its ID and assignments stay.",
		textFieldAccessID:      "ID",
		textFieldAccessName:    "Name",
		textHintAccessName:     "Unique name, such as work.",
		textFieldAccessComment: "Comment",
		textHintAccessComment:  "What the access is for.",
		textFieldAccessServer:  "Server",
		textHintAccessServer:   "Host name as the remotes have it, such as git.example.com.",
		textFieldAccessPaths:   "Applies to",
		textHintAccessPaths:    "Owners or repositories separated by commas, such as acme. Empty means the whole server.",
		textFieldAccessHelper:  "Credential helper",
		textHintAccessHelper:   "As credential.helper of Git takes it, such as manager.",
		textFieldAccessAddress: "HTTPS address",
		textHintAccessAddress:  "Only for another host or port: https://host:port.",
		textFieldAccessUser:    "User name",
		textHintAccessUser:     "Git asks the helper for it. Empty leaves the choice to the helper.",
		textFieldAccessExpires: "Expires",
		textHintAccessExpires:  "Day the token expires, as YYYY-MM-DD.",
	}
}

func accessActionTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textHintAddAccess:       "Zugang anlegen",
			textHintRemoveAccess:    "Zugang entfernen",
			textHintChangeAccess:    "ändern",
			textKeyCheckAccess:      "prüfen",
			textExplainAddAccess:    "Legt einen neuen Git-Zugang an.",
			textExplainRemoveAccess: "Entfernt den markierten Git-Zugang nach einer Rückfrage.",
			textExplainChangeAccess: "Öffnet den markierten Git-Zugang zum Ändern.",
			textExplainCheckAccess:  "Fragt mit dem markierten Zugang die Projekte auf seinem Server ab.",
			textExplainCheckProject: "Prüft, welche Git-Zugänge dieses Servers das Projekt erreichen.",
			textAccessChecking:      "Wird geprüft …",
			textAccessChecked:       "Prüfung fertig: %d von %d erreicht.",
			textAccessNoProject:     "Kein Projekt liegt auf diesem Server.",
			textAccessReached:       "erreicht %s",
			textAccessReachedUsed:   "erreicht %s (genutzt)",
			textAccessNotReached:    "erreicht %s nicht: %s",
		}
	}
	return map[kit.TextID]string{
		textHintAddAccess:       "add access",
		textHintRemoveAccess:    "remove access",
		textHintChangeAccess:    "change",
		textKeyCheckAccess:      "check",
		textExplainAddAccess:    "Adds a new Git access.",
		textExplainRemoveAccess: "Removes the marked Git access after asking.",
		textExplainChangeAccess: "Opens the marked Git access to change it.",
		textExplainCheckAccess:  "Asks for the projects on its server with the marked access.",
		textExplainCheckProject: "Tries which Git accesses of this server reach the project.",
		textAccessChecking:      "Checking …",
		textAccessChecked:       "Check done: %d of %d reached.",
		textAccessNoProject:     "No project is on this server.",
		textAccessReached:       "reaches %s",
		textAccessReachedUsed:   "reaches %s (in use)",
		textAccessNotReached:    "does not reach %s: %s",
	}
}

func accessProjectTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textFieldAccess:         "Git-Zugang",
			textHintAccess:          "Von selbst wählt nach Server und Pfad den genauesten Zugang.",
			textFieldAccessNow:      "Gilt jetzt",
			textFieldAccessReach:    "Erreichen es",
			textAccessAuto:          "von selbst",
			textAccessChoiceReaches: "%s (erreicht es)",
			textAccessChoiceFails:   "%s (erreicht es nicht)",
			textAccessAssigned:      "%s, dem Projekt zugeordnet",
			textAccessMatchesServer: "%s, passt zum Server %s",
			textAccessMatchesPath:   "%s, passt zu %s auf %s",
			textAccessNobody:        "keiner, siehe Warnung",
			textAccessNoServer:      "keiner: Das Remote liegt auf keinem Server mit SSH oder HTTPS",
			textAccessNoMatch:       "keiner: Keiner gilt für %s",
			textAccessAmbiguous:     "Diese Zugänge passen gleich gut: %s. Ordne einen zu oder grenze ihre Pfade ein.",
			textAccessMissing:       "Der zugeordnete Zugang ist entfernt. Ordne einen anderen zu oder löse die Zuordnung.",
			textAccessRemoteless:    "%s kann nicht gelten: Das Remote liegt auf keinem Server mit SSH oder HTTPS. Löse die Zuordnung.",
			textAccessElsewhere:     "%s gilt nur für %s, das Remote liegt aber auf %s. Ordne einen Zugang dieses Servers zu oder löse die Zuordnung.",
			textAccessNoneOnServer:  "Kein Zugang gilt für den Server des Remotes.",
			textAccessNoneReaches:   "keiner, Gründe in den Meldungen",
		}
	}
	return map[kit.TextID]string{
		textFieldAccess:         "Git access",
		textHintAccess:          "On its own picks the most exact access by server and path.",
		textFieldAccessNow:      "Applies now",
		textFieldAccessReach:    "Reach it",
		textAccessAuto:          "on its own",
		textAccessChoiceReaches: "%s (reaches it)",
		textAccessChoiceFails:   "%s (does not reach it)",
		textAccessAssigned:      "%s, assigned to the project",
		textAccessMatchesServer: "%s, matches the server %s",
		textAccessMatchesPath:   "%s, matches %s on %s",
		textAccessNobody:        "none, see the warning",
		textAccessNoServer:      "none: the remote is on no server reached by SSH or HTTPS",
		textAccessNoMatch:       "none: no access is for %s",
		textAccessAmbiguous:     "These accesses match equally well: %s. Assign one or narrow their paths.",
		textAccessMissing:       "The assigned access no longer exists. Assign another one or take the assignment off.",
		textAccessRemoteless:    "%s cannot apply: the remote is on no server reached by SSH or HTTPS. Take the assignment off.",
		textAccessElsewhere:     "%s is for %s only, but the remote is on %s. Assign an access of that server or take the assignment off.",
		textAccessNoneOnServer:  "No access is for the server of the remote.",
		textAccessNoneReaches:   "none, the messages say why",
	}
}

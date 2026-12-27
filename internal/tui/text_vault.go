package tui

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the vault for test values.
const (
	textTabVault             kit.TextID = "argus.tab.vault"
	textColDetails           kit.TextID = "argus.col.details"
	textHeaderVault          kit.TextID = "argus.header.vault"
	textVaultEntries         kit.TextID = "argus.vault.entries"
	textVaultNoEntries       kit.TextID = "argus.vault.noentries"
	textVaultReading         kit.TextID = "argus.vault.reading"
	textVaultAbsent          kit.TextID = "argus.vault.absent"
	textVaultStatus          kit.TextID = "argus.vault.status"
	textVaultLocked          kit.TextID = "argus.vault.locked"
	textVaultUnlocked        kit.TextID = "argus.vault.unlocked"
	textVaultUnlockedKept    kit.TextID = "argus.vault.unlockedkept"
	textVaultUnlockedUntil   kit.TextID = "argus.vault.unlockeduntil"
	textVaultLockAfter       kit.TextID = "argus.vault.lockafter"
	textVaultKeep            kit.TextID = "argus.vault.keep"
	textVaultYes             kit.TextID = "argus.vault.yes"
	textVaultNo              kit.TextID = "argus.vault.no"
	textVaultProblem         kit.TextID = "argus.vault.problem"
	textVaultAllProjects     kit.TextID = "argus.vault.allprojects"
	textVaultSelected        kit.TextID = "argus.vault.selected"
	textVaultRemovedProject  kit.TextID = "argus.vault.removedproject"
	textVaultDetailVariable  kit.TextID = "argus.vault.detail.variable"
	textVaultDetailProjects  kit.TextID = "argus.vault.detail.projects"
	textVaultDetailComment   kit.TextID = "argus.vault.detail.comment"
	textCmdVaultAdd          kit.TextID = "argus.cmd.vault.add"
	textCmdVaultEdit         kit.TextID = "argus.cmd.vault.edit"
	textCmdVaultReplace      kit.TextID = "argus.cmd.vault.replace"
	textCmdVaultRemove       kit.TextID = "argus.cmd.vault.remove"
	textCmdVaultUnlock       kit.TextID = "argus.cmd.vault.unlock"
	textCmdVaultLock         kit.TextID = "argus.cmd.vault.lock"
	textCmdVaultLockAfter    kit.TextID = "argus.cmd.vault.lockafter"
	textCmdVaultKeepOn       kit.TextID = "argus.cmd.vault.keepon"
	textCmdVaultKeepOff      kit.TextID = "argus.cmd.vault.keepoff"
	textCmdVaultPassphrase   kit.TextID = "argus.cmd.vault.passphrase"
	textCmdVaultReset        kit.TextID = "argus.cmd.vault.reset"
	textCmdVaultRecovery     kit.TextID = "argus.cmd.vault.recovery"
	textCmdVaultDelete       kit.TextID = "argus.cmd.vault.delete"
	textCmdVaultDesc         kit.TextID = "argus.cmd.vault.desc"
	textVaultCreateTitle     kit.TextID = "argus.vault.create.title"
	textVaultCreateLead      kit.TextID = "argus.vault.create.lead"
	textVaultSecretsLead     kit.TextID = "argus.vault.secrets.lead"
	textVaultResetLead       kit.TextID = "argus.vault.reset.lead"
	textVaultRecoveryLead    kit.TextID = "argus.vault.recovery.lead"
	textVaultRemoveLead      kit.TextID = "argus.vault.remove.lead"
	textVaultRemoveAsk       kit.TextID = "argus.vault.remove.ask"
	textVaultKeepOffLead     kit.TextID = "argus.vault.keepoff.lead"
	textVaultDeleteLead      kit.TextID = "argus.vault.delete.lead"
	textVaultTestOnly        kit.TextID = "argus.vault.testonly"
	textVaultKeepNotice      kit.TextID = "argus.vault.keepnotice"
	textFieldValue           kit.TextID = "argus.field.value"
	textHintValue            kit.TextID = "argus.fieldhint.value"
	textFieldPassphrase      kit.TextID = "argus.field.passphrase"
	textFieldNewPassphrase   kit.TextID = "argus.field.newpassphrase"
	textFieldAgain           kit.TextID = "argus.field.again"
	textFieldRecovery        kit.TextID = "argus.field.recovery"
	textFieldName            kit.TextID = "argus.field.entryname"
	textHintName             kit.TextID = "argus.fieldhint.entryname"
	textFieldVariable        kit.TextID = "argus.field.variable"
	textHintVariable         kit.TextID = "argus.fieldhint.variable"
	textFieldComment         kit.TextID = "argus.field.comment"
	textHintComment          kit.TextID = "argus.fieldhint.comment"
	textFieldFor             kit.TextID = "argus.field.for"
	textHintFor              kit.TextID = "argus.fieldhint.for"
	textFieldProjects        kit.TextID = "argus.field.projects"
	textHintProjects         kit.TextID = "argus.fieldhint.projects"
	textFieldReplace         kit.TextID = "argus.field.replace"
	textHintReplace          kit.TextID = "argus.fieldhint.replace"
	textHintKeep             kit.TextID = "argus.fieldhint.keep"
	textHintLockAfter        kit.TextID = "argus.fieldhint.lockafter"
	textAnswerConfirm        kit.TextID = "argus.answer.confirm"
	textAnswerLock           kit.TextID = "argus.answer.lock"
	textAnswerNoted          kit.TextID = "argus.answer.noted"
	textVaultRecoveryTitle   kit.TextID = "argus.vault.recoverykey.title"
	textVaultRecoveryHead    kit.TextID = "argus.vault.recoverykey.head"
	textVaultRecoveryHint    kit.TextID = "argus.vault.recoverykey.hint"
	textVaultLockAsk         kit.TextID = "argus.vault.lock.ask"
	textVaultLockCons        kit.TextID = "argus.vault.lock.cons"
	textVaultLockKeptCons    kit.TextID = "argus.vault.lock.keptcons"
	textVaultWorking         kit.TextID = "argus.vault.working"
	textVaultWrongPassphrase kit.TextID = "argus.vault.wrongpass"
	textVaultWrongRecovery   kit.TextID = "argus.vault.wrongrecovery"
	textVaultEmptyPassphrase kit.TextID = "argus.vault.emptypass"
	textVaultMismatch        kit.TextID = "argus.vault.mismatch"
	textVaultConflict        kit.TextID = "argus.vault.conflict"
	textVaultConflictAll     kit.TextID = "argus.vault.conflictall"
	textVaultNotOpen         kit.TextID = "argus.vault.notopen"
	textVaultDoneCreate      kit.TextID = "argus.vault.done.create"
	textVaultDoneAdd         kit.TextID = "argus.vault.done.add"
	textVaultDoneEdit        kit.TextID = "argus.vault.done.edit"
	textVaultDoneReplace     kit.TextID = "argus.vault.done.replace"
	textVaultDoneRemove      kit.TextID = "argus.vault.done.remove"
	textVaultDoneUnlock      kit.TextID = "argus.vault.done.unlock"
	textVaultDoneLock        kit.TextID = "argus.vault.done.lock"
	textVaultDoneLockAfter   kit.TextID = "argus.vault.done.lockafter"
	textVaultDoneKeepOn      kit.TextID = "argus.vault.done.keepon"
	textVaultDoneKeepOff     kit.TextID = "argus.vault.done.keepoff"
	textVaultDonePassphrase  kit.TextID = "argus.vault.done.passphrase"
	textVaultDoneRecovery    kit.TextID = "argus.vault.done.recovery"
	textVaultDoneDelete      kit.TextID = "argus.vault.done.delete"
	textVaultNone            kit.TextID = "argus.vault.none"
	textVaultIsUnlocked      kit.TextID = "argus.vault.isunlocked"
	textVaultIsLocked        kit.TextID = "argus.vault.islocked"
	textVaultIsKept          kit.TextID = "argus.vault.iskept"
	textVaultIsNotKept       kit.TextID = "argus.vault.isnotkept"
	textVaultMarkEntry       kit.TextID = "argus.vault.markentry"
	textHintAddValue         kit.TextID = "argus.hint.addvalue"
	textExplainAddValue      kit.TextID = "argus.explain.addvalue"
	textHintRemoveValue      kit.TextID = "argus.hint.removevalue"
	textExplainRemoveValue   kit.TextID = "argus.explain.removevalue"
	textExplainVaultRow      kit.TextID = "argus.explain.vaultrow"
	textUpdateVaultKept      kit.TextID = "argus.update.vault.kept"
	textUpdateVaultReopens   kit.TextID = "argus.update.vault.reopens"
	textUpdateVaultLocked    kit.TextID = "argus.update.vault.locked"
	textUpdateVaultFailed    kit.TextID = "argus.update.vault.failed"
)

// vaultTexts are the texts of the vault in one language.
func vaultTexts(lang i18n.Lang) map[kit.TextID]string {
	out := map[kit.TextID]string{}
	for _, part := range []func(i18n.Lang) map[kit.TextID]string{vaultPageTexts, vaultCommandTexts, vaultFormTexts, vaultFieldTexts, vaultResultTexts, vaultDoneTexts, vaultReasonTexts} {
		maps.Copy(out, part(lang))
	}
	return out
}

func vaultPageTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textTabVault:            "Tresor",
			textColDetails:          "Angaben",
			textHeaderVault:         "Tresor gesperrt",
			textVaultEntries:        "Einträge",
			textVaultNoEntries:      "Keine Einträge. Mit {new} fügst du einen hinzu.",
			textVaultReading:        "Der Tresor wird gelesen…",
			textVaultAbsent:         "Es gibt noch keinen Tresor. Er bewahrt geheime Werte für Tests verschlüsselt auf diesem Gerät auf, etwa Testpasswörter und Testschlüssel. Mit {new} legst du den ersten Wert an und damit den Tresor.",
			textVaultStatus:         "Stand",
			textVaultLocked:         "gesperrt",
			textVaultUnlocked:       "entsperrt",
			textVaultUnlockedKept:   "entsperrt, bleibt entsperrt",
			textVaultUnlockedUntil:  "entsperrt, sperrt um %s",
			textVaultLockAfter:      "Sperrzeit",
			textVaultKeep:           "Bleibt entsperrt",
			textVaultYes:            "ja",
			textVaultNo:             "nein",
			textVaultProblem:        "Problem: %s",
			textVaultAllProjects:    "alle Projekte",
			textVaultSelected:       "ausgewählte Projekte",
			textVaultRemovedProject: "entferntes Projekt (%s)",
			textVaultDetailVariable: "Variable: %s",
			textVaultDetailProjects: "Projekte: %s",
			textVaultDetailComment:  "Kommentar: %s",
		}
	}
	return map[kit.TextID]string{
		textTabVault:            "Vault",
		textColDetails:          "Details",
		textHeaderVault:         "Vault locked",
		textVaultEntries:        "Entries",
		textVaultNoEntries:      "No entries. Press {new} to add one.",
		textVaultReading:        "Reading the vault…",
		textVaultAbsent:         "There is no vault yet. It keeps secret values for tests, such as test passwords and test keys, encrypted on this device. Press {new} to add the first value, which creates the vault.",
		textVaultStatus:         "State",
		textVaultLocked:         "locked",
		textVaultUnlocked:       "unlocked",
		textVaultUnlockedKept:   "unlocked, stays unlocked",
		textVaultUnlockedUntil:  "unlocked, locks at %s",
		textVaultLockAfter:      "Locks after",
		textVaultKeep:           "Stays unlocked",
		textVaultYes:            "yes",
		textVaultNo:             "no",
		textVaultProblem:        "Problem: %s",
		textVaultAllProjects:    "all projects",
		textVaultSelected:       "selected projects",
		textVaultRemovedProject: "removed project (%s)",
		textVaultDetailVariable: "Variable: %s",
		textVaultDetailProjects: "Projects: %s",
		textVaultDetailComment:  "Comment: %s",
	}
}

func vaultCommandTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textCmdVaultAdd:        "Testwert anlegen",
			textCmdVaultEdit:       "Testwert ändern",
			textCmdVaultReplace:    "Wert ersetzen",
			textCmdVaultRemove:     "Testwert löschen",
			textCmdVaultUnlock:     "Tresor entsperren",
			textCmdVaultLock:       "Tresor sperren",
			textCmdVaultLockAfter:  "Sperrzeit ändern",
			textCmdVaultKeepOn:     "Dauerhaft entsperren",
			textCmdVaultKeepOff:    "Dauerhaftes Entsperren beenden",
			textCmdVaultPassphrase: "Passphrase ändern",
			textCmdVaultReset:      "Passphrase zurücksetzen",
			textCmdVaultRecovery:   "Neuer Wiederherstellungsschlüssel",
			textCmdVaultDelete:     "Tresor löschen",
			textCmdVaultDesc:       "Den Tresor für Testwerte verwalten",
			textVaultCreateTitle:   "Tresor anlegen",
			textVaultCreateLead:    "Gib den Wert ein und wähle eine Passphrase für den Tresor.",
			textVaultSecretsLead:   "Die Eingabe wird nie angezeigt.",
			textVaultResetLead:     "Der Wiederherstellungsschlüssel setzt eine neue Passphrase. Die Werte bleiben.",
			textVaultRecoveryLead:  "Der bisherige Wiederherstellungsschlüssel gilt dann nicht mehr.",
			textVaultRemoveLead:    "Der Wert wird mit dem Eintrag gelöscht.",
			textVaultRemoveAsk:     "Den Eintrag %q und seinen Wert löschen?",
			textVaultKeepOffLead:   "Der Maschinenschlüssel wird entfernt und der Tresor gesperrt.",
			textVaultDeleteLead:    "Löscht den Tresor mit allen Werten. Das lässt sich nicht rückgängig machen.",
			textVaultTestOnly:      "Hier gehören nur Werte für Tests hinein, nie Werte aus Produktivsystemen.",
			textVaultKeepNotice:    "Dauerhaft entsperrt öffnet sich der Tresor mit einem Maschinenschlüssel in %s. Dieser Benutzer und die Administratoren des Geräts können ihn lesen. Ein Backup des ganzen Datenordners enthält Tresor und Schlüssel.",
		}
	}
	return map[kit.TextID]string{
		textCmdVaultAdd:        "Add test value",
		textCmdVaultEdit:       "Edit test value",
		textCmdVaultReplace:    "Replace value",
		textCmdVaultRemove:     "Delete test value",
		textCmdVaultUnlock:     "Unlock vault",
		textCmdVaultLock:       "Lock vault",
		textCmdVaultLockAfter:  "Set lock time",
		textCmdVaultKeepOn:     "Stay unlocked",
		textCmdVaultKeepOff:    "Stop staying unlocked",
		textCmdVaultPassphrase: "Change passphrase",
		textCmdVaultReset:      "Reset passphrase with recovery key",
		textCmdVaultRecovery:   "New recovery key",
		textCmdVaultDelete:     "Delete vault",
		textCmdVaultDesc:       "Manage the vault for test values",
		textVaultCreateTitle:   "Create vault",
		textVaultCreateLead:    "Enter the value and choose a passphrase for the vault.",
		textVaultSecretsLead:   "What you type is never shown.",
		textVaultResetLead:     "The recovery key sets a new passphrase. The values stay.",
		textVaultRecoveryLead:  "The old recovery key stops working.",
		textVaultRemoveLead:    "The value is deleted with the entry.",
		textVaultRemoveAsk:     "Delete the entry %q and its value?",
		textVaultKeepOffLead:   "The machine key is removed and the vault is locked.",
		textVaultDeleteLead:    "Deletes the vault with all values. This cannot be undone.",
		textVaultTestOnly:      "Only values for tests belong here, never values of production systems.",
		textVaultKeepNotice:    "Kept unlocked, the vault opens with a machine key in %s. This user and the administrators of this machine can read it. A backup of the whole data directory holds the vault and the key.",
	}
}

func vaultFormTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textFieldValue:         "Wert",
			textHintValue:          "Tippen oder einen mehrzeiligen Wert einfügen",
			textFieldPassphrase:    "Passphrase",
			textFieldNewPassphrase: "Neue Passphrase",
			textFieldAgain:         "Neue Passphrase wiederholen",
			textFieldRecovery:      "Wiederherstellungsschlüssel",
		}
	}
	return map[kit.TextID]string{
		textFieldValue:         "Value",
		textHintValue:          "Type it, or paste a value of several lines",
		textFieldPassphrase:    "Passphrase",
		textFieldNewPassphrase: "New passphrase",
		textFieldAgain:         "Repeat new passphrase",
		textFieldRecovery:      "Recovery key",
	}
}

func vaultFieldTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textFieldName:          "Name",
			textHintName:           "Eindeutiger Name des Eintrags",
			textFieldVariable:      "Variable",
			textHintVariable:       "Umgebungsvariable, die den Wert trägt",
			textFieldComment:       "Kommentar",
			textHintComment:        "Wofür der Wert ist",
			textFieldFor:           "Gilt für",
			textHintFor:            "Alle Projekte schließt spätere ein",
			textFieldProjects:      "Projekte",
			textHintProjects:       "Zählt bei ausgewählten Projekten",
			textFieldReplace:       "Wert ersetzen",
			textHintReplace:        "Der gespeicherte Wert wird nie angezeigt",
			textHintKeep:           "Auch nach einem Neustart offen, ohne Passphrase",
			textHintLockAfter:      "Eine Dauer wie 30m oder 12h",
			textAnswerConfirm:      "ok",
			textAnswerLock:         "sperren",
			textAnswerNoted:        "notiert",
			textVaultRecoveryTitle: "Wiederherstellungsschlüssel",
			textVaultRecoveryHead:  "Dein Wiederherstellungsschlüssel",
			textVaultRecoveryHint:  "Bewahre ihn sicher auf. Er setzt eine vergessene Passphrase zurück und wird nur jetzt angezeigt.",
			textVaultLockAsk:       "Den Tresor sperren?",
			textVaultLockCons:      "Zum Entsperren ist die Passphrase nötig.",
			textVaultLockKeptCons:  "Der Maschinenschlüssel wird entfernt. Er bleibt gesperrt, bis du ihn mit der Passphrase entsperrst.",
		}
	}
	return map[kit.TextID]string{
		textFieldName:          "Name",
		textHintName:           "Unique name of the entry",
		textFieldVariable:      "Variable",
		textHintVariable:       "Environment variable that carries the value",
		textFieldComment:       "Comment",
		textHintComment:        "What the value is for",
		textFieldFor:           "For",
		textHintFor:            "All projects includes those added later",
		textFieldProjects:      "Projects",
		textHintProjects:       "Counts when selected projects are chosen",
		textFieldReplace:       "Replace value",
		textHintReplace:        "The stored value is never shown",
		textHintKeep:           "Open also after a restart, without the passphrase",
		textHintLockAfter:      "A duration such as 30m or 12h",
		textAnswerConfirm:      "ok",
		textAnswerLock:         "lock",
		textAnswerNoted:        "noted",
		textVaultRecoveryTitle: "Recovery key",
		textVaultRecoveryHead:  "Your recovery key",
		textVaultRecoveryHint:  "Keep it somewhere safe. It resets a forgotten passphrase and is shown only now.",
		textVaultLockAsk:       "Lock the vault?",
		textVaultLockCons:      "Unlocking it takes the passphrase.",
		textVaultLockKeptCons:  "The machine key is removed. It stays locked until you unlock it with the passphrase.",
	}
}

func vaultResultTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textVaultWorking:         "Der Tresor wird bearbeitet…",
			textVaultWrongPassphrase: "Falsche Passphrase. Nichts wurde geändert.",
			textVaultWrongRecovery:   "Falscher Wiederherstellungsschlüssel. Nichts wurde geändert.",
			textVaultEmptyPassphrase: "Eine Passphrase darf nicht leer sein.",
			textVaultMismatch:        "Die beiden Passphrasen stimmen nicht überein.",
			textVaultConflict:        "Der Eintrag %q setzt %s schon für das Projekt %q.",
			textVaultConflictAll:     "Der Eintrag %q setzt %s schon für alle Projekte.",
			textVaultNotOpen:         "Die Änderung ist gespeichert, aber der Tresor ist nicht offen: %s",
		}
	}
	return map[kit.TextID]string{
		textVaultWorking:         "Working on the vault…",
		textVaultWrongPassphrase: "Wrong passphrase. Nothing changed.",
		textVaultWrongRecovery:   "Wrong recovery key. Nothing changed.",
		textVaultEmptyPassphrase: "A passphrase must not be empty.",
		textVaultMismatch:        "The two passphrases do not match.",
		textVaultConflict:        "The entry %q already sets %s for the project %q.",
		textVaultConflictAll:     "The entry %q already sets %s for all projects.",
		textVaultNotOpen:         "The change is stored, but the vault is not open: %s",
	}
}

func vaultDoneTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textVaultDoneCreate:     "Der Tresor ist angelegt.",
			textVaultDoneAdd:        "Der Wert ist angelegt.",
			textVaultDoneEdit:       "Der Eintrag ist geändert.",
			textVaultDoneReplace:    "Der Wert ist ersetzt.",
			textVaultDoneRemove:     "Der Eintrag ist gelöscht.",
			textVaultDoneUnlock:     "Der Tresor ist entsperrt.",
			textVaultDoneLock:       "Der Tresor ist gesperrt.",
			textVaultDoneLockAfter:  "Die Sperrzeit ist gespeichert.",
			textVaultDoneKeepOn:     "Der Tresor bleibt entsperrt.",
			textVaultDoneKeepOff:    "Der Maschinenschlüssel ist entfernt und der Tresor gesperrt.",
			textVaultDonePassphrase: "Die Passphrase ist geändert.",
			textVaultDoneRecovery:   "Es gibt einen neuen Wiederherstellungsschlüssel.",
			textVaultDoneDelete:     "Der Tresor ist gelöscht.",
		}
	}
	return map[kit.TextID]string{
		textVaultDoneCreate:     "The vault is created.",
		textVaultDoneAdd:        "The value is added.",
		textVaultDoneEdit:       "The entry is changed.",
		textVaultDoneReplace:    "The value is replaced.",
		textVaultDoneRemove:     "The entry is deleted.",
		textVaultDoneUnlock:     "The vault is unlocked.",
		textVaultDoneLock:       "The vault is locked.",
		textVaultDoneLockAfter:  "The lock time is saved.",
		textVaultDoneKeepOn:     "The vault stays unlocked.",
		textVaultDoneKeepOff:    "The machine key is removed and the vault is locked.",
		textVaultDonePassphrase: "The passphrase is changed.",
		textVaultDoneRecovery:   "There is a new recovery key.",
		textVaultDoneDelete:     "The vault is deleted.",
	}
}

func vaultReasonTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return map[kit.TextID]string{
			textVaultNone:          "Es gibt noch keinen Tresor.",
			textVaultIsUnlocked:    "Der Tresor ist schon entsperrt.",
			textVaultIsLocked:      "Der Tresor ist schon gesperrt.",
			textVaultIsKept:        "Der Tresor bleibt schon entsperrt.",
			textVaultIsNotKept:     "Der Tresor bleibt nicht dauerhaft entsperrt.",
			textVaultMarkEntry:     "Markiere zuerst einen Eintrag in Einstellungen, Tresor.",
			textHintAddValue:       "Wert anlegen",
			textExplainAddValue:    "Legt einen Wert für Tests an. Der erste legt den Tresor an.",
			textHintRemoveValue:    "Wert löschen",
			textExplainRemoveValue: "Löscht den markierten Eintrag mit seinem Wert.",
			textExplainVaultRow:    "Führt die markierte Zeile aus.",
			textUpdateVaultKept:    "Der Tresor bleibt entsperrt.",
			textUpdateVaultReopens: "Der Tresor öffnet sich bei der nächsten Nutzung wieder, da er dauerhaft entsperrt ist.",
			textUpdateVaultLocked:  "Der Tresor ist gesperrt. Entsperre ihn erneut.",
			textUpdateVaultFailed:  "Der offene Tresor wurde nicht übernommen: %s",
		}
	}
	return map[kit.TextID]string{
		textVaultNone:          "There is no vault yet.",
		textVaultIsUnlocked:    "The vault is unlocked already.",
		textVaultIsLocked:      "The vault is locked already.",
		textVaultIsKept:        "The vault stays unlocked already.",
		textVaultIsNotKept:     "The vault does not stay unlocked.",
		textVaultMarkEntry:     "Mark an entry in Settings, Vault first.",
		textHintAddValue:       "add value",
		textExplainAddValue:    "Add a value for tests; the first one creates the vault.",
		textHintRemoveValue:    "delete value",
		textExplainRemoveValue: "Delete the marked entry and its value.",
		textExplainVaultRow:    "Do what the marked row names.",
		textUpdateVaultKept:    "The vault stays unlocked.",
		textUpdateVaultReopens: "The vault opens again at the next use, as it is kept unlocked.",
		textUpdateVaultLocked:  "The vault is locked. Unlock it again.",
		textUpdateVaultFailed:  "The open vault was not carried over: %s",
	}
}

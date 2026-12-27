package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The texts of the token of a Git access, whose source is a credential helper or the vault.
const (
	textDetailAccessFromHelper kit.TextID = "argus.access.detail.fromhelper"
	textDetailAccessStored     kit.TextID = "argus.access.detail.stored"
	textDetailAccessNoToken    kit.TextID = "argus.access.detail.notoken"
	textAccessRemoveStays      kit.TextID = "argus.access.remove.stays"
	textAccessRemoveToken      kit.TextID = "argus.access.remove.token"
	textFieldAccessSource      kit.TextID = "argus.access.field.source"
	textHintAccessSource       kit.TextID = "argus.access.field.sourcehint"
	textAccessSourceHelper     kit.TextID = "argus.access.source.helper"
	textAccessSourceVault      kit.TextID = "argus.access.source.vault"
	textFieldAccessToken       kit.TextID = "argus.access.field.token"
	textHintAccessToken        kit.TextID = "argus.access.field.tokenhint"
	textAccessTokenKeep        kit.TextID = "argus.access.token.keep"
	textAccessTokenReplace     kit.TextID = "argus.access.token.replace"
	textAccessTokenRemove      kit.TextID = "argus.access.token.remove"
	textAccessTokenTitle       kit.TextID = "argus.access.token.title"
	textAccessTokenRemoveTitle kit.TextID = "argus.access.token.removetitle"
	textAccessCreateLead       kit.TextID = "argus.access.token.createlead"
	textFieldAccessTokenValue  kit.TextID = "argus.access.token.value"
	textHintAccessTokenValue   kit.TextID = "argus.access.token.valuehint"
	textAccessTokenInvalid     kit.TextID = "argus.access.token.invalid"
)

func accessTokenTexts(lang i18n.Lang) map[kit.TextID]string {
	if lang == i18n.German {
		return germanAccessTokenTexts()
	}
	return map[kit.TextID]string{
		textDetailAccessFromHelper: "Token from:  credential helper",
		textDetailAccessStored:     "Token from:  vault, token stored",
		textDetailAccessNoToken:    "Token from:  vault, no token stored",
		textAccessRemoveStays:      "The token in your credential helper stays.",
		textAccessRemoveToken:      "Its token in the vault is deleted with it.",
		textFieldAccessSource:      "Token from",
		textHintAccessSource:       "A credential helper of Git or the vault of qargus.",
		textAccessSourceHelper:     "credential helper",
		textAccessSourceVault:      "vault",
		textFieldAccessToken:       "Token",
		textHintAccessToken:        "Whether to keep, replace or remove the token in the vault.",
		textAccessTokenKeep:        "unchanged",
		textAccessTokenReplace:     "enter a new one",
		textAccessTokenRemove:      "remove",
		textAccessTokenTitle:       "Token of the Git access",
		textAccessTokenRemoveTitle: "Remove the token",
		textAccessCreateLead:       "Enter the token and choose a passphrase for the vault.",
		textFieldAccessTokenValue:  "Token",
		textHintAccessTokenValue:   "A token that can only read the repositories is enough.",
		textAccessTokenInvalid:     "The token must be one line of up to 4096 bytes.",
	}
}

func germanAccessTokenTexts() map[kit.TextID]string {
	return map[kit.TextID]string{
		textDetailAccessFromHelper: "Token kommt aus:  Credential Helper",
		textDetailAccessStored:     "Token kommt aus:  Tresor, Token hinterlegt",
		textDetailAccessNoToken:    "Token kommt aus:  Tresor, kein Token hinterlegt",
		textAccessRemoveStays:      "Das Token im Credential Helper bleibt.",
		textAccessRemoveToken:      "Sein Token im Tresor wird mit ihm gelöscht.",
		textFieldAccessSource:      "Token kommt aus",
		textHintAccessSource:       "Ein Credential Helper von Git oder der Tresor von qargus.",
		textAccessSourceHelper:     "Credential Helper",
		textAccessSourceVault:      "Tresor",
		textFieldAccessToken:       "Token",
		textHintAccessToken:        "Ob das Token im Tresor bleibt, ersetzt oder entfernt wird.",
		textAccessTokenKeep:        "unverändert",
		textAccessTokenReplace:     "neu eingeben",
		textAccessTokenRemove:      "entfernen",
		textAccessTokenTitle:       "Token des Git-Zugangs",
		textAccessTokenRemoveTitle: "Token entfernen",
		textAccessCreateLead:       "Gib das Token ein und wähle eine Passphrase für den Tresor.",
		textFieldAccessTokenValue:  "Token",
		textHintAccessTokenValue:   "Ein Token, das die Repositorys nur lesen darf, reicht.",
		textAccessTokenInvalid:     "Das Token muss eine Zeile mit höchstens 4096 Bytes sein.",
	}
}

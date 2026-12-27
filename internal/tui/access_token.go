package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// The steps of the Git accesses that need the passphrase of the vault: a token is typed, kept, replaced or removed.

// The fields of those steps and of the form of an access.
const (
	fieldToken       kit.FieldID = "token"
	fieldTokenAction kit.FieldID = "token_action"

	choiceTokenKeep    kit.ChoiceID = "keep"
	choiceTokenReplace kit.ChoiceID = "replace"
	choiceTokenRemove  kit.ChoiceID = "remove"
)

// errAsking says that a save waits for what a step of the vault asks; the form stays as it is.
var errAsking = errors.New("asking for the passphrase")

// accessTokenChoice offers what becomes of the token of an access that is stored with its token in the vault.
func (m *model) accessTokenChoice(a core.GitAccess) (kit.FormField, error) {
	server, err := vault.New(m.dir).GitTokenServer(a.ID)
	if err != nil {
		return kit.FormField{}, err
	}
	choices := []kit.Choice{labelled(string(choiceTokenKeep), textAccessTokenKeep),
		labelled(string(choiceTokenReplace), textAccessTokenReplace)}
	if server != "" {
		choices = append(choices, labelled(string(choiceTokenRemove), textAccessTokenRemove))
	}
	return pick(fieldTokenAction, textFieldAccessToken, textHintAccessToken, choices, string(choiceTokenKeep)), nil
}

// saveAccessChange stores the change of the access with the ID, or a new access, and first asks for what the vault
// needs, then answers errAsking.
func (m *model) saveAccessChange(id string, a core.GitAccess, c core.GitAccessChange, action kit.ChoiceID) (core.GitAccess, error) {
	ctx := context.Background()
	before, server, err := m.storedAccess(id)
	if err != nil {
		return core.GitAccess{}, err
	}
	after, err := m.store.GitAccessAfter(ctx, id, c)
	if err != nil {
		return core.GitAccess{}, err
	}
	switch {
	case needsToken(id, before, after, server, action):
		return core.GitAccess{}, m.askAccessToken(id, a, c)
	case after.Source == core.GitSourceVault && action == choiceTokenRemove && server != "":
		m.askTokenRemoval(id, c)
		return core.GitAccess{}, errAsking
	case after.Source == core.GitSourceHelper && server != "":
		m.askAccessPassphrase(textAccessTokenRemoveTitle, func(ctx context.Context, v *vault.Vault, pass []byte) (core.GitAccess, error) {
			changed, _, err := v.ChangeGitAccess(ctx, m.store, id, c, vault.GitSecrets{Passphrase: pass})
			return changed, err
		})
		return core.GitAccess{}, errAsking
	case id == "":
		return m.store.AddGitAccess(ctx, a)
	}
	changed, _, err := vault.New(m.dir).ChangeGitAccess(ctx, m.store, id, c, vault.GitSecrets{})
	return changed, err
}

// storedAccess is the access with the ID and the server of its token in the vault; both are empty for a new access.
func (m *model) storedAccess(id string) (core.GitAccess, string, error) {
	if id == "" {
		return core.GitAccess{}, "", nil
	}
	a, err := m.store.FindGitAccess(context.Background(), id)
	if err != nil {
		return core.GitAccess{}, "", err
	}
	server, err := vault.New(m.dir).GitTokenServer(id)
	return a, server, err
}

// needsToken reports whether the save needs a token typed: for a new source vault, to replace it, or for a new server.
func needsToken(id string, before, after core.GitAccess, server string, action kit.ChoiceID) bool {
	if after.Source != core.GitSourceVault {
		return false
	}
	moved := server != "" && server != after.Origin() && action != choiceTokenRemove
	return id == "" || before.Source != core.GitSourceVault || action == choiceTokenReplace || moved
}

// askTokenRemoval takes the token out of the vault and then saves the change.
func (m *model) askTokenRemoval(id string, c core.GitAccessChange) {
	m.askAccessPassphrase(textAccessTokenRemoveTitle, func(ctx context.Context, v *vault.Vault, pass []byte) (core.GitAccess, error) {
		kept := v.RemoveGitToken(ctx, pass, id)
		if kept != nil && !errors.Is(kept, vault.ErrStored) {
			return core.GitAccess{}, kept
		}
		changed, _, err := v.ChangeGitAccess(ctx, m.store, id, c, vault.GitSecrets{})
		if err != nil {
			return changed, err
		}
		return changed, kept
	})
}

// accessSaved shows the stored access on the list.
func (m *model) accessSaved(a core.GitAccess) {
	// What a check found holds for the old settings.
	delete(m.access.checks, a.ID)
	clear(m.access.projects)
	m.closeAccessForm()
	m.reloadAccesses()
	m.access.list.Select(kit.ItemID(a.ID))
	m.say(kit.MessageResult, m.text.Lookup(textAccessSaved, a.Name))
}

// askAccessPassphrase asks for the passphrase and saves the access with do.
func (m *model) askAccessPassphrase(title kit.TextID, do func(context.Context, *vault.Vault, []byte) (core.GitAccess, error)) {
	m.secretStep(title, textVaultSecretsLead, nil, []kit.FormField{masked(fieldPassphrase, textFieldPassphrase)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			return func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
				a, err := do(ctx, v, s[fieldPassphrase])
				return vaultResult{after: func(m *model) { m.accessSaved(a) }}, err
			}, "", ""
		})
}

// askAccessToken asks for the token of the access; without a vault it first asks whether to keep the new one unlocked.
func (m *model) askAccessToken(id string, a core.GitAccess, c core.GitAccessChange) error {
	there, err := vault.New(m.dir).Exists()
	if err != nil {
		return err
	}
	if there {
		m.accessTokenStep(id, a, c, false, false)
		return errAsking
	}
	m.openVaultForm(kit.FormSpec{Title: textVaultCreateTitle, Fields: []kit.FormField{pick(fieldKeep, textVaultKeep, textHintKeep,
		[]kit.Choice{labelled(string(choiceOff), textVaultNo), labelled(string(choiceOn), textVaultYes)}, string(choiceOff))}},
		[]string{m.text.Lookup(textVaultTestOnly)}, func(d *vaultDialog) (tea.Cmd, bool) {
			m.accessTokenStep(id, a, c, true, d.form.Values()[fieldKeep].Choice == choiceOn)
			return nil, true
		})
	return errAsking
}

// accessTokenStep asks for the token and the passphrase, a new one where the vault is created.
func (m *model) accessTokenStep(id string, a core.GitAccess, c core.GitAccessChange, create, keep bool) {
	title, lead := textAccessTokenTitle, textVaultSecretsLead
	warnings := []string{m.text.Lookup(textVaultTestOnly)}
	token := masked(fieldToken, textFieldAccessTokenValue)
	token.Hint = textHintAccessTokenValue
	fields := []kit.FormField{token, masked(fieldPassphrase, textFieldPassphrase)}
	if create {
		title, lead = textVaultCreateTitle, textAccessCreateLead
		fields = []kit.FormField{token, masked(fieldNew, textFieldNewPassphrase), masked(fieldAgain, textFieldAgain)}
	}
	if keep {
		warnings = append(warnings, m.keepNotice())
	}
	m.secretStep(title, lead, warnings, fields,
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			if vault.CheckGitToken(s[fieldToken]) != nil {
				return nil, fieldToken, textAccessTokenInvalid
			}
			passphrase := s[fieldPassphrase]
			if create {
				if field, refusal := newPassphrase(s); field != "" {
					return nil, field, refusal
				}
				clear(s[fieldAgain])
				passphrase = s[fieldNew]
			}
			in := vault.GitSecrets{Token: s[fieldToken], Passphrase: passphrase, Create: create, KeepUnlocked: keep}
			return func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
				var saved core.GitAccess
				var made vault.Created
				var err error
				if id == "" {
					saved, made, err = v.AddGitAccess(ctx, m.store, a, in)
				} else {
					saved, made, err = v.ChangeGitAccess(ctx, m.store, id, c, in)
				}
				return vaultResult{recoveryKey: made.RecoveryKey, openErr: made.OpenErr,
					after: func(m *model) { m.accessSaved(saved) }}, err
			}, "", ""
		})
}

// accessSourceLine says where the token of the access comes from and whether the vault holds one, never its value.
func (m *model) accessSourceLine(a core.GitAccess) string {
	if a.Source != core.GitSourceVault {
		return m.text.Lookup(textDetailAccessFromHelper)
	}
	server, err := vault.New(m.dir).GitTokenServer(a.ID)
	switch {
	case err != nil:
		return err.Error()
	case server == "":
		return m.text.Lookup(textDetailAccessNoToken)
	}
	return m.text.Lookup(textDetailAccessStored)
}

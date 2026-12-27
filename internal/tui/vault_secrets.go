package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/mask"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// The forms of the secrets hold nothing but masked fields, so their values are read as bytes only.

func masked(id kit.FieldID, label kit.TextID) kit.FormField {
	return kit.FormField{ID: id, Kind: kit.FieldMasked, Label: label}
}

func valueField() kit.FormField {
	return kit.FormField{ID: fieldValue, Kind: kit.FieldMaskedBlock, Label: textFieldValue, Hint: textHintValue}
}

// secretStep opens a form of masked fields and runs run in the background with what was typed.
func (m *model) secretStep(title, lead kit.TextID, warnings []string, fields []kit.FormField,
	run func(secrets map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID)) {
	m.openVaultForm(kit.FormSpec{Title: title, Lead: lead, Fields: fields}, warnings, func(d *vaultDialog) (tea.Cmd, bool) {
		secrets := map[kit.FieldID][]byte{}
		for _, f := range fields {
			secrets[f.ID] = d.form.SecretBytes(f.ID)
		}
		do, field, refusal := run(secrets)
		if do == nil {
			for _, s := range secrets {
				clear(s)
			}
			// Masked fields show nothing to correct, so a new passphrase is typed again.
			for _, id := range []kit.FieldID{fieldNew, fieldAgain} {
				_ = d.form.SetValue(id, kit.FormValue{})
			}
			return refuse(d, field, m.text.Lookup(refusal))
		}
		return m.vaultJob(d, do), false
	})
}

// newPassphrase checks the new passphrase and its repetition.
func newPassphrase(secrets map[kit.FieldID][]byte) (kit.FieldID, kit.TextID) {
	switch {
	case len(secrets[fieldNew]) == 0:
		return fieldNew, textVaultEmptyPassphrase
	case string(secrets[fieldNew]) != string(secrets[fieldAgain]):
		return fieldAgain, textVaultMismatch
	}
	return "", ""
}

// passphraseStep asks for the passphrase alone and runs do with it.
func (m *model) passphraseStep(title, lead kit.TextID, warnings []string, message kit.TextID,
	do func(context.Context, *vault.Vault, []byte) error) {
	m.secretStep(title, lead, warnings, []kit.FormField{masked(fieldPassphrase, textFieldPassphrase)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			return func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
				return vaultResult{message: message}, do(ctx, v, s[fieldPassphrase])
			}, "", ""
		})
}

// valueStep asks for a value and the passphrase and runs do with both.
func (m *model) valueStep(title kit.TextID, message kit.TextID, do func(context.Context, *vault.Vault, []byte, []byte) error) {
	m.secretStep(title, textVaultSecretsLead, []string{m.text.Lookup(textVaultTestOnly)},
		[]kit.FormField{valueField(), masked(fieldPassphrase, textFieldPassphrase)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			// Asked before the step, which overwrites the value.
			short := !mask.Covers(s[fieldValue])
			return func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
				return vaultResult{message: message, short: short}, do(ctx, v, s[fieldPassphrase], s[fieldValue])
			}, "", ""
		})
}

// createStep asks for the value and a new passphrase and creates the vault.
func (m *model) createStep(details vault.Details, keep bool) {
	warnings := []string{m.text.Lookup(textVaultTestOnly)}
	if keep {
		warnings = append(warnings, m.keepNotice())
	}
	m.secretStep(textVaultCreateTitle, textVaultCreateLead, warnings,
		[]kit.FormField{valueField(), masked(fieldNew, textFieldNewPassphrase), masked(fieldAgain, textFieldAgain)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			if field, refusal := newPassphrase(s); field != "" {
				return nil, field, refusal
			}
			clear(s[fieldAgain])
			short := !mask.Covers(s[fieldValue])
			return func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
				made, err := v.Create(ctx, s[fieldNew], details, s[fieldValue], keep)
				return vaultResult{message: textVaultDoneCreate, recoveryKey: made.RecoveryKey, openErr: made.OpenErr, short: short}, err
			}, "", ""
		})
}

// keepNotice says what keeping the vault unlocked means.
func (m *model) keepNotice() string {
	return m.text.Lookup(textVaultKeepNotice, vault.New(m.dir).MachineKeyPath())
}

func (m *model) changePassphraseStep() {
	m.secretStep(textCmdVaultPassphrase, textVaultSecretsLead, nil,
		[]kit.FormField{masked(fieldPassphrase, textFieldPassphrase), masked(fieldNew, textFieldNewPassphrase),
			masked(fieldAgain, textFieldAgain)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			if field, refusal := newPassphrase(s); field != "" {
				return nil, field, refusal
			}
			clear(s[fieldAgain])
			return func(_ context.Context, v *vault.Vault) (vaultResult, error) {
				return vaultResult{message: textVaultDonePassphrase}, v.ChangePassphrase(s[fieldPassphrase], s[fieldNew])
			}, "", ""
		})
}

func (m *model) resetStep() {
	m.secretStep(textCmdVaultReset, textVaultResetLead, nil,
		[]kit.FormField{masked(fieldRecovery, textFieldRecovery), masked(fieldNew, textFieldNewPassphrase),
			masked(fieldAgain, textFieldAgain)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			if field, refusal := newPassphrase(s); field != "" {
				return nil, field, refusal
			}
			clear(s[fieldAgain])
			return func(_ context.Context, v *vault.Vault) (vaultResult, error) {
				return vaultResult{message: textVaultDonePassphrase}, v.ResetPassphrase(s[fieldRecovery], s[fieldNew])
			}, "", ""
		})
}

func (m *model) recoveryKeyStep() {
	m.secretStep(textCmdVaultRecovery, textVaultRecoveryLead, nil, []kit.FormField{masked(fieldPassphrase, textFieldPassphrase)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			return func(_ context.Context, v *vault.Vault) (vaultResult, error) {
				key, err := v.NewRecoveryKey(s[fieldPassphrase])
				return vaultResult{message: textVaultDoneRecovery, recoveryKey: key}, err
			}, "", ""
		})
}

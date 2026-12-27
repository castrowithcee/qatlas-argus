package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/mask"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// The fields of the forms of the vault.
const (
	fieldName       kit.FieldID = "name"
	fieldVariable   kit.FieldID = "variable"
	fieldFor        kit.FieldID = "for"
	fieldProjects   kit.FieldID = "projects"
	fieldComment    kit.FieldID = "comment"
	fieldReplace    kit.FieldID = "replace"
	fieldKeep       kit.FieldID = "keep"
	fieldLockAfter  kit.FieldID = "lock_after"
	fieldValue      kit.FieldID = "value"
	fieldPassphrase kit.FieldID = "passphrase"
	fieldNew        kit.FieldID = "new"
	fieldAgain      kit.FieldID = "again"
	fieldRecovery   kit.FieldID = "recovery"

	forAllProjects kit.ChoiceID = "all"
	forSelected    kit.ChoiceID = "selected"
)

// vaultDialog is an open form of a step. It stays open while the step runs and when it is refused.
type vaultDialog struct {
	form   *kit.Form
	window *kit.Window
	busy   bool
}

// vaultResult is what a step that ran in the background did.
type vaultResult struct {
	message     kit.TextID
	recoveryKey string
	openErr     error
	// short is set for a stored value that is too short to be replaced in a log.
	short bool
	// after, where set, shows the success in place of message.
	after func(*model)
}

type vaultDoneMsg struct {
	dialog *vaultDialog
	res    vaultResult
	err    error
}

// openVaultForm opens a form over the screen. submit runs on the save key and reports whether the form closes.
func (m *model) openVaultForm(spec kit.FormSpec, warnings []string, submit func(*vaultDialog) (tea.Cmd, bool)) {
	spec.Keys = formSpec("", nil).Keys
	spec.Buttons = []kit.FormButton{{Action: actSave, Label: textAnswerConfirm, Primary: true}, {Action: actBack, Label: textAnswerCancel}}
	spec.Creates, spec.CloseOutside = true, true
	f, err := kit.NewForm(spec, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	shown := make([]kit.FormWarning, len(warnings))
	for i, w := range warnings {
		shown[i] = kit.FormWarning{Text: w}
	}
	f.SetWarnings(shown)
	d := &vaultDialog{form: f}
	d.window = m.windows.Open(f, func(act kit.ActionID) (tea.Cmd, bool) {
		switch {
		case act == actBack:
			f.WipeSecrets()
			m.vault.dialog = nil
			return nil, true
		case act != actSave || d.busy:
			return nil, false
		}
		cmd, done := submit(d)
		if done {
			f.WipeSecrets()
		}
		return cmd, done
	})
	d.window.Screen(dialogVaultForm.screen())
	m.vault.dialog = d
}

func (m *model) wipeVaultDialog() {
	if d := m.vault.dialog; d != nil {
		d.form.WipeSecrets()
		m.vault.dialog = nil
	}
}

// refuse shows why a step was refused, under the field it concerns.
func refuse(d *vaultDialog, field kit.FieldID, cause string) (tea.Cmd, bool) {
	d.form.SetProblems([]kit.FormProblem{{Field: field, Cause: cause}})
	return nil, false
}

// vaultJob runs a step in the background. do gets the secrets as copies the core overwrites.
func (m *model) vaultJob(d *vaultDialog, do func(context.Context, *vault.Vault) (vaultResult, error)) tea.Cmd {
	v := vault.New(m.dir)
	if d != nil {
		d.busy = true
	}
	m.say(kit.MessageStatus, m.text.Lookup(textVaultWorking))
	m.toast.Duration = time.Minute
	// It starts here and not in the command: a command that the program drops as it quits would never end the wait.
	ended := make(chan tea.Msg, 1)
	m.vault.work.Add(1)
	go func() {
		defer m.vault.work.Done()
		res, err := do(context.Background(), v)
		ended <- vaultDoneMsg{dialog: d, res: res, err: err}
	}()
	return func() tea.Msg { return <-ended }
}

// vaultDone takes the end of a step: a refusal stays in the form, a success closes it. A stored change that could
// not be kept open is a success with a warning.
func (m *model) vaultDone(msg vaultDoneMsg) tea.Cmd {
	m.hush()
	d := msg.dialog
	open := d != nil && m.vault.dialog == d
	if d != nil {
		d.busy = false
	}
	if msg.err != nil && !errors.Is(msg.err, vault.ErrStored) {
		field, cause := m.vaultProblem(msg.err)
		if !open {
			m.say(kit.MessageError, cause)
			return m.readVault()
		}
		// The passphrase is typed again; what else was typed stays.
		for _, id := range []kit.FieldID{fieldPassphrase, fieldRecovery} {
			if id == field {
				_ = d.form.SetValue(id, kit.FormValue{})
			}
		}
		refuse(d, field, cause)
		return m.readVault()
	}
	if open {
		d.form.WipeSecrets()
		d.window.Close()
		m.vault.dialog = nil
	}
	if msg.res.after != nil {
		msg.res.after(m)
	} else {
		m.say(kit.MessageResult, m.text.Lookup(msg.res.message))
	}
	for _, err := range []error{msg.err, msg.res.openErr} {
		if err != nil {
			m.warn(m.text.Lookup(textVaultNotOpen, err.Error()))
		}
	}
	if msg.res.short {
		m.warn(m.text.Lookup(textVaultShortValue, mask.MinLength))
	}
	if msg.res.recoveryKey != "" {
		m.showRecoveryKey(msg.res.recoveryKey)
	}
	return m.readVault()
}

// vaultProblem is the refusal of the core in words, and the field it concerns. No error of the core quotes a secret.
func (m *model) vaultProblem(err error) (kit.FieldID, string) {
	t := m.text
	var conflict *vault.ConflictError
	switch {
	case errors.Is(err, vault.ErrWrongPassphrase):
		return fieldPassphrase, t.Lookup(textVaultWrongPassphrase)
	case errors.Is(err, vault.ErrWrongRecoveryKey):
		return fieldRecovery, t.Lookup(textVaultWrongRecovery)
	case errors.Is(err, vault.ErrEmptyPassphrase):
		return fieldNew, t.Lookup(textVaultEmptyPassphrase)
	case errors.As(err, &conflict) && conflict.Project != "":
		return fieldVariable, t.Lookup(textVaultConflict, conflict.Other.Name, conflict.Variable,
			m.vault.info.projectLabel(t, conflict.Project))
	case errors.As(err, &conflict):
		return fieldVariable, t.Lookup(textVaultConflictAll, conflict.Other.Name, conflict.Variable)
	case errors.Is(err, core.ErrExists):
		return fieldName, err.Error()
	}
	return "", err.Error()
}

// showRecoveryKey shows a new recovery key once; only the dialog holds it. Enter does not close it, as one still held
// from the form before must not take the key away unread.
func (m *model) showRecoveryKey(key string) {
	d, err := kit.NewDialog(kit.DialogSpec{
		Title: textVaultRecoveryTitle, Question: m.text.Lookup(textVaultRecoveryHead), Notice: true,
		Details: []kit.DialogLine{{Text: key}, {Text: m.text.Lookup(textVaultRecoveryHint), Style: kit.StyleWarn}},
		Answers: []kit.Answer{{Action: actBack, Label: textAnswerNoted}},
	}, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.windows.Open(d, nil).Screen(dialogVaultRecovery.screen())
}

// askVaultLock asks before the vault is locked; locking needs no passphrase.
func (m *model) askVaultLock() {
	cons := textVaultLockCons
	if m.vault.info.status.KeepUnlocked {
		cons = textVaultLockKeptCons
	}
	d, err := kit.NewDialog(kit.DialogSpec{
		Title: textCmdVaultLock, Question: m.text.Lookup(textVaultLockAsk), Consequence: m.text.Lookup(cons),
		Answers: []kit.Answer{{Action: actConfirm, Label: textAnswerLock}, {Action: actBack, Label: textAnswerCancel}},
		Default: actBack, CloseOutside: actBack, Keys: kit.DialogKeys{Enter: actEnter},
	}, m.pageKeys(), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.windows.Open(d, func(answer kit.ActionID) (tea.Cmd, bool) {
		if answer != actConfirm {
			return nil, true
		}
		return m.vaultJob(nil, func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
			return vaultResult{message: textVaultDoneLock}, v.Lock(ctx)
		}), true
	}).Screen(dialogVaultLock.screen())
}

func textInput(id kit.FieldID, label, hint kit.TextID, value string) kit.FormField {
	return kit.FormField{ID: id, Kind: kit.FieldText, Label: label, Hint: hint, Value: kit.FormValue{Text: value}}
}

// detailFields are the fields of what an entry is and whom it is for.
func (m *model) detailFields(d vault.Details) []kit.FormField {
	i := m.vault.info
	whom := forSelected
	if d.All {
		whom = forAllProjects
	}
	var choices []kit.Choice
	var selected []kit.ChoiceID
	for _, p := range i.projects {
		choices = append(choices, kit.Choice{ID: kit.ChoiceID(p.ID), Text: p.Name})
	}
	// A removed project of the entry stays a choice, so saving keeps it unless it is unticked.
	for _, id := range d.Projects {
		if !slices.ContainsFunc(i.projects, func(p core.Project) bool { return p.ID == id }) {
			choices = append(choices, kit.Choice{ID: kit.ChoiceID(id), Text: i.projectLabel(m.text, id)})
		}
		selected = append(selected, kit.ChoiceID(id))
	}
	fields := []kit.FormField{
		textInput(fieldName, textFieldName, textHintName, d.Name),
		textInput(fieldVariable, textFieldVariable, textHintVariable, d.Variable),
		textInput(fieldComment, textFieldComment, textHintComment, d.Comment),
		pick(fieldFor, textFieldFor, textHintFor, []kit.Choice{labelled(string(forSelected), textVaultSelected),
			labelled(string(forAllProjects), textVaultAllProjects)}, string(whom)),
	}
	if len(choices) > 0 {
		fields = append(fields, kit.FormField{ID: fieldProjects, Kind: kit.FieldMultiple, Label: textFieldProjects,
			Hint: textHintProjects, Choices: choices, Value: kit.FormValue{Selected: selected}})
	}
	return fields
}

func detailsOf(v map[kit.FieldID]kit.FormValue) vault.Details {
	d := vault.Details{Name: v[fieldName].Text, Variable: strings.TrimSpace(v[fieldVariable].Text), Comment: v[fieldComment].Text,
		All: v[fieldFor].Choice == forAllProjects}
	if !d.All {
		for _, id := range v[fieldProjects].Selected {
			d.Projects = append(d.Projects, string(id))
		}
	}
	return d
}

// detailStep asks for the details of an entry and has the core check them before a secret is typed.
func (m *model) detailStep(title kit.TextID, ref string, d vault.Details, extra []kit.FormField,
	next func(vault.Details, map[kit.FieldID]kit.FormValue)) {
	m.openVaultForm(kit.FormSpec{Title: title, Fields: append(m.detailFields(d), extra...)}, []string{m.text.Lookup(textVaultTestOnly)},
		func(vd *vaultDialog) (tea.Cmd, bool) {
			values := vd.form.Values()
			details := detailsOf(values)
			if err := vault.New(m.dir).Check(ref, details); err != nil {
				field, cause := m.vaultProblem(err)
				return refuse(vd, field, cause)
			}
			next(details, values)
			return nil, true
		})
}

func (m *model) addStep() {
	var extra []kit.FormField
	create := !m.vault.info.exists()
	if create {
		extra = []kit.FormField{pick(fieldKeep, textVaultKeep, textHintKeep,
			[]kit.Choice{labelled(string(choiceOff), textVaultNo), labelled(string(choiceOn), textVaultYes)}, string(choiceOff))}
	}
	m.detailStep(textCmdVaultAdd, "", vault.Details{}, extra, func(d vault.Details, v map[kit.FieldID]kit.FormValue) {
		if create {
			m.createStep(d, v[fieldKeep].Choice == choiceOn)
			return
		}
		m.valueStep(textCmdVaultAdd, textVaultDoneAdd, func(ctx context.Context, va *vault.Vault, pass, value []byte) error {
			_, err := va.Add(ctx, pass, d, value)
			return err
		})
	})
}

func (m *model) editStep(e vault.Entry) {
	replace := []kit.FormField{pick(fieldReplace, textFieldReplace, textHintReplace,
		[]kit.Choice{labelled(string(choiceOff), textVaultNo), labelled(string(choiceOn), textVaultYes)}, string(choiceOff))}
	m.detailStep(textCmdVaultEdit, e.ID, e.Details, replace, func(d vault.Details, v map[kit.FieldID]kit.FormValue) {
		if v[fieldReplace].Choice != choiceOn {
			m.passphraseStep(textCmdVaultEdit, textVaultSecretsLead, nil, textVaultDoneEdit,
				func(ctx context.Context, va *vault.Vault, pass []byte) error {
					_, err := va.Edit(ctx, pass, e.ID, d)
					return err
				})
			return
		}
		m.valueStep(textCmdVaultEdit, textVaultDoneEdit, func(ctx context.Context, va *vault.Vault, pass, value []byte) error {
			// The value goes first: what the core refuses about it then changes nothing.
			again := slices.Clone(pass)
			defer clear(again)
			_, err := va.ReplaceValue(ctx, pass, e.ID, value)
			if err != nil && !errors.Is(err, vault.ErrStored) {
				return err
			}
			_, editErr := va.Edit(ctx, again, e.ID, d)
			return errors.Join(err, editErr)
		})
	})
}

func (m *model) lockAfterStep() {
	m.openVaultForm(kit.FormSpec{Title: textCmdVaultLockAfter, Fields: []kit.FormField{
		textInput(fieldLockAfter, textVaultLockAfter, textHintLockAfter, shortDuration(m.vault.info.status.LockAfter))}}, nil,
		func(d *vaultDialog) (tea.Cmd, bool) {
			after, err := time.ParseDuration(strings.TrimSpace(d.form.Values()[fieldLockAfter].Text))
			if err != nil {
				return refuse(d, fieldLockAfter, m.text.Lookup(textHintLockAfter))
			}
			if err := vault.CheckLockAfter(after); err != nil {
				return refuse(d, fieldLockAfter, err.Error())
			}
			m.passphraseStep(textCmdVaultLockAfter, textVaultSecretsLead, nil, textVaultDoneLockAfter,
				func(ctx context.Context, v *vault.Vault, pass []byte) error { return v.SetLockAfter(ctx, pass, after) })
			return nil, true
		})
}

func (m *model) keepStep(on bool) {
	title, message, warnings := textCmdVaultKeepOff, textVaultDoneKeepOff, []string(nil)
	lead := textVaultKeepOffLead
	if on {
		title, message, warnings, lead = textCmdVaultKeepOn, textVaultDoneKeepOn, []string{m.keepNotice()}, textVaultSecretsLead
	}
	m.passphraseStep(title, lead, warnings, message,
		func(ctx context.Context, v *vault.Vault, pass []byte) error { return v.SetKeepUnlocked(ctx, pass, on) })
}

// vaultStepReason says why the step does nothing now; empty where it does something.
func (m *model) vaultStepReason(step kit.ActionID) string {
	i := m.vault.info
	var id kit.TextID
	_, marked := m.vaultEntry()
	switch {
	case !i.exists() && step != cmdVaultAdd:
		id = textVaultNone
	case step == cmdVaultUnlock && i.status.State != vault.StateLocked:
		id = textVaultIsUnlocked
	case step == cmdVaultLock && i.status.State != vault.StateUnlocked:
		id = textVaultIsLocked
	case step == cmdVaultKeepOn && i.status.KeepUnlocked:
		id = textVaultIsKept
	case step == cmdVaultKeepOff && !i.status.KeepUnlocked:
		id = textVaultIsNotKept
	case !marked && (step == cmdVaultEdit || step == cmdVaultReplace || step == cmdVaultRemove):
		id = textVaultMarkEntry
	default:
		return ""
	}
	return m.text.Lookup(id)
}

// vaultDo starts a step of the vault.
func (m *model) vaultDo(step kit.ActionID) tea.Cmd {
	if reason := m.vaultStepReason(step); reason != "" {
		m.say(kit.MessageWarning, reason)
		return nil
	}
	e, _ := m.vaultEntry()
	switch step {
	case cmdVaultAdd:
		m.addStep()
	case cmdVaultEdit:
		m.editStep(e)
	case cmdVaultReplace:
		m.valueStep(textCmdVaultReplace, textVaultDoneReplace, func(ctx context.Context, v *vault.Vault, pass, value []byte) error {
			_, err := v.ReplaceValue(ctx, pass, e.ID, value)
			return err
		})
	case cmdVaultRemove:
		m.passphraseStep(textCmdVaultRemove, textVaultRemoveLead, []string{m.text.Lookup(textVaultRemoveAsk, e.Name)},
			textVaultDoneRemove, func(ctx context.Context, v *vault.Vault, pass []byte) error {
				_, err := v.Remove(ctx, pass, e.ID)
				return err
			})
	case cmdVaultUnlock:
		m.passphraseStep(textCmdVaultUnlock, textVaultSecretsLead, nil, textVaultDoneUnlock,
			func(ctx context.Context, v *vault.Vault, pass []byte) error { return v.Unlock(ctx, pass) })
	case cmdVaultLock:
		m.askVaultLock()
	case cmdVaultLockAfter:
		m.lockAfterStep()
	case cmdVaultKeepOn, cmdVaultKeepOff:
		m.keepStep(step == cmdVaultKeepOn)
	case cmdVaultPassphrase:
		m.changePassphraseStep()
	case cmdVaultReset:
		m.resetStep()
	case cmdVaultRecovery:
		m.recoveryKeyStep()
	case cmdVaultDelete:
		m.passphraseStep(textCmdVaultDelete, textVaultDeleteLead, nil, textVaultDoneDelete,
			func(ctx context.Context, v *vault.Vault, pass []byte) error { return v.Delete(ctx, pass) })
	}
	return nil
}

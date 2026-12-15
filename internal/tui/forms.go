package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// A page that is a form with Save and Discard is an entry of formPageOf: the form it opens with, read from what
// is stored, and what saving does. The rest is here: the form is drawn in the work area, takes the keys while
// the focus is in it and its clicks, and leaving it with unsaved changes asks first, on every way out.

// formPage is what a form page brings: its spec and what saving does with the values. A refusal stays in the
// form with its message.
type formPage struct {
	spec func(*model) (kit.FormSpec, error)
	save func(*model, map[kit.FieldID]kit.FormValue) (tea.Cmd, error)
}

// formPageOf is the form of a page, if it has one.
func formPageOf(page string) (formPage, bool) {
	switch page {
	case onGeneral:
		return formPage{(*model).generalSpec, (*model).saveGeneral}, true
	case onBudget:
		return formPage{(*model).budgetSpec, (*model).saveBudget}, true
	}
	return formPage{}, false
}

// pageForm is the open form and the page it belongs to.
type pageForm struct {
	page string
	form *kit.Form
}

// onFormPage reports whether the open page is a form.
func (m *model) onFormPage() bool {
	_, ok := formPageOf(m.page())
	return ok
}

// formSpec is the spec of a form of this program: its keys and the buttons Save and Discard.
func formSpec(lead kit.TextID, fields []kit.FormField) kit.FormSpec {
	return kit.FormSpec{Lead: lead, Fields: fields,
		Keys: kit.FormKeys{Up: actUp, Down: actDown, Next: actNext, Prev: actPrev, PageUp: actPageUp, PageDown: actPageDown,
			Left: actLeft, Right: actRight, First: actFirst, Last: actLast, Enter: actEnter, Toggle: actToggle, Save: actSave, Back: actBack},
		Buttons: []kit.FormButton{{Action: actSave, Label: kit.TextKeySave, Primary: true}, {Action: actBack, Label: kit.TextKeyDiscard}}}
}

// currentForm is the form of the open page, opened from what is stored where it is not open yet; nil on a page
// without one.
func (m *model) currentForm() *kit.Form {
	page := m.page()
	fp, ok := formPageOf(page)
	if !ok {
		return nil
	}
	if m.form != nil && m.form.page == page {
		return m.form.form
	}
	spec, err := fp.spec(m)
	var f *kit.Form
	if err == nil {
		f, err = kit.NewForm(spec, m.pageKeys(), m.text)
	}
	if err != nil {
		m.fail(err)
		return nil
	}
	m.form = &pageForm{page: page, form: f}
	return f
}

// focusedForm is the form where the focus is in it, so it takes the keys.
func (m *model) focusedForm() *kit.Form {
	if m.zone != kit.ZoneRows {
		return nil
	}
	return m.currentForm()
}

// input is the kind of keys the frame names: those of a text field while one has the focus.
func (m *model) input() kit.InputFocus {
	if f := m.focusedForm(); f != nil {
		return f.Input()
	}
	return kit.InputNavigation
}

// formDirty reports whether the open form holds changes that are not saved.
func (m *model) formDirty() bool {
	return m.form != nil && m.form.page == m.page() && m.form.form.Changed()
}

// formWorkspace draws the form of the open page and keeps its click targets.
func (m *model) formWorkspace(room kit.Rect) string {
	f := m.currentForm()
	if f == nil {
		return ""
	}
	f.SetFocused(m.zone == kit.ZoneRows)
	view, targets := f.View(m.styles, room.Width, room.Height)
	m.workTargets = kit.OffsetTargets(targets, room.X, room.Y)
	return view
}

// formKey gives a key to the form. What it leaves goes on as the key of the page: up above the first field
// leaves for the line above.
func (m *model) formKey(f *kit.Form, msg tea.KeyPressMsg) tea.Cmd {
	act, handled := f.Update(msg)
	switch {
	case act == actSave && handled:
		return m.saveForm()
	case act == actBack:
		return m.formBack()
	case handled:
		return nil
	}
	action, ok := m.pageKeys().Match(msg, f.Input())
	switch {
	case !ok:
		return nil
	case action == actUp:
		m.zone = kit.ZoneSubtabs
		return nil
	}
	return m.run(action)
}

// formClick gives a click on the form to it, and the focus goes there too.
func (m *model) formClick(res kit.MouseResult) tea.Cmd {
	f := m.currentForm()
	if f == nil {
		return nil
	}
	m.zone = kit.ZoneRows
	f.SetFocused(true)
	switch act, _ := f.Click(res); act {
	case actSave:
		return m.saveForm()
	case actBack:
		return m.formBack()
	}
	return nil
}

// formBack is back on a form: it asks before it drops changes, else it leaves the form for the line above.
func (m *model) formBack() tea.Cmd {
	if m.formDirty() {
		return m.leave(func() tea.Cmd { return nil })
	}
	if m.zone == kit.ZoneRows {
		m.zone = kit.ZoneSubtabs
	}
	return nil
}

// saveForm saves a form with changes. A refusal stays in the form; after a save the form is read again from what
// is stored, with the focus where it was.
func (m *model) saveForm() tea.Cmd {
	if !m.formDirty() {
		return nil
	}
	f := m.form.form
	fp, _ := formPageOf(m.page())
	m.message = nil
	cmd, err := fp.save(m, f.Values())
	if err != nil {
		f.SetProblems([]kit.FormProblem{{Cause: err.Error(), NextStep: m.text.Lookup(textFormFix)}})
		return nil
	}
	focus := f.Focused()
	m.form = nil
	if again := m.currentForm(); again != nil {
		again.Focus(focus)
	}
	return cmd
}

// holdUnsaved asks before a move to the page to drops the changes of the open form, and runs do once they are
// given up. It reports whether the question is open.
func (m *model) holdUnsaved(to string, do func()) bool {
	if to == m.page() || !m.formDirty() {
		return false
	}
	m.leave(func() tea.Cmd { do(); return nil })
	return true
}

// leave runs then at once, or after the person has agreed to drop the unsaved changes of the open form.
func (m *model) leave(then func() tea.Cmd) tea.Cmd {
	if !m.formDirty() {
		return then()
	}
	m.leaving = then
	m.openDialog(kit.DialogSpec{
		Title: textLeaveTitle, Question: m.text.Lookup(textLeaveQuestion), Consequence: m.text.Lookup(textLeaveCons),
		Answers: []kit.Answer{{Action: actConfirm, Label: textAnswerDiscard}, {Action: actBack, Label: textAnswerEdit}},
		Default: actBack, Danger: actConfirm, CloseOutside: actBack,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	return nil
}

// leaveAnswer acts on the answer to the question about unsaved changes. Giving them up drops the form, which is
// read again from what is stored when its page opens.
func (m *model) leaveAnswer(answer kit.ActionID) tea.Cmd {
	switch answer {
	case actConfirm:
		then := m.leaving
		m.leaving, m.projects.dialog, m.form = nil, nil, nil
		return then()
	case actBack:
		m.leaving, m.projects.dialog = nil, nil
	}
	return nil
}

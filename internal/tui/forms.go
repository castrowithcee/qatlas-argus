package tui

import (
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// A page that is a form is an entry of formPageOf: the form it opens with, read from what is stored, and, for a
// form with Save and Discard, what saving does. The page General has neither, as its changes apply at once. The
// rest is here: the form is drawn in the work area, takes the keys while the focus is in it and its clicks, and
// leaving it with unsaved changes asks first, on every way out.

// formPage is what a form page brings: its spec and, unless it applies at once, what saving does with the values. A
// refusal stays in the form with its message.
type formPage struct {
	spec func(*model) (kit.FormSpec, error)
	save func(*model, map[kit.FieldID]kit.FormValue) (tea.Cmd, error)
}

// formPageOf is the form of a page, if it has one.
func formPageOf(page string) (formPage, bool) {
	switch page {
	case onGeneral:
		return formPage{spec: (*model).generalSpec}, true
	case onBudget:
		return formPage{(*model).budgetSpec, (*model).saveBudget}, true
	case onData:
		return formPage{(*model).dataSpec, (*model).saveData}, true
	case onOffload:
		return formPage{(*model).offloadSpec, (*model).saveOffload}, true
	case onAccess:
		return formPage{(*model).accessSpec, (*model).saveAccess}, true
	case onOptions:
		return formPage{(*model).projectSpec, (*model).saveProject}, true
	}
	return formPage{}, false
}

// openFormPage is formPageOf for what the open page shows now: the Git accesses are a list until one is opened.
func (m *model) openFormPage() (formPage, bool) {
	if m.onAccessList() {
		return formPage{}, false
	}
	return formPageOf(m.page())
}

// pageForm is the open form, the page it belongs to and the values it opened with.
type pageForm struct {
	page   string
	form   *kit.Form
	opened map[kit.FieldID]kit.FormValue
	// room is where the form was drawn last, and noted says that the toast repeats a refusal the
	// room does not show whole.
	room  kit.Rect
	noted bool
}

// tallForm is the height a form is drawn in where the room is too low for it; it holds every field with its hint
// and its problems.
const tallForm = 40

// formView draws the form in the room. Where it would ask for a larger terminal, the rows from the field in focus on
// are cut from a taller drawing, above the bar to save, so every field stays in reach.
func (m *model) formView(f *kit.Form, room kit.Rect) (string, []kit.Target) {
	view, targets := f.View(m.styles, room.Width, room.Height)
	if room.Height <= 0 || fieldRow(f, targets) >= 0 {
		return view, targets
	}
	view, targets = f.View(m.styles, room.Width, tallForm)
	bar := min(f.SaveBarRows(room.Width), room.Height)
	rows, end := room.Height-bar, tallForm-bar
	start := max(min(fieldRow(f, targets), end-rows), 0)
	lines := strings.Split(view, "\n")
	inBar := func(t kit.Target) bool { return t.Rect.Y >= end }
	below := kit.OffsetTargets(slices.DeleteFunc(slices.Clone(targets), func(t kit.Target) bool { return !inBar(t) }), 0, rows-end)
	above := clipTargets(kit.OffsetTargets(slices.DeleteFunc(targets, inBar), 0, -start), rows)
	return strings.Join(slices.Concat(lines[start:start+rows], lines[end:]), "\n"), append(above, below...)
}

// fieldRow is the first row of the field in focus among the targets of a drawn form, -1 where it is out of sight.
func fieldRow(f *kit.Form, targets []kit.Target) int {
	i := slices.IndexFunc(targets, func(t kit.Target) bool { return strings.HasSuffix(t.Item, string(f.Focused())) })
	if i < 0 {
		return -1
	}
	return targets[i].Rect.Y
}

// noteRefusal repeats a refusal as a toast where the form has no room for it at its field.
func (m *model) noteRefusal(problem kit.FormProblem) {
	if _, targets := m.form.form.View(m.styles, m.form.room.Width, m.form.room.Height); fieldRow(m.form.form, targets) < 0 {
		m.form.noted = true
		m.flash(kit.MessageError, problem.Cause)
	}
}

// dropNote takes the repeated refusal off again.
func (m *model) dropNote() {
	if m.form != nil && m.form.noted {
		m.form.noted = false
		m.hush()
	}
}

// onFormPage reports whether the open page is a form.
func (m *model) onFormPage() bool {
	_, ok := m.openFormPage()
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
	fp, ok := m.openFormPage()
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
	m.warnAccess(f)
	m.form = &pageForm{page: page, form: f, opened: f.Values()}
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
	if v := m.shownDoctor(); v != nil {
		return v.Input()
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
	m.form.room = room
	view, targets := m.formView(f, room)
	m.workTargets = kit.OffsetTargets(targets, room.X, room.Y)
	return view
}

// saveBarRows are the rows the bar to save takes at the bottom of the open form, which the toast leaves free.
func (m *model) saveBarRows() int {
	if !m.formDirty() {
		return 0
	}
	rows := m.form.form.SaveBarRows(m.width)
	if m.page() == onData {
		rows += usageRows(m.form.room.Height + usageLineCount)
	}
	return rows
}

// formKey gives a key to the form. What it leaves goes on as the key of the page: up above the first field
// leaves for the line above.
func (m *model) formKey(f *kit.Form, msg tea.KeyPressMsg) tea.Cmd {
	m.dropNote()
	act, handled := f.Update(msg)
	if done, cmd := m.formDone(act, handled); done {
		return cmd
	}
	action, ok := m.pageKeys().Match(msg, f.Input())
	if !ok {
		return nil
	}
	return m.leftByForm(action)
}

// act does what the key of action does, for a button of the bar and a row of the action overview.
func (m *model) act(action kit.ActionID) tea.Cmd {
	if f := m.focusedForm(); f != nil {
		return m.formAct(f, action)
	}
	return m.run(action)
}

// formAct is formKey for an action without its key. An open list of values would swallow the keys of the page, so
// these go past the form.
func (m *model) formAct(f *kit.Form, action kit.ActionID) tea.Cmd {
	m.dropNote()
	if action != actBack && action != actEnter && !slices.ContainsFunc(f.Hints(), func(h kit.Hint) bool { return h.Action == action }) {
		return m.run(action)
	}
	act, handled := f.Act(action)
	if done, cmd := m.formDone(act, handled); done {
		return cmd
	}
	return m.leftByForm(action)
}

// formDone acts on what a form answered, and reports whether the key or click was one of the form.
func (m *model) formDone(act kit.ActionID, handled bool) (bool, tea.Cmd) {
	switch {
	case act == actSave && handled:
		return true, m.saveForm()
	case act == actBack:
		return true, m.formBack()
	}
	return handled, nil
}

// leftByForm runs an action the form has no use for where it stands.
func (m *model) leftByForm(action kit.ActionID) tea.Cmd {
	if action == actUp {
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
	m.dropNote()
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

// formWheel moves the focus in the form, or the choice in an open list of values. The focus goes to the form
// first, as it shows only there.
func (m *model) formWheel(steps int) {
	f := m.currentForm()
	if f == nil {
		return
	}
	m.dropNote()
	m.zone = kit.ZoneRows
	f.Wheel(steps)
}

// formBack is back on a form: it asks before it drops changes, else it leaves the form for the line above, or
// the open project for the list.
func (m *model) formBack() tea.Cmd {
	if m.access.editing && m.page() == onAccess {
		return m.leave(func() tea.Cmd {
			m.closeAccessForm()
			return nil
		})
	}
	if m.formDirty() {
		return m.leave(func() tea.Cmd { return nil })
	}
	if m.projects.open != "" {
		m.closeProject()
	} else if m.zone == kit.ZoneRows {
		m.zone = kit.ZoneSubtabs
	}
	return nil
}

// saveForm saves a form with changes. A refusal stays in the form, at the field it names; after a save the form
// takes the stored values as they are, with the focus where it was.
func (m *model) saveForm() tea.Cmd {
	if !m.formDirty() {
		return nil
	}
	f := m.form.form
	fp, _ := formPageOf(m.page())
	m.hush()
	cmd, err := fp.save(m, f.Values())
	if errors.Is(err, errAsking) {
		return cmd
	}
	if err != nil {
		problem := kit.FormProblem{Cause: err.Error(), NextStep: m.text.Lookup(textFormFix)}
		var refused *core.SettingError
		if errors.As(err, &refused) {
			problem.Field = kit.FieldID(refused.Setting)
		}
		f.SetProblems([]kit.FormProblem{problem})
		m.noteRefusal(problem)
		return nil
	}
	// Saving may have closed the form, as a change of the language does; the next drawing opens it again.
	if m.form != nil {
		m.formSaved(fp)
	}
	return cmd
}

// formSaved takes the stored values into the open form: what is stored may read differently than it was typed. The
// first mark ends the save, the second takes what the rebuilt fields hold.
func (m *model) formSaved(fp formPage) {
	f := m.form.form
	f.MarkSaved()
	spec, err := fp.spec(m)
	if err == nil {
		err = f.Rebuild(spec)
	}
	if err != nil {
		m.fail(err)
		m.form = nil
		return
	}
	m.warnAccess(f)
	f.SetProblems(nil)
	f.MarkSaved()
	m.form.opened = f.Values()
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
	m.openDialog(dialogLeaveForm, kit.DialogSpec{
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
		m.dropNote()
		then := m.leaving
		m.leaving, m.projects.dialog, m.form = nil, nil, nil
		m.closeAccessForm()
		return then()
	case actBack:
		m.leaving, m.projects.dialog = nil, nil
	}
	return nil
}

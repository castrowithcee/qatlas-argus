package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// fieldAccessID shows the ID of the access, which nobody changes.
const fieldAccessID kit.FieldID = "id"

// accessFields are the fields of the form of a Git access. The ID of a field is the name the core gives the
// setting, so a refusal finds its field.
var accessFields = []struct {
	setting     string
	label, hint kit.TextID
}{
	{core.GitAccessName, textFieldAccessName, textHintAccessName},
	{core.GitAccessComment, textFieldAccessComment, textHintAccessComment},
	{core.GitAccessServer, textFieldAccessServer, textHintAccessServer},
	{core.GitAccessPaths, textFieldAccessPaths, textHintAccessPaths},
	{core.GitAccessHelper, textFieldAccessHelper, textHintAccessHelper},
	{core.GitAccessAddress, textFieldAccessAddress, textHintAccessAddress},
	{core.GitAccessUser, textFieldAccessUser, textHintAccessUser},
	{core.GitAccessExpires, textFieldAccessExpires, textHintAccessExpires},
}

// openAccessForm shows the form of the access with the ID in place of the list; an empty ID adds one.
func (m *model) openAccessForm(id string) {
	m.access.editing, m.access.editID, m.form, m.zone = true, id, nil, kit.ZoneRows
	m.hush()
}

func (m *model) closeAccessForm() {
	if m.access.editing {
		m.access.editing, m.access.editID, m.form = false, "", nil
	}
}

func accessText(a core.GitAccess, setting string) string {
	switch setting {
	case core.GitAccessName:
		return a.Name
	case core.GitAccessComment:
		return a.Comment
	case core.GitAccessServer:
		return a.Server
	case core.GitAccessPaths:
		return strings.Join(a.Paths, ", ")
	case core.GitAccessHelper:
		return a.Helper
	case core.GitAccessAddress:
		return a.Address
	case core.GitAccessUser:
		return a.User
	}
	return a.Expires
}

func (m *model) accessSpec() (kit.FormSpec, error) {
	lead, a := textAccessNewLead, core.GitAccess{}
	var fields []kit.FormField
	if m.access.editID != "" {
		var err error
		if a, err = m.store.FindGitAccess(context.Background(), m.access.editID); err != nil {
			return kit.FormSpec{}, err
		}
		lead = textAccessEditLead
		fields = append(fields, kit.FormField{ID: fieldAccessID, Kind: kit.FieldReadOnly, Label: textFieldAccessID,
			Value: kit.FormValue{Text: a.ID}})
	}
	for _, f := range accessFields {
		fields = append(fields, kit.FormField{ID: kit.FieldID(f.setting), Kind: kit.FieldText, Label: f.label, Hint: f.hint,
			Value: kit.FormValue{Text: accessText(a, f.setting)}})
	}
	return formSpec(lead, fields), nil
}

// saveAccess adds or changes the access through the core, which refuses a value with its own message, and goes
// back to the list.
func (m *model) saveAccess(v map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	ctx := context.Background()
	text := func(setting string) string { return typed(v, setting) }
	paths := strings.FieldsFunc(text(core.GitAccessPaths), func(r rune) bool { return r == ',' })
	a := core.GitAccess{Name: text(core.GitAccessName), Comment: text(core.GitAccessComment), Server: text(core.GitAccessServer),
		Paths: paths, Helper: text(core.GitAccessHelper), Address: text(core.GitAccessAddress), User: text(core.GitAccessUser),
		Expires: text(core.GitAccessExpires)}
	var err error
	if id := m.access.editID; id == "" {
		a, err = m.store.AddGitAccess(ctx, a)
	} else {
		a, err = m.store.ChangeGitAccess(ctx, id, core.GitAccessChange{Name: &a.Name, Comment: &a.Comment, Server: &a.Server,
			Paths: &paths, Helper: &a.Helper, Address: &a.Address, User: &a.User, Expires: &a.Expires})
	}
	if err != nil {
		return nil, err
	}
	// What a check found holds for the old settings.
	delete(m.access.checks, a.ID)
	clear(m.access.projects)
	m.closeAccessForm()
	m.reloadAccesses()
	m.access.list.Select(kit.ItemID(a.ID))
	m.say(kit.MessageResult, m.text.Lookup(textAccessSaved, a.Name))
	return nil, nil
}

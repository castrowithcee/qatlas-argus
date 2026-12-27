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
	{core.GitAccessSource, textFieldAccessSource, textHintAccessSource},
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
		field := kit.FormField{ID: kit.FieldID(f.setting), Kind: kit.FieldText, Label: f.label, Hint: f.hint,
			Value: kit.FormValue{Text: accessText(a, f.setting)}}
		if f.setting == core.GitAccessSource {
			field = pick(field.ID, f.label, f.hint, []kit.Choice{labelled(string(core.GitSourceHelper), textAccessSourceHelper),
				labelled(string(core.GitSourceVault), textAccessSourceVault)}, accessSource(a))
		}
		fields = append(fields, field)
		if f.setting == core.GitAccessHelper && a.Source == core.GitSourceVault {
			token, err := m.accessTokenChoice(a)
			if err != nil {
				return kit.FormSpec{}, err
			}
			fields = append(fields, token)
		}
	}
	return formSpec(lead, fields), nil
}

// accessSource is the source of the access, a credential helper for a new one.
func accessSource(a core.GitAccess) string {
	if a.Source == "" {
		return string(core.GitSourceHelper)
	}
	return string(a.Source)
}

// saveAccess adds or changes the access through the core, which refuses a value with its own message, and goes
// back to the list.
func (m *model) saveAccess(v map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	text := func(setting string) string { return typed(v, setting) }
	paths := strings.FieldsFunc(text(core.GitAccessPaths), func(r rune) bool { return r == ',' })
	source := core.GitSource(v[core.GitAccessSource].Choice)
	a := core.GitAccess{Name: text(core.GitAccessName), Comment: text(core.GitAccessComment), Server: text(core.GitAccessServer),
		Paths: paths, Source: source, Helper: text(core.GitAccessHelper), Address: text(core.GitAccessAddress),
		User: text(core.GitAccessUser), Expires: text(core.GitAccessExpires)}
	// What was typed as helper does not count with a token in the vault.
	if source == core.GitSourceVault {
		a.Helper = ""
	}
	change := core.GitAccessChange{Name: &a.Name, Comment: &a.Comment, Server: &a.Server, Paths: &paths, Source: &source,
		Helper: &a.Helper, Address: &a.Address, User: &a.User, Expires: &a.Expires}
	saved, err := m.saveAccessChange(m.access.editID, a, change, v[fieldTokenAction].Choice)
	if err != nil {
		return nil, err
	}
	m.accessSaved(saved)
	return nil, nil
}

package tui

import (
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// The fields of the page General. All but the tooltips are those of uiprefs.
const (
	fieldTheme      = uiprefs.FieldTheme
	fieldLanguage   = uiprefs.FieldLanguage
	fieldStart      = uiprefs.FieldStart
	fieldMouse      = uiprefs.FieldMouse
	fieldRightClick = uiprefs.FieldRightClick
	fieldIcons      = uiprefs.FieldIcons
	fieldRelease    = uiprefs.FieldReleaseCheck

	fieldTooltips kit.FieldID = "tooltips"

	choiceOn  = uiprefs.ChoiceOn
	choiceOff = uiprefs.ChoiceOff
)

func onOff(on bool) kit.ChoiceID {
	if on {
		return choiceOn
	}
	return choiceOff
}

func pick(id kit.FieldID, label, hint kit.TextID, choices []kit.Choice, value string) kit.FormField {
	return kit.FormField{ID: id, Kind: kit.FieldChoice, Label: label, Hint: hint, Choices: choices,
		Value: kit.FormValue{Choice: kit.ChoiceID(value)}}
}

func labelled(id string, label kit.TextID) kit.Choice {
	return kit.Choice{ID: kit.ChoiceID(id), Label: label}
}

// generalSettings are the settings of the page General as uiprefs offers them.
func (m *model) generalSettings() uiprefs.Settings {
	return uiprefs.Settings{Schema: m.schema, Areas: kitAreas(m.areas)}
}

// generalSpec is the form of the page General, filled with the settings in force. Its changes apply at once.
func (m *model) generalSpec() (kit.FormSpec, error) {
	fields, err := m.generalSettings().Fields(m.prefs)
	if err != nil {
		return kit.FormSpec{}, err
	}
	// The footer is not a setting of this program.
	fields = slices.DeleteFunc(fields, func(f kit.FormField) bool { return f.ID == uiprefs.FieldFooter })
	tooltips := pick(fieldTooltips, textFieldTooltips, textHintTooltips,
		[]kit.Choice{labelled(string(choiceOn), kit.TextValueOn), labelled(string(choiceOff), kit.TextValueOff)},
		string(onOff(!m.tooltip.Off)))
	after := slices.IndexFunc(fields, func(f kit.FormField) bool { return f.ID == fieldRightClick })
	spec := formSpec(textGeneralLead, slices.Insert(fields, after+1, tooltips))
	spec.Keys.Save, spec.Buttons, spec.Apply = "", nil, m.applyGeneral
	return spec, nil
}

// applyGeneral writes one changed setting and puts it in force, but for the start page, which only the next start
// reads. Nothing changes unless the file was written.
func (m *model) applyGeneral(id kit.FieldID, v kit.FormValue) []kit.FormProblem {
	next, tooltips := m.prefs, !m.tooltip.Off
	if id == fieldTooltips {
		tooltips = v.Choice == choiceOn
	} else {
		var problems []kit.FormProblem
		if next, problems = m.generalSettings().TakeOne(next, id, v, m.text); len(problems) > 0 {
			return problems
		}
	}
	schema := m.schema
	schema.WriteKeys = maps.Clone(schema.WriteKeys)
	schema.WriteKeys[tooltipsKey] = tooltips
	if err := uiprefs.Save(uiprefs.Path(m.dir), next, schema); err != nil {
		return []kit.FormProblem{{Field: id, Cause: err.Error(), NextStep: m.text.Lookup(textGeneralFix)}}
	}
	prev := m.prefs
	m.prefs, m.schema = next, schema
	m.clicks.NoRightClick, m.tooltip.Off = !next.RightClick, !tooltips
	if next.Theme != prev.Theme {
		m.restyle()
		if m.themes.AsksTerminalColors(next.Theme, m.profile) {
			m.applied = tea.Batch(tea.RequestForegroundColor, tea.RequestBackgroundColor)
		}
	}
	if next.Language != prev.Language {
		// The new texts close the form; it opens again at the same field.
		if err := m.rebuildText(); err != nil {
			m.fail(err)
		} else if f := m.currentForm(); f != nil {
			f.Focus(id)
		}
	}
	m.applied = tea.Batch(m.applied, m.updateBackground())
	return nil
}

package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// The fields of the page General; the values of the mouse are the two ends of a boolean.
const (
	fieldTheme    kit.FieldID = "theme"
	fieldLanguage kit.FieldID = "language"
	fieldStart    kit.FieldID = "start"
	fieldMouse    kit.FieldID = "mouse"
	fieldIcons    kit.FieldID = "icons"
	fieldFooter   kit.FieldID = "footer"
	fieldRelease  kit.FieldID = "release_check"

	choiceOn  kit.ChoiceID = "on"
	choiceOff kit.ChoiceID = "off"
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

// generalSpec is the form of the page General, filled with the settings in force.
func (m *model) generalSpec() (kit.FormSpec, error) {
	p := m.prefs
	var themes, starts []kit.Choice
	for _, name := range m.themes.Names() {
		// A theme name is a proper name; the catalog has no text for it.
		themes = append(themes, kit.Choice{ID: kit.ChoiceID(name), Text: name})
	}
	for _, a := range m.areas {
		starts = append(starts, labelled(string(a.ID), a.Title))
	}
	return formSpec(textGeneralLead, []kit.FormField{
		pick(fieldTheme, textFieldTheme, textHintTheme, themes, p.Theme),
		pick(fieldLanguage, textFieldLanguage, textHintLanguage, []kit.Choice{labelled(uiprefs.LanguageEnglish, textLangEnglish),
			labelled(uiprefs.LanguageGerman, textLangGerman), labelled(uiprefs.LanguageSystem, textLangSystem)}, p.Language),
		pick(fieldStart, textFieldStart, textHintStart, starts, p.Start),
		pick(fieldMouse, textFieldMouse, textHintMouse, []kit.Choice{labelled(string(choiceOn), textMouseOn),
			labelled(string(choiceOff), textMouseOff)}, string(onOff(p.MouseEnabled))),
		pick(fieldIcons, textFieldIcons, textHintIcons, []kit.Choice{labelled(uiprefs.IconsUnicode, textIconsUnicode),
			labelled(uiprefs.IconsNerdFont, textIconsNerdFont), labelled(uiprefs.IconsNone, textIconsNone)}, p.Icons),
		pick(fieldFooter, textFieldFooter, textHintFooter, []kit.Choice{labelled("1", textFooterOne), labelled("2", textFooterTwo)},
			strconv.Itoa(max(p.FooterRows, 1))),
		pick(fieldRelease, textFieldRelease, textHintRelease, []kit.Choice{labelled(string(choiceOn), kit.TextValueOn),
			labelled(string(choiceOff), kit.TextValueOff)}, string(onOff(p.ReleaseCheck))),
	}), nil
}

// saveGeneral writes the settings and puts them in force at once, but for the start page, which only the next
// start reads. Nothing changes unless the file was written.
func (m *model) saveGeneral(v map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	choice := func(id kit.FieldID) string { return string(v[id].Choice) }
	next := m.prefs
	next.Theme, next.Language, next.Start, next.Icons = choice(fieldTheme), choice(fieldLanguage), choice(fieldStart), choice(fieldIcons)
	next.MouseEnabled = v[fieldMouse].Choice == choiceOn
	next.FooterRows, _ = strconv.Atoi(choice(fieldFooter))
	next.ReleaseCheck = v[fieldRelease].Choice == choiceOn
	if err := uiprefs.Save(uiprefs.Path(m.dir), next, m.schema); err != nil {
		return nil, err
	}
	prev := m.prefs
	m.prefs = next
	var cmd tea.Cmd
	if next.Theme != prev.Theme {
		m.restyle()
		if m.themes.AsksTerminalColors(next.Theme, m.profile) {
			cmd = tea.Batch(tea.RequestForegroundColor, tea.RequestBackgroundColor)
		}
	}
	if next.Language != prev.Language {
		if err := m.rebuildText(); err != nil {
			return nil, err
		}
	}
	cmd = tea.Batch(cmd, m.updateBackground())
	saved := textSettingsSaved
	if next.Start != prev.Start {
		saved = textSettingsStart
	}
	m.message = &kit.Message{Kind: kit.MessageResult, Text: m.text.Lookup(saved)}
	return cmd, nil
}

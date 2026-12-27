package tui

import (
	"context"
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// sectionOffload and the two choices of the settings of a project, whose values hold the lists under the
// names the core gives them.
const (
	sectionOffload    kit.SectionID = "offload"
	fieldPatternsMode kit.FieldID   = "offload_patterns_mode"
	fieldOrderMode    kit.FieldID   = "offload_order_mode"

	modeInherit kit.ChoiceID = "inherit"
	modeNever   kit.ChoiceID = "never"
	modeOwn     kit.ChoiceID = "own"
)

// patternWords and orderWords put the lists into words; the own machine reads as such.
func (m *model) patternWords(list []string) string {
	if len(list) == 0 {
		return m.text.Lookup(textNothing)
	}
	return strings.Join(list, ", ")
}

func (m *model) orderWords(order []string) string {
	if len(order) == 0 {
		return m.text.Lookup(textNothing)
	}
	words := slices.Clone(order)
	for i, n := range words {
		if n == core.LocalMachine {
			words[i] = m.text.Lookup(textThisMachine)
		}
	}
	return strings.Join(words, ", ")
}

// offloadSpec is the form of the page Offload: the setting of this machine.
func (m *model) offloadSpec() (kit.FormSpec, error) {
	ctx := context.Background()
	o, err := m.store.Offload(ctx)
	if err != nil {
		return kit.FormSpec{}, err
	}
	hosts, err := m.store.Hosts(ctx)
	if err != nil {
		return kit.FormSpec{}, err
	}
	names := make([]string, len(hosts))
	for i, h := range hosts {
		names[i] = h.Name
	}
	inTurn := m.text.Lookup(textOffloadNoMachine)
	if len(o.Order) > 0 {
		inTurn = m.orderWords(o.Order)
	}
	readOnly := func(id kit.FieldID, label kit.TextID, value string) kit.FormField {
		return kit.FormField{ID: id, Kind: kit.FieldReadOnly, Label: label, Value: kit.FormValue{Text: value}}
	}
	fields := []kit.FormField{
		{ID: core.SettingOffloadPatterns, Kind: kit.FieldText, Label: textFieldOffloadPattern, Hint: textHintOffloadPattern,
			Value: kit.FormValue{Text: strings.Join(o.Patterns, ",")}},
		{ID: core.SettingOffloadOrder, Kind: kit.FieldText, Label: textFieldOffloadOrder, Hint: textHintOffloadOrder,
			Value: kit.FormValue{Text: strings.Join(o.Order, ",")}},
		readOnly("offload_in_turn", textFieldOffloadInTurn, inTurn),
		readOnly("offload_hosts", textFieldOffloadHosts, m.patternWords(names)),
	}
	return formSpec(textOffloadLead, fields), nil
}

// saveOffload writes the values that were changed; the core refuses a value at its field.
func (m *model) saveOffload(v map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	var c core.OffloadChange
	if now := typed(v, core.SettingOffloadPatterns); now != typed(m.form.opened, core.SettingOffloadPatterns) {
		c.Patterns = &now
	}
	if now := typed(v, core.SettingOffloadOrder); now != typed(m.form.opened, core.SettingOffloadOrder) {
		c.Order = &now
	}
	if _, err := m.store.SetOffload(context.Background(), c); err != nil {
		return nil, err
	}
	m.say(kit.MessageResult, m.text.Lookup(textOffloadSaved))
	return nil, nil
}

// projectOffloadFields are the deviation of a project: for each value a choice between inheriting (with the
// inherited value in words), never offloading and its own value, and the field of that value.
func (m *model) projectOffloadFields(ctx context.Context, p core.Project) ([]kit.FormField, error) {
	device, err := m.store.Offload(ctx)
	if err != nil {
		return nil, err
	}
	mode := func(id kit.FieldID, label, hint kit.TextID, value kit.ChoiceID, choices ...kit.Choice) kit.FormField {
		return kit.FormField{ID: id, Section: sectionOffload, Kind: kit.FieldChoice, Label: label, Hint: hint, Choices: choices,
			Value: kit.FormValue{Choice: value}}
	}
	text := func(id string, label, hint kit.TextID, value string) kit.FormField {
		return kit.FormField{ID: kit.FieldID(id), Section: sectionOffload, Kind: kit.FieldText, Label: label, Hint: hint,
			Value: kit.FormValue{Text: value}}
	}
	inherit := func(words string) kit.Choice {
		return kit.Choice{ID: modeInherit, Text: m.text.Lookup(textModeInherit, words)}
	}
	own := labelled(string(modeOwn), textModeOwn)
	patterns, patternsMode := "", modeInherit
	if l := p.Offload.Patterns; l != nil {
		patterns, patternsMode = strings.Join(*l, ","), modeOwn
		if len(*l) == 0 {
			patternsMode = modeNever
		}
	}
	order, orderMode := "", modeInherit
	if l := p.Offload.Order; l != nil {
		order, orderMode = strings.Join(*l, ","), modeOwn
	}
	return []kit.FormField{
		mode(fieldPatternsMode, textFieldPatternsMode, textHintPatternsMode, patternsMode,
			inherit(m.patternWords(device.Patterns)), labelled(string(modeNever), textModeNever), own),
		text(core.SettingOffloadPatterns, textFieldOwnPatterns, textHintOffloadPattern, patterns),
		mode(fieldOrderMode, textFieldOrderMode, textHintOrderMode, orderMode, inherit(m.orderWords(device.Order)), own),
		text(core.SettingOffloadOrder, textFieldOwnOrder, textHintOrderMode, order),
	}, nil
}

// offloadChange names the deviation where it differs between was and now. A typed value without the choice
// of an own one is refused, so it is never dropped unnoticed.
func (m *model) offloadChange(c *core.ProjectChange, now, was map[kit.FieldID]kit.FormValue) error {
	for _, f := range []struct {
		mode    kit.FieldID
		setting string
		value   **string
		inherit *bool
	}{
		{fieldPatternsMode, core.SettingOffloadPatterns, &c.Offload.Patterns, &c.Offload.InheritPatterns},
		{fieldOrderMode, core.SettingOffloadOrder, &c.Offload.Order, &c.Offload.InheritOrder},
	} {
		mode, value := now[f.mode].Choice, typed(now, f.setting)
		modeChanged, valueChanged := mode != was[f.mode].Choice, value != typed(was, f.setting)
		switch {
		case mode == modeOwn && (modeChanged || valueChanged):
			*f.value = &value
		case valueChanged && !modeChanged:
			return &core.SettingError{Setting: f.setting, Err: errors.New(m.text.Lookup(textOffloadNeedsOwn))}
		case mode == modeNever && modeChanged:
			*f.value = new(string)
		case mode == modeInherit && modeChanged:
			*f.inherit = true
		}
	}
	return nil
}

// removedHost says from which orders the removed host fell, and which of them are empty now.
func (m *model) removedHost(name string, use core.HostUse) {
	if !use.Device && len(use.Projects) == 0 {
		return
	}
	var from, emptied []string
	ctx := context.Background()
	if use.Device {
		from = append(from, m.text.Lookup(textHostTakenDevice))
		if o, err := m.store.Offload(ctx); err == nil && len(o.Order) == 0 {
			emptied = append(emptied, m.text.Lookup(textHostTakenDevice))
		}
	}
	if len(use.Projects) > 0 {
		from = append(from, m.text.Lookup(textHostTakenProjects, strings.Join(use.Projects, ", ")))
		var empty []string
		for _, n := range use.Projects {
			if p, err := m.store.FindProject(ctx, n); err == nil && p.Offload.Order != nil && len(*p.Offload.Order) == 0 {
				empty = append(empty, n)
			}
		}
		if len(empty) > 0 {
			emptied = append(emptied, m.text.Lookup(textHostTakenProjects, strings.Join(empty, ", ")))
		}
	}
	msg, kind := m.text.Lookup(textHostTaken, name, strings.Join(from, ", ")), kit.MessageResult
	if len(emptied) > 0 {
		msg, kind = msg+" "+m.text.Lookup(textHostEmptied, strings.Join(emptied, ", ")), kit.MessageWarning
	}
	m.say(kind, msg)
}

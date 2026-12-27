package tui

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The rules of the automatic runs stand in the settings of a project one below the other, each in a slot of its
// own fields, and an empty slot for one more rule follows them. Emptying the fields of a slot removes its rule.

// fieldPlace is the field with the place of a rule; the core knows no setting of this name.
const fieldPlace = "watch_place"

// ruleField is the ID of a field of the slot; the first slot has the plain names of the settings.
func ruleField(setting string, slot int) string {
	if slot == 0 {
		return setting
	}
	return setting + "." + strconv.Itoa(slot+1)
}

// ruleSlots are the fields of the rules and of one more. The places show once there is a rule to come before or
// after.
func (m *model) ruleSlots(rules []core.WatchRule) []kit.FormField {
	places := make([]kit.Choice, len(rules)+1)
	for i := range places {
		n := strconv.Itoa(i + 1)
		places[i] = kit.Choice{ID: kit.ChoiceID(n), Text: n}
	}
	var fields []kit.FormField
	for slot := range places {
		r, status := core.WatchRule{}, ""
		switch {
		case slot < len(rules):
			r, status = rules[slot], m.text.Lookup(textRuleNumber, slot+1)
		case slot > 0:
			status = m.text.Lookup(textRuleNew)
		}
		for _, f := range []struct {
			setting     string
			label, hint kit.TextID
			value       string
		}{
			{core.SettingWatchBranches, textFieldBranches, textHintBranches, strings.Join(r.Branches, ",")},
			{core.SettingWatchTags, textFieldTags, textHintTags, strings.Join(r.Tags, ",")},
			{core.SettingWatchRecipe, textFieldWatchRecipe, textHintWatchRecipe, r.Recipe},
			{core.SettingWatchTarget, textFieldTarget, textHintTarget, r.Target},
		} {
			fields = append(fields, kit.FormField{ID: kit.FieldID(ruleField(f.setting, slot)), Section: sectionWatch, Kind: kit.FieldText,
				Label: f.label, Hint: f.hint, Value: kit.FormValue{Text: f.value}, Status: kit.FormStatus{Text: status, Style: kit.StyleHint}})
		}
		if len(rules) > 0 {
			fields = append(fields, kit.FormField{ID: kit.FieldID(ruleField(fieldPlace, slot)), Section: sectionWatch, Kind: kit.FieldChoice,
				Label: textFieldPlace, Hint: textHintPlace, Value: kit.FormValue{Choice: places[slot].ID}, Choices: places})
		}
	}
	return fields
}

// typedRules are the rules of the form in the order of their places, and the slot of each. A rule whose place was
// changed goes there, and the others keep their order around it.
func typedRules(v map[kit.FieldID]kit.FormValue) (rules []core.WatchRule, slots []int) {
	type moved struct{ slot, to int }
	var moves []moved
	has := func(slot int) bool { _, ok := v[kit.FieldID(ruleField(core.SettingWatchBranches, slot))]; return ok }
	bySlot := map[int]core.WatchRule{}
	for slot := 0; has(slot); slot++ {
		r := core.WatchRule{Branches: core.SplitPatterns(typed(v, ruleField(core.SettingWatchBranches, slot))),
			Tags: core.SplitPatterns(typed(v, ruleField(core.SettingWatchTags, slot))), Recipe: typed(v, ruleField(core.SettingWatchRecipe, slot)),
			Target: typed(v, ruleField(core.SettingWatchTarget, slot))}
		if r.Empty() {
			continue
		}
		bySlot[slot] = r
		place, err := strconv.Atoi(string(v[kit.FieldID(ruleField(fieldPlace, slot))].Choice))
		if err != nil || place == slot+1 {
			slots = append(slots, slot)
		} else {
			moves = append(moves, moved{slot, place - 1})
		}
	}
	slices.SortStableFunc(moves, func(a, b moved) int { return a.to - b.to })
	for _, mv := range moves {
		slots = slices.Insert(slots, min(mv.to, len(slots)), mv.slot)
	}
	for _, slot := range slots {
		rules = append(rules, bySlot[slot])
	}
	return rules, slots
}

// ruleRefusal gives the refusal of a rule the field of its slot, and words anew what names an option of the
// command line.
func (m *model) ruleRefusal(err error, slots []int) error {
	var refused *core.SettingError
	if !errors.As(err, &refused) {
		return err
	}
	out := *refused
	switch out.Setting {
	case core.SettingWatchBranches, core.SettingWatchTags, core.SettingWatchRecipe, core.SettingWatchTarget:
		if out.Rule < len(slots) {
			out.Setting = ruleField(out.Setting, slots[out.Rule])
		}
	}
	switch {
	case errors.Is(err, core.ErrWatchRecipe):
		out.Err = errors.New(m.text.Lookup(textWatchNeedsRecipe))
	case errors.Is(err, core.ErrWatchPattern):
		out.Err = errors.New(m.text.Lookup(textWatchNeedsPattern))
	}
	return &out
}

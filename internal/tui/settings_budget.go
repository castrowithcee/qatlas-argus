package tui

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// budgetFields are the fields of the page Test budget, one per setting of the core. The ID of a field is the name
// of its setting.
var budgetFields = []struct {
	setting     string
	label, hint kit.TextID
}{
	{runs.SettingRuns, textFieldRuns, textHintRuns},
	{runs.SettingCPU, textFieldCPU, textHintCPU},
	{runs.SettingMemory, textFieldMemory, textHintMemory},
	{runs.SettingTimeout, textFieldTimeout, textHintTimeout},
}

// budgetText is the value of a setting as it is typed and as the core takes it.
func budgetText(b runs.Budget, setting string) string {
	switch setting {
	case runs.SettingRuns:
		return strconv.Itoa(b.MaxRuns)
	case runs.SettingCPU:
		return strconv.Itoa(b.CPUPercent)
	case runs.SettingMemory:
		return strconv.Itoa(b.MemoryMB)
	}
	return whole(b.Timeout)
}

// budgetShown is a setting as a sentence names it, with its unit and 0 as no limit.
func (m *model) budgetShown(b runs.Budget, setting string) string {
	switch setting {
	case runs.SettingCPU:
		return m.limitText(b.CPUPercent, "%")
	case runs.SettingMemory:
		return m.limitText(b.MemoryMB, " MB")
	}
	return budgetText(b, setting)
}

// budgetSpec is the form of the page Test budget. The budget is that of this device, read from its own store
// whatever source the tests use, and the standard stands beside each value.
func (m *model) budgetSpec() (kit.FormSpec, error) {
	info, err := m.local.Budget(context.Background())
	if err != nil {
		return kit.FormSpec{}, err
	}
	std := m.standard()
	var fields []kit.FormField
	for _, f := range budgetFields {
		fields = append(fields, kit.FormField{ID: kit.FieldID(f.setting), Kind: kit.FieldText, Label: f.label, Hint: f.hint,
			Value:  kit.FormValue{Text: budgetText(info.Budget, f.setting)},
			Status: kit.FormStatus{Text: m.text.Lookup(textBudgetDefault, m.budgetShown(std, f.setting)), Style: kit.StyleHint}})
	}
	return formSpec(textBudgetLead, fields), nil
}

// saveBudget writes the settings that were changed, in one step through the core, which refuses a value with its
// own message. A setting that was not touched stays at its standard.
func (m *model) saveBudget(v map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	ctx := context.Background()
	info, err := m.local.Budget(ctx)
	if err != nil {
		return nil, err
	}
	changes := map[string]string{}
	for _, f := range budgetFields {
		if typed := strings.TrimSpace(v[kit.FieldID(f.setting)].Text); typed != budgetText(info.Budget, f.setting) {
			changes[f.setting] = typed
		}
	}
	if _, err := m.local.SetBudget(ctx, changes); err != nil {
		return nil, err
	}
	m.message = &kit.Message{Kind: kit.MessageResult, Text: m.text.Lookup(textBudgetSaved)}
	return nil, nil
}

package tui

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// The sections of the settings of a project.
const (
	sectionTests  kit.SectionID = "tests"
	sectionWatch  kit.SectionID = "watch"
	sectionLimits kit.SectionID = "limits"
)

// projectFields are the fields of the settings of a project but for the rules of the
// automatic runs and the limits. The ID of a field is the name the
// core gives the setting, so a refusal finds its field; std is what an empty field means, if it means a value.
var projectFields = []struct {
	setting     string
	section     kit.SectionID
	label, hint kit.TextID
	std         string
}{
	{core.SettingJUnit, sectionTests, textFieldJUnit, textHintJUnit, ""},
	{core.SettingRemote, sectionTests, textFieldRemote, textHintRemote, core.DefaultRemote},
	{core.SettingStatusCommand, sectionTests, textFieldStatus, textHintStatus, ""},
	{core.SettingPorts, sectionTests, textFieldPorts, textHintPorts, "0"},
	{core.SettingCleanupRecipe, sectionTests, textFieldCleanup, textHintCleanup, ""},
	{core.SettingWatchInterval, sectionWatch, textFieldInterval, textHintInterval, strconv.Itoa(core.DefaultWatchInterval)},
}

// ruleLabels are the labels of the fields of the limits, one per rule of the code check.
var ruleLabels = map[string]kit.TextID{
	code.RuleLinesCode: textRuleLinesCode, code.RuleLinesTest: textRuleLinesTest, code.RuleLinesMarkdown: textRuleLinesMarkdown,
	code.RuleLinesOther: textRuleLinesOther, code.RuleCommentRatio: textRuleCommentRatio,
	code.RuleCommentBlock: textRuleCommentBlock, code.RuleFuncLines: textRuleFuncLines, code.RuleFuncComplex: textRuleFuncComplex,
}

// projectText is a setting of a project as its field shows it.
func projectText(p core.Project, setting string) string {
	switch setting {
	case core.SettingJUnit:
		return p.JUnit
	case core.SettingRemote:
		return p.Remote
	case core.SettingStatusCommand:
		return p.StatusCommand
	case core.SettingCleanupRecipe:
		return p.CleanupRecipe
	case core.SettingPorts:
		if p.Ports == 0 {
			return ""
		}
		return strconv.Itoa(p.Ports)
	}
	return strconv.Itoa(p.Watch.Interval)
}

// projectSpec is the form of the settings of the open project, read from what is stored. The field of a limit the
// project does not set is empty, with the default beside it.
func (m *model) projectSpec() (kit.FormSpec, error) {
	ctx := context.Background()
	o, _ := m.opened()
	p, err := m.store.FindProject(ctx, o.Name)
	if err != nil {
		return kit.FormSpec{}, err
	}
	limits, err := code.ReadLimits(ctx, m.store, p)
	if err != nil {
		return kit.FormSpec{}, err
	}
	var fields []kit.FormField
	add := func(id string, section kit.SectionID, label, hint kit.TextID, value, status string) {
		fields = append(fields, kit.FormField{ID: kit.FieldID(id), Section: section, Kind: kit.FieldText, Label: label, Hint: hint,
			Value: kit.FormValue{Text: value}, Status: kit.FormStatus{Text: status, Style: kit.StyleHint}})
	}
	fields = append(fields, m.ruleSlots(p.Watch.Rules)...)
	for _, f := range projectFields {
		status := ""
		if f.std != "" {
			status = m.text.Lookup(textBudgetDefault, f.std)
		}
		add(f.setting, f.section, f.label, f.hint, projectText(p, f.setting), status)
		if f.setting == core.SettingRemote {
			access, err := m.accessSlots(ctx, p)
			if err != nil {
				return kit.FormSpec{}, err
			}
			fields = append(fields, access...)
		}
		if f.setting == core.SettingStatusCommand {
			q := pick(kit.FieldID(core.SettingStatusQueued), textFieldStatusQueued, textHintStatusQueued,
				[]kit.Choice{labelled(string(choiceOn), kit.TextValueOn), labelled(string(choiceOff), kit.TextValueOff)},
				string(onOff(p.StatusQueued)))
			q.Section = sectionTests
			fields = append(fields, q)
			again := pick(kit.FieldID(core.SettingRepeatFailed), textFieldRepeat, textHintRepeatFailed,
				[]kit.Choice{labelled(string(choiceOn), kit.TextValueOn), labelled(string(choiceOff), kit.TextValueOff)},
				string(onOff(p.RepeatFailed)))
			again.Section = sectionTests
			fields = append(fields, again)
		}
	}
	fields = append(fields, kit.FormField{ID: core.SettingWatchCancelRunning, Section: sectionWatch, Kind: kit.FieldChoice,
		Label: textFieldCancelRunning, Hint: textHintCancelRunning, Value: kit.FormValue{Choice: onOff(p.Watch.CancelRunning)},
		Choices: []kit.Choice{labelled(string(choiceOn), kit.TextValueOn), labelled(string(choiceOff), kit.TextValueOff)}})
	for i, r := range code.Rules {
		value := ""
		if s := limits.Settings[i]; s.Origin == code.OriginProject {
			value = s.Limit.String()
		}
		add(r.Name, sectionLimits, ruleLabels[r.Name], textHintRule, value, m.text.Lookup(textRuleDefault, r.Default, r.Name))
	}
	return m.sectioned(ctx, p, fields)
}

// sectioned adds the deviation of the offload to the fields and puts all of them under their sections.
func (m *model) sectioned(ctx context.Context, p core.Project, fields []kit.FormField) (kit.FormSpec, error) {
	offload, err := m.projectOffloadFields(ctx, p)
	if err != nil {
		return kit.FormSpec{}, err
	}
	spec := formSpec("", append(fields, offload...))
	spec.Sections = []kit.FormSection{{ID: sectionTests, Title: textAreaTests}, {ID: sectionOffload, Title: textTabOffload},
		{ID: sectionWatch, Title: textSectionWatch}, {ID: sectionLimits, Title: textSectionLimits}}
	return spec, nil
}

// saveProject writes what differs from the values the form opened with, all in one step or nothing. A setting
// that was not touched is not named, as naming a pattern makes the next query note the refs again.
func (m *model) saveProject(now map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	change, slots, err := m.projectChange(now, m.form.opened)
	if err != nil {
		return nil, err
	}
	limits := changedLimits(now, m.form.opened)
	ctx, id := context.Background(), m.projects.open
	err = m.store.ChangeProject(ctx, id, change, func(tx core.Tx) error { return code.SetLimits(ctx, tx, id, limits) })
	if err != nil {
		return nil, m.ruleRefusal(err, slots)
	}
	m.reloadProjects()
	m.say(kit.MessageResult, m.text.Lookup(textSettingsSaved))
	return nil, nil
}

func typed(v map[kit.FieldID]kit.FormValue, setting string) string {
	return strings.TrimSpace(v[kit.FieldID(setting)].Text)
}

// projectChange names the settings whose value differs between was and now; other blanks are no difference. slots
// are the places in the form of the rules it names.
func (m *model) projectChange(now, was map[kit.FieldID]kit.FormValue) (c core.ProjectChange, slots []int, err error) {
	changed := func(setting string) *string {
		if v := typed(now, setting); v != typed(was, setting) {
			return &v
		}
		return nil
	}
	c = core.ProjectChange{JUnit: changed(core.SettingJUnit), Remote: changed(core.SettingRemote),
		StatusCommand: changed(core.SettingStatusCommand), CleanupRecipe: changed(core.SettingCleanupRecipe)}
	if id := kit.FieldID(core.SettingStatusQueued); now[id].Choice != was[id].Choice {
		on := now[id].Choice == choiceOn
		c.StatusQueued = &on
	}
	if id := kit.FieldID(core.SettingRepeatFailed); now[id].Choice != was[id].Choice {
		on := now[id].Choice == choiceOn
		c.RepeatFailed = &on
	}
	if id := kit.FieldID(core.SettingGitAccess); now[id].Choice != was[id].Choice {
		ref := ""
		if now[id].Choice != choiceAccessAuto {
			ref = string(now[id].Choice)
		}
		c.GitAccess = &ref
	}
	if v := changed(core.SettingPorts); v != nil {
		n, err := 0, error(nil)
		if *v != "" {
			n, err = strconv.Atoi(*v)
		}
		if err != nil {
			return c, nil, &core.SettingError{Setting: core.SettingPorts, Err: errors.New(m.text.Lookup(textPortsNumber))}
		}
		c.Ports = &n
	}
	if err := m.offloadChange(&c, now, was); err != nil {
		return c, nil, err
	}
	rules, slots := typedRules(now)
	if before, _ := typedRules(was); !reflect.DeepEqual(rules, before) {
		c.Watch.Rules = &rules
	}
	if v := changed(core.SettingWatchInterval); v != nil {
		seconds, err := core.DefaultWatchInterval, error(nil)
		if *v != "" {
			seconds, err = strconv.Atoi(*v)
		}
		if err != nil {
			return c, nil, &core.SettingError{Setting: core.SettingWatchInterval, Err: errors.New(m.text.Lookup(textWatchSeconds))}
		}
		c.Watch.Interval = &seconds
	}
	if now[core.SettingWatchCancelRunning].Choice != was[core.SettingWatchCancelRunning].Choice {
		on := now[core.SettingWatchCancelRunning].Choice == choiceOn
		c.Watch.CancelRunning = &on
	}
	return c, slots, nil
}

// changedLimits are the limits whose value differs between was and now, as the core takes them. An empty field
// and the value of the default itself both give the rule back to the default.
func changedLimits(now, was map[kit.FieldID]kit.FormValue) map[string]string {
	out := map[string]string{}
	for _, r := range code.Rules {
		v := typed(now, r.Name)
		if v == typed(was, r.Name) {
			continue
		}
		if l, err := code.ParseLimit(r, v); v == "" || err == nil && l == r.Default {
			v = code.ValueDefault
		}
		out[r.Name] = v
	}
	return out
}

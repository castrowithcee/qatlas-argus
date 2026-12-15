package tui

import (
	"context"
	"errors"
	"slices"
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

// projectFields are the fields of the settings of a project but for the limits. The ID of a field is the name the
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
	{core.SettingWatchBranches, sectionWatch, textFieldBranches, textHintBranches, ""},
	{core.SettingWatchTags, sectionWatch, textFieldTags, textHintTags, ""},
	{core.SettingWatchRecipe, sectionWatch, textFieldWatchRecipe, textHintWatchRecipe, ""},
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
	case core.SettingWatchBranches:
		return strings.Join(p.Watch.Branches, ",")
	case core.SettingWatchTags:
		return strings.Join(p.Watch.Tags, ",")
	case core.SettingWatchRecipe:
		return p.Watch.Recipe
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
	for _, f := range projectFields {
		status := ""
		if f.std != "" {
			status = m.text.Lookup(textBudgetDefault, f.std)
		}
		add(f.setting, f.section, f.label, f.hint, projectText(p, f.setting), status)
	}
	for i, r := range code.Rules {
		value := ""
		if s := limits.Settings[i]; s.Origin == code.OriginProject {
			value = s.Limit.String()
		}
		add(r.Name, sectionLimits, ruleLabels[r.Name], textHintRule, value, m.text.Lookup(textRuleDefault, r.Default, r.Name))
	}
	spec := formSpec("", fields)
	spec.Sections = []kit.FormSection{{ID: sectionTests, Title: textAreaTests}, {ID: sectionWatch, Title: textSectionWatch},
		{ID: sectionLimits, Title: textSectionLimits}}
	return spec, nil
}

// saveProject writes what differs from the values the form opened with, all in one step or nothing. A setting
// that was not touched is not named, as naming a pattern makes the next query note the refs again.
func (m *model) saveProject(now map[kit.FieldID]kit.FormValue) (tea.Cmd, error) {
	change, err := m.projectChange(now, m.form.opened)
	if err != nil {
		return nil, err
	}
	limits := changedLimits(now, m.form.opened)
	ctx, id := context.Background(), m.projects.open
	err = m.store.ChangeProject(ctx, id, change, func(tx core.Tx) error { return code.SetLimits(ctx, tx, id, limits) })
	if errors.Is(err, core.ErrWatchRecipe) {
		// The text of the core names an option of the command line.
		err = &core.SettingError{Setting: core.SettingWatchRecipe, Err: errors.New(m.text.Lookup(textWatchNeedsRecipe))}
	}
	if err != nil {
		return nil, err
	}
	m.reloadProjects()
	m.message = &kit.Message{Kind: kit.MessageResult, Text: m.text.Lookup(textSettingsSaved)}
	return nil, nil
}

func typed(v map[kit.FieldID]kit.FormValue, setting string) string {
	return strings.TrimSpace(v[kit.FieldID(setting)].Text)
}

// projectChange names the settings whose value differs between was and now; other blanks are no difference.
func (m *model) projectChange(now, was map[kit.FieldID]kit.FormValue) (core.ProjectChange, error) {
	changed := func(setting string) *string {
		if v := typed(now, setting); v != typed(was, setting) {
			return &v
		}
		return nil
	}
	patterns := func(setting string) *string {
		if slices.Equal(core.SplitPatterns(typed(now, setting)), core.SplitPatterns(typed(was, setting))) {
			return nil
		}
		return changed(setting)
	}
	c := core.ProjectChange{JUnit: changed(core.SettingJUnit), Remote: changed(core.SettingRemote),
		StatusCommand: changed(core.SettingStatusCommand), Watch: core.WatchChange{Branches: patterns(core.SettingWatchBranches),
			Tags: patterns(core.SettingWatchTags), Recipe: changed(core.SettingWatchRecipe)}}
	if v := changed(core.SettingWatchInterval); v != nil {
		seconds, err := core.DefaultWatchInterval, error(nil)
		if *v != "" {
			seconds, err = strconv.Atoi(*v)
		}
		if err != nil {
			return c, &core.SettingError{Setting: core.SettingWatchInterval, Err: errors.New(m.text.Lookup(textWatchSeconds))}
		}
		c.Watch.Interval = &seconds
	}
	return c, nil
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

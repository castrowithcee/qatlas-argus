package tui

import (
	"context"
	"reflect"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The fields of a project about its Git access: the assignment, which one applies now and what a check found.
const (
	fieldAccessNow   kit.FieldID  = "git_access_now"
	fieldAccessReach kit.FieldID  = "git_access_reach"
	choiceAccessAuto kit.ChoiceID = "auto"
)

// accessSlots are the fields of the Git access in the settings of a project. A check marks each access it tried
// in the list of values, so one of those that reach the project can be assigned.
func (m *model) accessSlots(ctx context.Context, p core.Project) ([]kit.FormField, error) {
	all, err := m.store.GitAccesses(ctx)
	if err != nil {
		return nil, err
	}
	m.access.all = all
	g, err := m.store.GitAccessFor(ctx, p)
	if err != nil {
		return nil, err
	}
	check := m.access.projects[p.ID]
	reached := map[string]kit.TextID{}
	if check != nil {
		for _, r := range check.reach {
			reached[r.Access.ID] = textAccessChoiceFails
			if r.Reached {
				reached[r.Access.ID] = textAccessChoiceReaches
			}
		}
	}
	choices := []kit.Choice{labelled(string(choiceAccessAuto), textAccessAuto)}
	value := choiceAccessAuto
	for _, a := range all {
		text := a.Name
		if mark, ok := reached[a.ID]; ok {
			text = m.text.Lookup(mark, a.Name)
		}
		choices = append(choices, kit.Choice{ID: kit.ChoiceID(a.ID), Text: text})
		if a.ID == p.GitAccess {
			value = kit.ChoiceID(a.ID)
		}
	}
	fields := []kit.FormField{
		{ID: core.SettingGitAccess, Section: sectionTests, Kind: kit.FieldChoice, Label: textFieldAccess, Hint: textHintAccess,
			Choices: choices, Value: kit.FormValue{Choice: value}},
		{ID: fieldAccessNow, Section: sectionTests, Kind: kit.FieldReadOnly, Label: textFieldAccessNow,
			Value: kit.FormValue{Text: m.accessNow(g)}},
	}
	if check != nil {
		fields = append(fields, kit.FormField{ID: fieldAccessReach, Section: sectionTests, Kind: kit.FieldReadOnly,
			Label: textFieldAccessReach, Value: kit.FormValue{Text: m.accessReach(check)}})
	}
	return fields, nil
}

// accessNow says which access applies to the project and why.
func (m *model) accessNow(g core.GitSelection) string {
	switch g.State {
	case core.GitAccessAssigned:
		return m.text.Lookup(textAccessAssigned, g.Access.Name)
	case core.GitAccessMatched:
		if g.Path == "" {
			return m.text.Lookup(textAccessMatchesServer, g.Access.Name, g.Server)
		}
		return m.text.Lookup(textAccessMatchesPath, g.Access.Name, g.Path, g.Server)
	case core.GitAccessAmbiguous, core.GitAccessUnusable:
		return m.text.Lookup(textAccessNobody)
	}
	if g.Server == "" {
		return m.text.Lookup(textAccessNoServer)
	}
	return m.text.Lookup(textAccessNoMatch, g.Server+"/"+g.Repository)
}

// accessProblem says why the remote of a project is not reached with its choice, with the way out; empty where
// nothing is wrong.
func (m *model) accessProblem(g core.GitSelection) string {
	switch {
	case g.State == core.GitAccessAmbiguous:
		names := make([]string, len(g.Candidates))
		for i, a := range g.Candidates {
			names[i] = a.Label()
		}
		return m.text.Lookup(textAccessAmbiguous, strings.Join(names, ", "))
	case g.State != core.GitAccessUnusable:
		return ""
	case g.Access.Name == "":
		return m.text.Lookup(textAccessMissing)
	case g.Server == "":
		return m.text.Lookup(textAccessRemoteless, g.Access.Name)
	}
	return m.text.Lookup(textAccessElsewhere, g.Access.Name, g.Access.Server, g.Server)
}

func (m *model) accessReach(c *accessCheck) string {
	switch {
	case !c.done:
		return m.text.Lookup(textAccessChecking)
	case c.err != nil:
		return c.err.Error()
	case len(c.reach) == 0:
		return m.text.Lookup(textAccessNoneOnServer)
	}
	var names []string
	for _, r := range c.reach {
		if r.Reached {
			names = append(names, r.Access.Name)
		}
	}
	if len(names) == 0 {
		return m.text.Lookup(textAccessNoneReaches)
	}
	return strings.Join(names, ", ")
}

// warnAccess puts the problem of the choice of the open project under its field.
func (m *model) warnAccess(f *kit.Form) {
	o, ok := m.opened()
	if !ok || m.page() != onOptions {
		return
	}
	ctx := context.Background()
	p, err := m.store.FindProject(ctx, o.Name)
	if err != nil {
		return
	}
	g, err := m.store.GitAccessFor(ctx, p)
	if err != nil {
		return
	}
	var warnings []kit.FormWarning
	if problem := m.accessProblem(g); problem != "" {
		warnings = []kit.FormWarning{{Field: core.SettingGitAccess, Text: problem}}
	}
	f.SetWarnings(warnings)
}

// refreshProjectForm shows what a check found in the open form of a project, and keeps what was typed there.
func (m *model) refreshProjectForm() {
	if m.page() != onOptions || m.form == nil || m.form.page != onOptions {
		return
	}
	spec, err := m.projectSpec()
	if err != nil {
		m.fail(err)
		return
	}
	now := m.form.form.Values()
	for i, f := range spec.Fields {
		if v, ok := now[f.ID]; ok && f.Kind != kit.FieldReadOnly && !reflect.DeepEqual(v, m.form.opened[f.ID]) {
			spec.Fields[i].Value = v
		}
	}
	if err := m.form.form.Rebuild(spec); err != nil {
		m.fail(err)
		return
	}
	m.warnAccess(m.form.form)
}

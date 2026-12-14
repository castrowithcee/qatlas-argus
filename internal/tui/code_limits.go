package tui

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// The dialogs of the check view; they come after the dialogs of the area Tests.
const (
	limitDialog    = junitDialog + 1
	exceptDialog   = limitDialog + 1
	unexceptDialog = exceptDialog + 1
	freezeDialog   = unexceptDialog + 1
	statusDialog   = freezeDialog + 1
)

// toggleCheck switches between the files and the check; the check leaves the history.
func (m *model) toggleCheck() {
	c := m.code.check
	c.on = !c.on
	m.code.hist.on = false
	if c.on {
		m.reloadCode()
	}
}

// checkAction runs a key of the check view.
func (m *model) checkAction(action kit.ActionID) {
	switch action {
	case actBack:
		m.code.check.on = false
	case actLimit:
		m.openLimit()
	case actException:
		m.openException()
	case actRemove:
		m.openUnexcept()
	case actFreeze:
		m.openFreeze()
	case actLower:
		m.lowerFrozen()
	default:
		m.code.check.list.Act(action)
	}
}

func (m *model) openLimitDialog(kind int, title, question kit.TextID, answer kit.TextID, value string, suggest func(string) []kit.Suggestion) {
	m.openDialog(kit.DialogSpec{
		Title: title, Question: m.text.Lookup(question, strings.Join(code.RuleNames, ", ")),
		Input:   &kit.DialogInput{Value: value, Suggest: suggest},
		Answers: []kit.Answer{{Action: actEnter, Label: answer}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown, Complete: actNext, SuggestUp: actSuggestUp,
			SuggestDown: actSuggestDown},
	}, "")
	m.projects.testDialog = kind
}

// openLimit asks for a rule and its limit.
func (m *model) openLimit() {
	suggest := func(typed string) []kit.Suggestion {
		var out []kit.Suggestion
		for _, name := range code.RuleNames {
			if !strings.Contains(typed, " ") && strings.HasPrefix(name, typed) {
				out = append(out, kit.Suggestion{Text: name})
			}
		}
		return out
	}
	m.openLimitDialog(limitDialog, textLimitTitle, textLimitQuestion, textAnswerChange, "", suggest)
}

// openException asks for the exception of the marked violation: file, rule, limit and reason.
func (m *model) openException() {
	prefill := ""
	if v, ok := m.markedViolation(); ok {
		prefill = v.Path + " " + v.Rule + " "
	}
	m.openLimitDialog(exceptDialog, textExceptTitle, textExceptQuestion, textAnswerAdd, prefill, nil)
}

// openUnexcept asks for the exception to remove, with the existing ones as suggestions.
func (m *model) openUnexcept() {
	suggest := func(typed string) []kit.Suggestion {
		var out []kit.Suggestion
		for _, e := range m.code.check.limits.Exceptions {
			if s := e.Path + " " + e.Rule; strings.HasPrefix(s, typed) {
				out = append(out, kit.Suggestion{Text: s})
			}
		}
		return out
	}
	m.openLimitDialog(unexceptDialog, textUnexceptTitle, textUnexceptQuestion, textAnswerRemove, "", suggest)
}

// openFreeze asks before it freezes, as only lowering changes the list afterwards.
func (m *model) openFreeze() {
	m.openDialog(kit.DialogSpec{
		Title: textFreezeTitle, Question: m.text.Lookup(textFreezeQuestion), Consequence: m.text.Lookup(textFreezeConsequence),
		Answers: []kit.Answer{{Action: actConfirm, Label: textAnswerFreeze}, {Action: actBack, Label: textAnswerCancel}},
		Default: actBack, CloseOutside: actBack,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, "")
	m.projects.testDialog = freezeDialog
}

// lowerFrozen lowers the frozen list and says what changed.
func (m *model) lowerFrozen() {
	o, ok := m.marked()
	if !ok {
		return
	}
	_, n, err := code.Lower(context.Background(), m.store, o.Project)
	if err != nil {
		m.fail(err)
		return
	}
	m.reloadCode()
	m.message = &kit.Message{Kind: kit.MessageResult, Text: m.text.Lookup(textLowered, n.Lowered, n.Removed)}
}

// limitAnswer acts on the answer to a dialog of the check view; a refusal stays in the dialog.
func (m *model) limitAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	switch answer {
	case actBack:
	case actEnter, actConfirm:
		if err := m.applyLimits(pv.testDialog, pv.dialog); err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		m.reloadCode()
	default:
		return nil
	}
	pv.dialog, pv.testDialog = nil, noTestDialog
	return nil
}

// applyLimits hands the answer of a dialog to the core, which refuses what is no valid limit.
func (m *model) applyLimits(kind int, d *kit.Dialog) error {
	o, ok := m.marked()
	if !ok {
		return nil
	}
	ctx, s := context.Background(), m.store
	var err error
	if kind == freezeDialog {
		_, err = code.Freeze(ctx, s, o.Project)
		return err
	}
	// shortcut: the fields are split at spaces, so a path with a space cannot be typed; use the command line then.
	f := strings.Fields(d.Value())
	switch {
	case kind == limitDialog && len(f) == 2:
		_, err = code.SetLimit(ctx, s, o.Project, f[0], f[1])
	case kind == exceptDialog && len(f) >= 3:
		_, err = code.AddException(ctx, s, o.Project, f[0], f[1], f[2], strings.Join(f[3:], " "))
	case kind == unexceptDialog && (len(f) == 1 || len(f) == 2):
		_, err = code.RemoveException(ctx, s, o.Project, f[0], strings.Join(f[1:], ""))
	default:
		err = errors.New(m.text.Lookup(usageTexts[kind]))
	}
	return err
}

var usageTexts = map[int]kit.TextID{limitDialog: textLimitUsage, exceptDialog: textExceptUsage, unexceptDialog: textUnexceptUsage}

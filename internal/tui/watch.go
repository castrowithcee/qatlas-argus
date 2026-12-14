package tui

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

const watchDialog = statusDialog + 1

// watchNone stands for an empty list of patterns in the line of the dialog.
const watchNone = "-"

func joinOrNone(list []string) string {
	if len(list) == 0 {
		return watchNone
	}
	return strings.Join(list, ",")
}

// watchLine is the setting as the dialog shows and reads it: branches, tags, recipe and interval.
func watchLine(w core.Watch) string {
	return joinOrNone(w.Branches) + " " + joinOrNone(w.Tags) + " " + joinOrNone(strings.Fields(w.Recipe)) + " " + strconv.Itoa(watchInterval(w))
}

// watchInterval is the interval of the setting, the default while none is set.
func watchInterval(w core.Watch) int {
	if w.Interval == 0 {
		return core.DefaultWatchInterval
	}
	return w.Interval
}

// openWatch asks for the automatic runs of the marked project.
func (m *model) openWatch() {
	o, ok := m.marked()
	if !ok || m.test != nil {
		return
	}
	m.openDialog(kit.DialogSpec{
		Title: textWatchTitle, Question: m.text.Lookup(textWatchQuestion, o.Name), Input: &kit.DialogInput{Value: watchLine(o.Watch)},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerSave}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter,
		Keys:    kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}, "")
	m.projects.testDialog = watchDialog
}

// watchChange reads the line of the dialog; only what differs from the current setting is changed, as changing a
// pattern makes the next query note the refs again.
func watchChange(line string, cur core.Watch) (core.WatchChange, bool) {
	f := strings.Fields(line)
	if len(f) != 4 {
		return core.WatchChange{}, false
	}
	interval, err := strconv.Atoi(f[3])
	if err != nil {
		return core.WatchChange{}, false
	}
	var c core.WatchChange
	differs := func(v string, was []string) *string {
		if v == watchNone {
			v = ""
		}
		if v == strings.Join(was, ",") {
			return nil
		}
		return &v
	}
	c.Branches, c.Tags = differs(f[0], cur.Branches), differs(f[1], cur.Tags)
	c.Recipe = differs(f[2], []string{cur.Recipe})
	if interval != cur.Interval {
		c.Interval = &interval
	}
	return c, true
}

// watchAnswer acts on the answer to the dialog of the automatic runs; a refused value stays in the dialog.
func (m *model) watchAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	if answer == actEnter {
		o, _ := m.marked()
		c, ok := watchChange(pv.dialog.Value(), o.Watch)
		if !ok {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: m.text.Lookup(textWatchFormat)})
			return nil
		}
		if _, err := m.store.SetWatch(context.Background(), o.Name, c); err != nil {
			pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: err.Error()})
			return nil
		}
		m.reloadProjects()
	} else if answer != actBack {
		return nil
	}
	pv.dialog, pv.testDialog = nil, noTestDialog
	return nil
}

// watchLines describes the automatic runs of a project in its detail; nothing while they are not set.
func (m *model) watchLines(w core.Watch) []string {
	var lines []string
	if w.On() {
		lines = append(lines, m.text.Lookup(textDetailWatch, joinOrNone(w.Branches), joinOrNone(w.Tags), w.Recipe, watchInterval(w)))
	}
	if w.Error != "" {
		lines = append(lines, m.text.Lookup(textDetailWatchError, w.Error))
	}
	return lines
}

package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// accessCheck is one check of an access against its projects, or of the accesses against one project. It asks the
// servers in the background.
type accessCheck struct {
	done  bool
	reach []core.GitAccessReach
	err   error
}

// accessCheckedMsg ends a check. It belongs to what it was started for, and is dropped where the map of checks
// holds another or none by now.
type accessCheckedMsg struct {
	checks map[string]*accessCheck
	key    string
	check  *accessCheck
	reach  []core.GitAccessReach
	err    error
}

// checkTarget is what the check of the open page acts on: the marked access, or the open project.
func (m *model) checkTarget() (checks map[string]*accessCheck, key, ref string, ok bool) {
	switch {
	case m.onAccessList():
		a, marked := m.markedAccess()
		return m.access.checks, a.ID, a.ID, marked
	case m.page() == onOptions:
		o, open := m.opened()
		return m.access.projects, o.ID, o.Name, open && len(m.access.all) > 0
	}
	return nil, "", "", false
}

// canCheck reports whether a check can start: there is something to check, and none of it is under way.
func (m *model) canCheck() bool {
	checks, key, _, ok := m.checkTarget()
	return ok && (checks[key] == nil || checks[key].done)
}

// checkAccess starts the check of the open page.
func (m *model) checkAccess() tea.Cmd {
	if !m.canCheck() {
		return nil
	}
	checks, key, ref, _ := m.checkTarget()
	c := &accessCheck{}
	checks[key] = c
	// The context ends with the interface, so no question to a server outlives it.
	ctx, store, forProject := m.dash.ctx, m.store, m.page() == onOptions
	m.refreshProjectForm()
	return func() tea.Msg {
		msg := accessCheckedMsg{checks: checks, key: key, check: c}
		if forProject {
			msg.reach, msg.err = store.CheckProjectGitAccess(ctx, ref)
		} else {
			msg.reach, msg.err = store.CheckGitAccess(ctx, ref)
		}
		return msg
	}
}

// accessChecked keeps what a check found. What was not reached stays among the messages too.
func (m *model) accessChecked(msg accessCheckedMsg) {
	c := msg.check
	if msg.checks[msg.key] != c {
		return
	}
	c.done, c.reach, c.err = true, msg.reach, msg.err
	reached := 0
	for _, r := range c.reach {
		if r.Reached {
			reached++
		} else {
			m.keep(kit.MessageWarning, r.Project.Name+": "+r.Problem)
		}
	}
	switch {
	case c.err != nil:
		m.fail(c.err)
	default:
		m.say(kit.MessageResult, m.text.Lookup(textAccessChecked, reached, len(c.reach)))
	}
	m.refreshProjectForm()
}

// accessCheckLines say what the last check of an access found, project by project.
func (m *model) accessCheckLines(id string) []string {
	c := m.access.checks[id]
	switch {
	case c == nil:
		return nil
	case !c.done:
		return []string{m.text.Lookup(textAccessChecking)}
	case c.err != nil:
		return []string{c.err.Error()}
	case len(c.reach) == 0:
		return []string{m.text.Lookup(textAccessNoProject)}
	}
	var lines []string
	for _, r := range c.reach {
		switch {
		case !r.Reached:
			lines = append(lines, m.text.Lookup(textAccessNotReached, r.Project.Name, r.Problem))
		case r.Used:
			lines = append(lines, m.text.Lookup(textAccessReachedUsed, r.Project.Name))
		default:
			lines = append(lines, m.text.Lookup(textAccessReached, r.Project.Name))
		}
	}
	return lines
}

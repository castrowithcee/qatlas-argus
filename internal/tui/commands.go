package tui

import (
	"context"
	"strconv"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The command line names the pages, the projects and the actions. A command runs through what a key or a click
// does, so it asks what they ask and does no more than they do. The pages and the open project come from the
// areas and the store, never from a list of their own.

// The commands that only the command line has: the steps of the service of this device. The dialog of the
// service offers them under the actions of its answers.
const (
	cmdServiceInstall kit.ActionID = "cmd.service.install"
	cmdServiceStart   kit.ActionID = "cmd.service.start"
	cmdServiceStop    kit.ActionID = "cmd.service.stop"
	cmdServiceRestart kit.ActionID = "cmd.service.restart"
	cmdServiceRemove  kit.ActionID = "cmd.service.remove"
)

// projectTab marks the tab of a command that opens a project, so no project takes the effect of another command.
const projectTab = "project:"

// commandRows are the commands of the actions, in the order of the list.
var commandRows = []struct {
	action     kit.ActionID
	name, desc kit.TextID
}{
	{actAdd, textCmdAddName, textCmdAddDesc},
	{actStart, textCmdStartName, textCmdStartDesc},
	{actCancel, textCmdCancelName, textCmdCancelDesc},
	{actCheck, textCmdCheckName, textCmdCheckDesc},
	{cmdServiceInstall, textCmdInstallName, textCmdInstallDesc},
	{cmdServiceStart, textCmdSStartName, textCmdSStartDesc},
	{cmdServiceStop, textCmdSStopName, textCmdSStopDesc},
	{cmdServiceRestart, textCmdSRestartName, textCmdSRestartDesc},
	{cmdServiceRemove, textCmdSRemoveName, textCmdSRemoveDesc},
}

// commandWord is text in the form command names take: lower case, printable, words separated by one blank. What
// no name may hold becomes a blank, so a project name never keeps the line from opening.
func commandWord(text string) string {
	words := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) || unicode.IsUpper(r) {
			return ' '
		}
		return r
	}, strings.ToLower(text))
	return strings.Join(strings.Fields(words), " ")
}

// commands are the commands in the language of the interface: the pages, the actions, then the projects.
func (m *model) commands() []kit.Command {
	var cmds []kit.Command
	for _, a := range m.areas {
		title := m.text.Lookup(a.Title)
		cmds = append(cmds, kit.Command{Name: commandWord(title), Kind: kit.CommandGo, Description: textCmdArea,
			DescriptionArgs: []any{title}, Area: a.ID, Available: kit.Always})
		for _, t := range a.Tabs {
			tab := m.text.Lookup(t.Title)
			cmds = append(cmds, kit.Command{Name: commandWord(title + " " + tab), Kind: kit.CommandGo, Description: textCmdTab,
				DescriptionArgs: []any{tab, title}, Area: a.ID, Tab: t.ID, Available: kit.Always})
		}
		for _, t := range a.entry {
			tab := m.text.Lookup(t.Title)
			cmds = append(cmds, kit.Command{Name: commandWord(title + " " + tab), Kind: kit.CommandGo, Description: textCmdEntry,
				DescriptionArgs: []any{tab}, Area: a.ID, Tab: t.ID, Available: m.projectOpen})
		}
	}
	for _, r := range commandRows {
		cmds = append(cmds, kit.Command{Name: commandWord(m.text.Lookup(r.name)), Kind: kit.CommandDo, Description: r.desc,
			Action: r.action, Available: m.commandAvailable(r.action)})
	}
	return append(cmds, m.projectCommands()...)
}

// projectCommands open each registered project under a name with the word for project in front, which no other
// command begins with. Names that read alike after the cleaning of commandWord get a number, so all stay reachable.
func (m *model) projectCommands() []kit.Command {
	all, err := m.store.Projects(context.Background())
	if err != nil {
		m.fail(err)
		return nil
	}
	word := commandWord(m.text.Lookup(textCmdProject))
	taken := map[string]bool{}
	var cmds []kit.Command
	for _, p := range all {
		base := strings.TrimSpace(word + " " + commandWord(p.Name))
		name := base
		for n := 2; taken[name]; n++ {
			name = base + " " + strconv.Itoa(n)
		}
		taken[name] = true
		cmds = append(cmds, kit.Command{Name: name, Kind: kit.CommandGo, Description: textCmdProjectDesc,
			DescriptionArgs: []any{p.Name}, Area: areaProjects, Tab: kit.TabID(projectTab + p.ID), Available: kit.Always})
	}
	return cmds
}

// projectOpen is the availability of the pages of an open project.
func (m *model) projectOpen(kit.Context) (bool, string) {
	if m.projects.open != "" {
		return true, ""
	}
	return false, m.text.Lookup(textCmdOpenProject)
}

// commandAvailable says where a command of an action acts and why it does not elsewhere. Adding a project and the
// service act from every page and go to their own page; the others act where their key does.
func (m *model) commandAvailable(id kit.ActionID) func(kit.Context) (bool, string) {
	return func(kit.Context) (bool, string) {
		var reason string
		switch id {
		case actAdd:
			return true, ""
		case actStart:
			reason = m.startReason()
		case actCancel:
			reason = m.cancelReason()
		case actCheck:
			reason = m.text.Lookup(textCmdCheckWhere)
		default:
			reason = m.serviceReason(id)
			return reason == "", reason
		}
		return m.can(id), reason
	}
}

// startReason says where a test starts and what hinders it here.
func (m *model) startReason() string {
	rec, marked := m.markedRecipe()
	inRecipes := m.area == areaProjects && m.projects.open != "" && m.tab == tabRecipes
	switch {
	case inRecipes && marked && m.shownTest() == nil && m.startBlocked(rec) != "":
		return m.startBlocked(rec)
	case m.test != nil && m.test.handle != nil:
		return m.text.Lookup(textTestBusy, m.test.run.Recipe, m.test.run.Project)
	case m.area == areaTests:
		return m.text.Lookup(textCmdStartTests)
	case inRecipes && m.shownTest() != nil:
		return m.text.Lookup(textCmdTestShown)
	case inRecipes:
		return m.text.Lookup(textCmdMarkRecipe)
	}
	return m.text.Lookup(textCmdStartWhere)
}

// cancelReason says where a test cancels.
func (m *model) cancelReason() string {
	switch {
	case m.test != nil && m.test.handle != nil && m.shownTest() == nil:
		return m.text.Lookup(textTestBusy, m.test.run.Recipe, m.test.run.Project)
	case m.area == areaTests && m.host != "":
		return m.text.Lookup(textCmdCancelMark)
	}
	return m.text.Lookup(textCmdCancelWhere)
}

// serviceReason says why a step of the service is not possible now; empty where it is. It reads the state the
// dialog of the service reads, so a command offers what the dialog offers.
func (m *model) serviceReason(step kit.ActionID) string {
	v := &m.hosts.service
	st := v.status
	switch {
	case v.ops == nil:
		return m.text.Lookup(textCmdServiceUnsupported)
	case !v.checked:
		return m.text.Lookup(textCmdServiceUnread)
	case v.err != nil:
		return m.text.Lookup(textCmdServiceError, v.err.Error())
	case step == cmdServiceStart && st.Running:
		return m.text.Lookup(textCmdServiceRuns)
	case step == cmdServiceStart && !st.Installed:
		return m.text.Lookup(textCmdServiceNotSet)
	case (step == cmdServiceStop || step == cmdServiceRestart) && !st.Running:
		return m.text.Lookup(textCmdServiceDown)
	case step == cmdServiceRemove && !st.Installed && !st.Running:
		return m.text.Lookup(textCmdServiceNotSet)
	}
	return ""
}

// openCommands opens the command line on the page it is called from.
func (m *model) openCommands() {
	line, err := kit.NewCommandLine(kit.CommandLineSpec{Commands: m.commands(), Keys: kit.CommandLineKeys{
		Up: actUp, Down: actDown, Next: actNext, Prev: actPrev, Enter: actEnter, Back: actBack}, CloseOutside: true},
		m.keys, m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.cmdline = line
}

// commandKey gives a key to the open command line and runs the command it chose.
func (m *model) commandKey(msg tea.KeyPressMsg) tea.Cmd {
	return m.commandDone(m.cmdline.Update(msg))
}

// commandInput gives pasted text and the wheel to the open command line; the page behind it has no use for them.
func (m *model) commandInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		if m.cmdline != nil {
			m.cmdline.Paste(msg.Content)
		}
	case tea.MouseWheelMsg:
		if m.cmdline != nil {
			return m.commandMouse(msg)
		}
	}
	return nil
}

// commandMouse gives a click or the wheel to the open command line.
func (m *model) commandMouse(msg tea.MouseMsg) tea.Cmd {
	res := m.mouse.Handle(msg)
	if res.WheelSteps != 0 {
		m.cmdline.Wheel(res.WheelSteps)
		return nil
	}
	return m.commandDone(m.cmdline.Click(res))
}

// commandDone closes the line and does what the chosen command names. The zero command is the back key.
func (m *model) commandDone(c kit.Command, done bool) tea.Cmd {
	if !done {
		return nil
	}
	m.cmdline = nil
	switch id, isProject := strings.CutPrefix(string(c.Tab), projectTab); {
	case isProject:
		return m.openProjectCommand(id)
	case c.Tab != "":
		m.setPage(c.Area, c.Tab)
	case c.Area != "":
		m.setArea(c.Area)
	case c.Action != "":
		return m.actionCommand(c.Action)
	}
	return nil
}

// actionCommand does an action as its key does, going to the page of the action first where it acts on one page.
func (m *model) actionCommand(action kit.ActionID) tea.Cmd {
	switch action {
	case actAdd:
		if m.area == areaOverview && m.can(actAdd) {
			return m.run(actAdd)
		}
		return m.goThen(onProjects, func() { m.setArea(areaProjects) }, func() tea.Cmd { return m.run(actAdd) })
	case actCheck:
		if m.code.check.on {
			m.reloadCode() // the key would leave the check
			return nil
		}
	case cmdServiceInstall:
		return m.serviceCommand(kit.Answer{Action: actAdd, Label: textServiceInstall})
	case cmdServiceStart:
		return m.serviceCommand(kit.Answer{Action: actStart, Label: textServiceStart})
	case cmdServiceStop:
		return m.serviceCommand(kit.Answer{Action: actCancel, Label: textServiceStop})
	case cmdServiceRestart:
		return m.serviceCommand(kit.Answer{Action: actRestart, Label: textServiceRestart})
	case cmdServiceRemove:
		return m.serviceCommand(kit.Answer{Action: actRemove, Label: textAnswerRemove})
	}
	return m.run(action)
}

// serviceCommand asks for a step of the service in Hosts, in the dialog its key opens, with that step alone.
func (m *model) serviceCommand(step kit.Answer) tea.Cmd {
	return m.goThen(onHosts, func() { m.setArea(areaHosts) }, func() tea.Cmd {
		m.hosts.list.Select(localItem)
		m.askService(step)
		return nil
	})
}

// openProjectCommand opens the page of a project.
func (m *model) openProjectCommand(id string) tea.Cmd {
	return m.goThen(onProjects, func() { m.setArea(areaProjects) }, func() tea.Cmd {
		if _, ok := m.overviewOf(id); !ok {
			m.reloadProjects()
		}
		if _, ok := m.overviewOf(id); !ok {
			m.message = &kit.Message{Kind: kit.MessageWarning, Text: m.text.Lookup(textCmdProjectGone)}
			return nil
		}
		m.projects.list.Select(kit.ItemID(id))
		m.openProject(id)
		return nil
	})
}

// goThen runs then on page, after move where the open page is another. A form with unsaved changes asks first,
// and then runs only after the answer to the question.
func (m *model) goThen(page string, move func(), then func() tea.Cmd) tea.Cmd {
	if page == m.page() {
		return then()
	}
	return m.leave(func() tea.Cmd {
		move()
		return then()
	})
}

// drawCommands draws the command line over the dimmed screen where it fits, else in the workspace with its keys
// in the footer; the keys and the matches take clicks in both.
func (m *model) drawCommands(spec kit.FrameSpec, screen string) (string, []kit.Target) {
	if view, targets, ok := m.cmdline.Overlay(m.styles, screen, m.width, m.height, kit.Rect{Width: m.width, Height: m.height}); ok {
		return view, targets
	}
	spec.Footer, spec.Input, spec.Message = m.cmdline.Hints(), kit.InputText, nil
	room := m.frame.Workspace(spec)
	body, targets := m.cmdline.View(m.styles, room.Width, room.Height)
	spec.Workspace = body
	view, frame := m.frame.Render(m.styles, spec)
	targets = kit.OffsetTargets(targets, room.X, room.Y)
	for _, t := range frame {
		if t.Rect.Y >= room.Y+room.Height {
			targets = append(targets, t)
		}
	}
	return view, targets
}

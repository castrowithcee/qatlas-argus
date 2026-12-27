package tui

import (
	"context"
	"strconv"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The command line names the pages, the projects and the actions. A command runs through what a key or a click
// does, so it asks what they ask and does no more than they do. The pages and the open project come from the
// areas and the store, never from a list of their own.

// cmdCheck checks the code on its tab. It stands for the command of that tab, so no second one leads there.
const cmdCheck kit.ActionID = "cmd.check"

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
	{cmdCheck, textCmdCheckName, textCmdCheckDesc},
	{actUpdate, textCmdUpdateName, textCmdUpdateDesc},
	{actInbox, textCmdMessagesName, kit.TextCommandInbox},
	{actServiceSetup, textCmdInstallName, textCmdInstallDesc},
	{actServiceStart, textCmdSStartName, textCmdSStartDesc},
	{actServiceStop, textCmdSStopName, textCmdSStopDesc},
	{actServiceRestart, textCmdSRestartName, textCmdSRestartDesc},
	{actServiceRemove, textCmdSRemoveName, textCmdSRemoveDesc},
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
			if t.ID == tabCheck {
				continue // cmdCheck leads there
			}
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
	checks := doctorview.Command()
	checks.Description = textCmdDoctorDesc // the one of the kit names repairs
	cmds = append(cmds, checks)
	cmds = append(cmds, m.vaultCommands()...)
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

// commandAvailable says where a command of an action acts and why it does not elsewhere. Adding a project, checking the
// code and the service act from every page and go to their own page; the others act where their key does.
func (m *model) commandAvailable(id kit.ActionID) func(kit.Context) (bool, string) {
	return func(kit.Context) (bool, string) {
		var reason string
		switch id {
		case actAdd, cmdCheck, actInbox:
			return true, ""
		case actStart:
			reason = m.startReason()
		case actCancel:
			reason = m.cancelReason()
		case actUpdate:
			return m.can(id), m.updateReason()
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

// serviceReason says why a step of the service is not possible now; empty where it is. The keys
// and the commands both ask it.
func (m *model) serviceReason(step kit.ActionID) string {
	v := &m.hosts.service
	st := v.status
	switch {
	case v.ops == nil:
		return m.text.Lookup(textCmdServiceUnsupported)
	case v.acting:
		return m.text.Lookup(textCmdServiceBusy)
	case step == actServiceSetup:
		return ""
	case !v.checked:
		return m.text.Lookup(textCmdServiceUnread)
	case v.err != nil:
		return m.text.Lookup(textCmdServiceError, v.err.Error())
	case step == actServiceStart && st.Running:
		return m.text.Lookup(textCmdServiceRuns)
	case (step == actServiceStop || step == actServiceRestart) && !st.Running:
		return m.text.Lookup(textCmdServiceDown)
	case (step == actServiceStart || step == actServiceRemove) && !st.Installed && !st.Running:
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
	m.windows.OpenCommandLine(line, m.runCommand).Screen(commandsScreen)
}

// runCommand does what the chosen command names.
func (m *model) runCommand(c kit.Command) tea.Cmd {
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
	case cmdCheck:
		if m.page() == onCheck {
			m.reloadCode()
		} else {
			m.setPage(areaCode, tabCheck)
		}
		return nil
	case cmdVaultAdd, cmdVaultEdit, cmdVaultReplace, cmdVaultRemove, cmdVaultUnlock, cmdVaultLock, cmdVaultLockAfter,
		cmdVaultKeepOn, cmdVaultKeepOff, cmdVaultPassphrase, cmdVaultReset, cmdVaultRecovery, cmdVaultDelete:
		return m.goThen(onVault, func() { m.setPage(areaSettings, tabVault) }, func() tea.Cmd { return m.vaultDo(action) })
	case actServiceStart, actServiceStop, actServiceRestart, actServiceSetup, actServiceRemove:
		m.hosts.doctor = nil // the steps belong to the list
		return m.goThen(onHosts, func() { m.setArea(areaHosts) }, func() tea.Cmd {
			m.hosts.list.Select(localItem)
			return m.serviceKey(action)
		})
	case doctorview.ActionOpen:
		return m.goThen(onHosts, func() { m.setArea(areaHosts) }, func() tea.Cmd {
			m.hosts.list.Select(localItem)
			return m.openDoctor()
		})
	}
	return m.run(action)
}

// openProjectCommand opens the page of a project.
func (m *model) openProjectCommand(id string) tea.Cmd {
	return m.goThen(onProjects, func() { m.setArea(areaProjects) }, func() tea.Cmd {
		if _, ok := m.overviewOf(id); !ok {
			m.reloadProjects()
		}
		if _, ok := m.overviewOf(id); !ok {
			m.say(kit.MessageWarning, m.text.Lookup(textCmdProjectGone))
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

// vaultCommands are the steps of the vault, which there are only once it exists.
func (m *model) vaultCommands() []kit.Command {
	if !m.vault.info.exists() {
		return nil
	}
	var cmds []kit.Command
	for _, step := range []kit.ActionID{cmdVaultAdd, cmdVaultEdit, cmdVaultReplace, cmdVaultRemove, cmdVaultUnlock, cmdVaultLock,
		cmdVaultLockAfter, cmdVaultKeepOn, cmdVaultKeepOff, cmdVaultPassphrase, cmdVaultReset, cmdVaultRecovery, cmdVaultDelete} {
		name := vaultRowTexts[step]
		switch step {
		case cmdVaultAdd:
			name = textCmdVaultAdd
		case cmdVaultReplace:
			name = textCmdVaultReplace
		case cmdVaultRemove:
			name = textCmdVaultRemove
		}
		cmds = append(cmds, kit.Command{Name: commandWord(m.text.Lookup(name)), Kind: kit.CommandDo, Description: textCmdVaultDesc,
			Action: step, Available: func(kit.Context) (bool, string) {
				reason := m.vaultStepReason(step)
				return reason == "", reason
			}})
	}
	return cmds
}

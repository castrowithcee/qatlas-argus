package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// The tab Git accesses of the Settings lists the Git accesses of this device over the detail of the marked one. Its
// form is in access_form.go, its checks in access_check.go and the field of a project in access_project.go.

// accessDetailRows is the least room the detail keeps below the list.
const accessDetailRows = 4

// accessView is the state of the tab. editing shows the form in place of the list, of the access editID, or of a
// new one where editID is empty.
type accessView struct {
	list    *kit.List
	all     []core.GitAccess
	editing bool
	editID  string
	// checks and projects are the last checks by access ID and by project ID.
	checks, projects map[string]*accessCheck
}

func newAccessView() *accessView {
	return &accessView{checks: map[string]*accessCheck{}, projects: map[string]*accessCheck{}}
}

func newAccessList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColName},
			{Title: textColServer},
			{Title: textColAppliesTo, Flex: true},
			{Title: textColExpires},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyAccess,
	}, m.keys, m.text)
}

// reloadAccesses reads the accesses again and shows them.
func (m *model) reloadAccesses() {
	all, err := m.store.GitAccesses(context.Background())
	if err != nil {
		m.fail(err)
		return
	}
	m.access.all = all
	m.fillAccesses()
}

func (m *model) fillAccesses() {
	v := m.access
	items := make([]kit.ListItem, len(v.all))
	for i, a := range v.all {
		items[i] = kit.ListItem{ID: kit.ItemID(a.ID), Cells: []string{kit.Escape(a.Name), kit.Escape(a.Server),
			kit.Escape(m.accessPaths(a)), m.accessExpiry(a, m.now())}}
	}
	if err := v.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

func (m *model) accessPaths(a core.GitAccess) string {
	if len(a.Paths) == 0 {
		return m.text.Lookup(textAccessWholeServer)
	}
	return strings.Join(a.Paths, ", ")
}

// accessExpiry is the last day of an access, with how close it is once it needs a look.
func (m *model) accessExpiry(a core.GitAccess, now time.Time) string {
	if !a.Expiring(now) {
		return a.Expires
	}
	return a.Expires + " (" + m.expiryWord(a, now) + ")"
}

func (m *model) expiryWord(a core.GitAccess, now time.Time) string {
	switch days, _ := a.DaysLeft(now); {
	case days < 0:
		return m.text.Lookup(textAccessExpired)
	case days == 0:
		return m.text.Lookup(textAccessExpiresToday)
	case days == 1:
		return m.text.Lookup(textAccessExpiresTomorrow)
	default:
		return m.text.Lookup(textAccessExpiresIn, days)
	}
}

// markedAccess is the access the list marks.
func (m *model) markedAccess() (core.GitAccess, bool) {
	id, ok := m.access.list.Selected()
	for _, a := range m.access.all {
		if ok && a.ID == string(id) {
			return a, true
		}
	}
	return core.GitAccess{}, false
}

// onAccessList reports whether the list of the accesses is what the page shows.
func (m *model) onAccessList() bool { return m.page() == onAccess && !m.access.editing }

// accessAction runs a key of the list.
func (m *model) accessAction(action kit.ActionID) tea.Cmd {
	if !m.onAccessList() {
		return nil
	}
	a, marked := m.markedAccess()
	switch action {
	case actAdd:
		m.openAccessForm("")
	case actEnter:
		if marked && m.zone == kit.ZoneRows {
			m.openAccessForm(a.ID)
		}
	case actRemove:
		if marked {
			m.openAccessRemove(a)
		}
	case actBack:
		m.zone = kit.ZoneSubtabs
	default:
		if m.zone != kit.ZoneRows {
			return nil
		}
		if _, moved := m.access.list.Act(action); action == actUp && !moved {
			m.zone = kit.ZoneSubtabs
		}
	}
	return nil
}

func (m *model) openAccessRemove(a core.GitAccess) {
	used, err := m.store.GitAccessProjects(context.Background(), a.ID)
	if err != nil {
		m.fail(err)
		return
	}
	server, err := vault.New(m.dir).GitTokenServer(a.ID)
	if err != nil {
		m.fail(err)
		return
	}
	consequence := m.text.Lookup(textAccessRemoveUnused)
	if len(used) > 0 {
		names := make([]string, len(used))
		for i, p := range used {
			names[i] = p.Name
		}
		consequence = m.text.Lookup(textAccessRemoveUsed, strings.Join(names, ", "))
	}
	switch {
	case server != "":
		consequence += " " + m.text.Lookup(textAccessRemoveToken)
	case a.Source != core.GitSourceVault:
		consequence += " " + m.text.Lookup(textAccessRemoveStays)
	}
	m.openDialog(dialogRemoveAccess, kit.DialogSpec{
		Title: textAccessRemoveTitle, Question: m.text.Lookup(textAccessRemoveQuestion, a.Name), Consequence: consequence,
		Answers: []kit.Answer{{Action: actConfirm, Label: textAnswerRemove}, {Action: actBack, Label: textAnswerCancel}},
		Default: actBack, Danger: actConfirm, CloseOutside: actBack, OpenedBy: actRemove,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, a.ID)
	m.projects.hostDialog = accessRemoveDialog
}

func (m *model) accessRemoveAnswer(answer kit.ActionID) {
	pv := m.projects
	switch answer {
	case actConfirm:
		m.removeAccess(pv.removing)
	case actBack:
	default:
		return
	}
	pv.dialog, pv.hostDialog = nil, noHostDialog
}

// removeAccess removes the access with the ID; with a token in the vault it first asks for the passphrase.
func (m *model) removeAccess(id string) {
	server, err := vault.New(m.dir).GitTokenServer(id)
	switch {
	case err != nil:
		m.fail(err)
	case server != "":
		m.askAccessRemoval(id)
	default:
		a, _, err := m.store.RemoveGitAccess(context.Background(), id)
		if err != nil {
			m.fail(err)
			return
		}
		m.accessRemoved(a)
	}
}

// askAccessRemoval removes the access together with its token once the passphrase is typed.
func (m *model) askAccessRemoval(id string) {
	m.secretStep(textAccessRemoveTitle, textVaultSecretsLead, nil, []kit.FormField{masked(fieldPassphrase, textFieldPassphrase)},
		func(s map[kit.FieldID][]byte) (func(context.Context, *vault.Vault) (vaultResult, error), kit.FieldID, kit.TextID) {
			return func(ctx context.Context, v *vault.Vault) (vaultResult, error) {
				a, _, err := v.RemoveGitAccess(ctx, m.store, id, s[fieldPassphrase])
				return vaultResult{after: func(m *model) { m.accessRemoved(a) }}, err
			}, "", ""
		})
}

func (m *model) accessRemoved(a core.GitAccess) {
	delete(m.access.checks, a.ID)
	clear(m.access.projects)
	m.reloadAccesses()
	m.say(kit.MessageResult, m.text.Lookup(textAccessRemoved, a.Name))
}

// settingsWorkspace draws the open tab of the Settings: the list of the Git accesses, the vault, else a form.
func (m *model) settingsWorkspace(room kit.Rect) string {
	switch {
	case m.onAccessList():
		return m.accessWorkspace(room)
	case m.page() == onVault:
		return m.vaultWorkspace(room)
	case m.page() == onData:
		return m.dataWorkspace(room)
	}
	return m.formWorkspace(room)
}

// settingsAction runs a key of a tab of the Settings that shows a list.
func (m *model) settingsAction(action kit.ActionID) tea.Cmd {
	if m.page() == onVault {
		return m.vaultAction(action)
	}
	return m.accessAction(action)
}

// accessWorkspace is the list over everything about the marked access, with the outcome of its check.
func (m *model) accessWorkspace(room kit.Rect) string {
	var detail []string
	if a, ok := m.markedAccess(); ok {
		for _, l := range m.accessLines(a) {
			detail = append(detail, kit.Wrap(kit.Escape(l), max(room.Width-2, 1))...)
		}
	}
	// The list keeps its head, its rows and the blank line above the detail.
	free := max(room.Height-len(m.access.all)-4, accessDetailRows)
	if len(detail) > free {
		detail = append(detail[:free-1], "…")
	}
	rows := m.drawList(m.access.list, room, "", max(room.Height-len(detail)-1, 3))
	return rows + "\n\n  " + strings.Join(detail, "\n  ")
}

// accessLines say everything about an access, as a person may see it, the helper and the ID included.
func (m *model) accessLines(a core.GitAccess) []string {
	lines := []string{m.text.Lookup(textDetailAccessID, a.ID), m.accessSourceLine(a)}
	for _, l := range []struct {
		text  kit.TextID
		value string
	}{{textDetailAccessComment, a.Comment}, {textDetailAccessHelper, a.Helper}, {textDetailAccessAddress, a.Address},
		{textDetailAccessUser, a.User}} {
		if l.value != "" {
			lines = append(lines, m.text.Lookup(l.text, l.value))
		}
	}
	return append(lines, m.accessCheckLines(a.ID)...)
}

package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// The tab Vault of the settings manages the vault of this device. Its state is read in the background, as reading
// it may open a vault that is kept unlocked; every step that needs the passphrase runs in the background too.
const (
	tabVault kit.TabID = "vault"
	onVault            = onSettings + "/" + string(tabVault)
	// openVault is the action of the mark in the header.
	openVault kit.ActionID = "header.vault"
)

// The steps of the vault. They have no key of their own: they are the rows of the page and the commands, and
// none of them is an action of the key table.
const (
	cmdVaultAdd        kit.ActionID = "vault.add"
	cmdVaultEdit       kit.ActionID = "vault.edit"
	cmdVaultReplace    kit.ActionID = "vault.replace"
	cmdVaultRemove     kit.ActionID = "vault.remove"
	cmdVaultUnlock     kit.ActionID = "vault.unlock"
	cmdVaultLock       kit.ActionID = "vault.lock"
	cmdVaultLockAfter  kit.ActionID = "vault.lockafter"
	cmdVaultKeepOn     kit.ActionID = "vault.keepon"
	cmdVaultKeepOff    kit.ActionID = "vault.keepoff"
	cmdVaultPassphrase kit.ActionID = "vault.passphrase"
	cmdVaultReset      kit.ActionID = "vault.reset"
	cmdVaultRecovery   kit.ActionID = "vault.recovery"
	cmdVaultDelete     kit.ActionID = "vault.delete"
)

// entryRow starts the ID of the row of an entry.
const entryRow = "entry:"

// vaultEvery is how often the state is read again; a test shortens it.
var vaultEvery = 15 * time.Second

// vaultInfo is what was read of the vault, without any secret. Its zero value means that nothing was read yet.
type vaultInfo struct {
	status   vault.Status
	entries  []vault.Entry
	projects []core.Project
	err      error
}

func (i vaultInfo) read() bool { return i.status.State != "" }

func (i vaultInfo) exists() bool {
	return i.status.State == vault.StateLocked || i.status.State == vault.StateUnlocked
}

// needed reports whether a test would miss a value: the vault is locked and an entry applies to a project.
func (i vaultInfo) needed() bool {
	return i.status.State == vault.StateLocked && slices.ContainsFunc(i.projects, func(p core.Project) bool {
		return len(vault.ForProject(i.entries, p.ID)) > 0
	})
}

// projectLabel is the name of the project, or says that it was removed.
func (i vaultInfo) projectLabel(t kit.Translator, id string) string {
	if n := slices.IndexFunc(i.projects, func(p core.Project) bool { return p.ID == id }); n >= 0 {
		return i.projects[n].Name
	}
	return t.Lookup(textVaultRemovedProject, id)
}

// entryProjects are the projects of the entry in words.
func (i vaultInfo) entryProjects(t kit.Translator, e vault.Entry) string {
	if e.All {
		return t.Lookup(textVaultAllProjects)
	}
	names := make([]string, len(e.Projects))
	for n, id := range e.Projects {
		names[n] = i.projectLabel(t, id)
	}
	return strings.Join(names, ", ")
}

// vaultView is the state of the tab Vault and of the mark in the header.
type vaultView struct {
	info vaultInfo
	// read reads the state outside the event loop; tests replace it.
	read func(context.Context) vaultInfo
	// reading is a read under way, and again asks for one more after it.
	reading, again bool
	list           *kit.List
	// filled says that the list marked its first row once.
	filled bool
	// dialog is the open form of a step.
	dialog *vaultDialog
	// work counts the changes under way; closing waits for them.
	work sync.WaitGroup
}

type (
	vaultTickMsg struct{}
	vaultReadMsg struct{ info vaultInfo }
)

func newVaultView(dir string, store *core.Store) *vaultView {
	return &vaultView{read: func(ctx context.Context) vaultInfo { return readVaultInfo(ctx, vault.New(dir), store) }}
}

func readVaultInfo(ctx context.Context, v *vault.Vault, store *core.Store) vaultInfo {
	var i vaultInfo
	var statusErr, listErr, projectErr error
	i.status, statusErr = v.Status(ctx)
	if i.status.State == "" {
		i.status.State = vault.StateAbsent
	}
	i.entries, listErr = v.Entries()
	i.projects, projectErr = store.Projects(ctx)
	i.err = errors.Join(statusErr, listErr, projectErr)
	return i
}

func vaultTick() tea.Cmd {
	return tea.Tick(vaultEvery, func(time.Time) tea.Msg { return vaultTickMsg{} })
}

// readVault reads the state in the background; a read under way is followed by one more.
func (m *model) readVault() tea.Cmd {
	v := m.vault
	if v.reading {
		v.again = true
		return nil
	}
	v.reading = true
	read := v.read
	return func() tea.Msg { return vaultReadMsg{read(context.Background())} }
}

// vaultMsg takes the messages of the vault.
func (m *model) vaultMsg(msg tea.Msg) tea.Cmd {
	v := m.vault
	switch msg := msg.(type) {
	case vaultTickMsg:
		return tea.Batch(vaultTick(), m.readVault())
	case vaultReadMsg:
		v.reading, v.info = false, msg.info
		m.fillVault()
		if v.again {
			v.again = false
			return m.readVault()
		}
	case vaultDoneMsg:
		return m.vaultDone(msg)
	}
	return nil
}

// closeVault waits for the changes under way and overwrites what an open form holds.
func (m *model) closeVault() {
	m.vault.work.Wait()
	m.wipeVaultDialog()
}

func (m *model) vaultMark() []kit.StatusMark {
	if !m.vault.info.needed() {
		return nil
	}
	return []kit.StatusMark{{Kind: kit.StatusWarn, Text: m.text.Lookup(textHeaderVault), Rank: kit.MarkBeforeNormal, Action: openVault}}
}

// vaultEntry is the entry of the marked row.
func (m *model) vaultEntry() (vault.Entry, bool) {
	id, ok := m.vault.list.Selected()
	ref, isEntry := strings.CutPrefix(string(id), entryRow)
	if !ok || !isEntry {
		return vault.Entry{}, false
	}
	for _, e := range m.vault.info.entries {
		if e.ID == ref {
			return e, true
		}
	}
	return vault.Entry{}, false
}

// vaultRow is what enter does on the marked row.
func (m *model) vaultRow() (kit.ActionID, bool) {
	id, ok := m.vault.list.Selected()
	switch {
	case !ok || !m.vault.info.exists():
		return "", false
	case strings.HasPrefix(string(id), entryRow):
		return cmdVaultEdit, true
	}
	return kit.ActionID(id), true
}

// vaultAction runs a key of the tab.
func (m *model) vaultAction(action kit.ActionID) tea.Cmd {
	if m.page() != onVault {
		return nil
	}
	switch action {
	case actEnter:
		if step, ok := m.vaultRow(); ok {
			return m.vaultDo(step)
		}
	case actAdd:
		if m.vault.info.read() {
			return m.vaultDo(cmdVaultAdd)
		}
	case actRemove:
		if _, ok := m.vaultEntry(); ok {
			return m.vaultDo(cmdVaultRemove)
		}
	case actBack:
		m.zone = kit.ZoneSubtabs
	default:
		if m.zone != kit.ZoneRows {
			return nil
		}
		if _, moved := m.vault.list.Act(action); action == actUp && !moved {
			m.zone = kit.ZoneSubtabs
		}
	}
	return nil
}

// canInVault reports whether the key does something on the tab.
func (m *model) canInVault(id kit.ActionID) bool {
	switch id {
	case actEnter:
		return m.vault.info.exists()
	case actAdd:
		return m.vault.info.read()
	case actRemove:
		_, ok := m.vaultEntry()
		return ok
	}
	return false
}

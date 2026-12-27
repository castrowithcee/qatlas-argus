package tui

import (
	"strings"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// The groups of the list of the tab.
const (
	groupVault   = "vault"
	groupEntries = "entries"
)

func newVaultList(m *model) (*kit.List, error) {
	l, err := kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColName}, {Title: textColDetails, Flex: true}},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Empty: textVaultNoEntries, Outline: true,
	}, m.keys, m.text)
	if err == nil {
		l.SetGrouped(true)
		m.vault.filled = false
	}
	return l, err
}

// vaultState is the state in words.
func (m *model) vaultState() string {
	i, t := m.vault.info, m.text
	switch {
	case i.status.State == vault.StateLocked:
		return t.Lookup(textVaultLocked)
	case i.status.KeepUnlocked:
		return t.Lookup(textVaultUnlockedKept)
	case !i.status.LocksAt.IsZero():
		return t.Lookup(textVaultUnlockedUntil, i.status.LocksAt.Format(time.TimeOnly[:5]))
	}
	return t.Lookup(textVaultUnlocked)
}

// shortDuration is the duration without its zero minutes and seconds, as a person types it.
func shortDuration(d time.Duration) string {
	text := d.String()
	if strings.HasSuffix(text, "m0s") {
		text = strings.TrimSuffix(text, "0s")
	}
	if strings.HasSuffix(text, "h0m") {
		text = strings.TrimSuffix(text, "0m")
	}
	return text
}

// vaultSteps are the rows of the vault itself: what enter does there and the value in force.
func (m *model) vaultSteps() []kit.ListItem {
	i, t := m.vault.info, m.text
	row := func(id kit.ActionID, name kit.TextID, value string) kit.ListItem {
		return kit.ListItem{ID: kit.ItemID(id), Group: groupVault, Cells: []string{t.Lookup(name), value}}
	}
	state := cmdVaultLock
	if i.status.State == vault.StateLocked {
		state = cmdVaultUnlock
	}
	keep, keepValue := cmdVaultKeepOn, textVaultNo
	if i.status.KeepUnlocked {
		keep, keepValue = cmdVaultKeepOff, textVaultYes
	}
	return []kit.ListItem{
		row(state, textVaultStatus, m.vaultState()),
		row(cmdVaultLockAfter, textVaultLockAfter, shortDuration(i.status.LockAfter)),
		row(keep, textVaultKeep, t.Lookup(keepValue)),
		row(cmdVaultPassphrase, textCmdVaultPassphrase, ""),
		row(cmdVaultReset, textCmdVaultReset, ""),
		row(cmdVaultRecovery, textCmdVaultRecovery, ""),
		row(cmdVaultDelete, textCmdVaultDelete, ""),
	}
}

// fillVault shows the rows of the vault and its entries.
func (m *model) fillVault() {
	v := m.vault
	var items []kit.ListItem
	if v.info.exists() {
		items = m.vaultSteps()
		for _, e := range v.info.entries {
			details := []string{e.Variable, v.info.entryProjects(m.text, e)}
			if e.Comment != "" {
				details = append(details, e.Comment)
			}
			items = append(items, kit.ListItem{ID: kit.ItemID(entryRow + e.ID), Group: groupEntries,
				Cells: []string{kit.Escape(e.Name), kit.Escape(strings.Join(details, "  "))}})
		}
	}
	err := v.list.SetGroups([]kit.ListGroup{{Key: groupVault, Title: m.text.Lookup(textTabVault)},
		{Key: groupEntries, Title: m.text.Lookup(textVaultEntries), Keep: v.info.exists()}})
	if err == nil {
		err = v.list.SetItems(items)
	}
	if err != nil {
		m.fail(err)
		return
	}
	// The first filling marks the state rather than the head of its group.
	if len(items) > 0 && !v.filled {
		v.filled = v.list.Select(items[0].ID)
	}
}

// vaultDetail are the lines below the list: why the vault is not open and what the marked entry is.
func (m *model) vaultDetail() []string {
	i, t := m.vault.info, m.text
	var lines []string
	if err := i.status.Problem; err != nil {
		lines = append(lines, t.Lookup(textVaultProblem, err.Error()))
	}
	if i.err != nil {
		lines = append(lines, t.Lookup(textVaultProblem, i.err.Error()))
	}
	if e, ok := m.vaultEntry(); ok {
		lines = append(lines, t.Lookup(textVaultDetailVariable, e.Variable), t.Lookup(textVaultDetailProjects, i.entryProjects(t, e)))
		if e.Comment != "" {
			lines = append(lines, t.Lookup(textVaultDetailComment, e.Comment))
		}
	}
	return lines
}

// settingsWorkspace draws the open tab of the settings.
func (m *model) settingsWorkspace(room kit.Rect) string {
	if m.page() != onVault {
		return m.formWorkspace(room)
	}
	var text kit.TextID
	switch i := m.vault.info; {
	case !i.read():
		text = textVaultReading
	case i.status.State == vault.StateAbsent:
		text = textVaultAbsent
	}
	if text != "" {
		lines := kit.Wrap(m.text.Lookup(text), room.Width)
		if err := m.vault.info.err; err != nil {
			lines = append(lines, "", m.text.Lookup(textVaultProblem, err.Error()))
		}
		return "\n" + escapeLines(lines)
	}
	detail := m.vaultDetail()
	rows := m.drawList(m.vault.list, room, "", max(room.Height-len(detail)-1, 3))
	if len(detail) == 0 {
		return rows
	}
	return rows + "\n\n" + escapeLines(detail)
}

// vaultRowTexts name what enter does on a row of the tab.
var vaultRowTexts = map[kit.ActionID]kit.TextID{
	cmdVaultEdit: textCmdVaultEdit, cmdVaultUnlock: textCmdVaultUnlock, cmdVaultLock: textCmdVaultLock,
	cmdVaultLockAfter: textCmdVaultLockAfter, cmdVaultKeepOn: textCmdVaultKeepOn, cmdVaultKeepOff: textCmdVaultKeepOff,
	cmdVaultPassphrase: textCmdVaultPassphrase, cmdVaultReset: textCmdVaultReset, cmdVaultRecovery: textCmdVaultRecovery,
	cmdVaultDelete: textCmdVaultDelete,
}

// vaultEnterText is what enter does on the tab: it steps down to the rows, and there it names the marked one.
func (m *model) vaultEnterText() pageText {
	step, ok := m.vaultRow()
	if !ok || m.zone != kit.ZoneRows {
		return pageText{explain: textExplainStepDown}
	}
	return pageText{label: vaultRowTexts[step], explain: textExplainVaultRow}
}

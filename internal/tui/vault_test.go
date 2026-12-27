package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
	"github.com/castrowithcee/qatlas-argus/internal/upgrade"
)

// Invented secrets; no screen may show one that starts like this.
const vaultSecret = "not-a-real"

// fakeVault is an invented state of the vault, shown on the tab without any process.
func fakeVault(state vault.State) vaultInfo {
	info := vaultInfo{
		status:   vault.Status{State: state, LockAfter: 12 * time.Hour},
		projects: []core.Project{{ID: "shop", Name: "shop"}},
	}
	if state == vault.StateUnlocked {
		info.status.LocksAt = time.Date(2030, 1, 2, 14, 30, 0, 0, time.Local)
	}
	if state != vault.StateAbsent {
		info.entries = []vault.Entry{
			{ID: "0123456789abcdef0123456789abcdef", Details: vault.Details{Name: "mail", Variable: "MAIL_TOKEN", All: true}},
			{ID: "fedcba9876543210fedcba9876543210", Details: vault.Details{Name: "payments", Variable: "PAY_KEY",
				Comment: "test account", Projects: []string{"shop", "gone"}}},
		}
	}
	return info
}

// showVault puts an invented state on the model and opens the tab.
func showVault(m *model, state vault.State) {
	info := fakeVault(state)
	m.vault.read = func(context.Context) vaultInfo { return info }
	m.vault.info = info
	m.fillVault()
	m.setPage(areaSettings, tabVault)
	m.zone = kit.ZoneRows
	m.refresh()
}

func TestGoldenVault(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		golden := func(name string, show func(*model)) {
			m := newStartModel(t)
			m.prefs.Language = lang.pref
			if err := m.rebuildText(); err != nil {
				t.Fatal(err)
			}
			show(m)
			m.refresh()
			checkGolden(t, name+"."+lang.code+".golden", m)
		}
		golden("vault-absent", func(m *model) { showVault(m, vault.StateAbsent) })
		golden("vault-locked", func(m *model) { showVault(m, vault.StateLocked) })
		golden("vault-unlocked", func(m *model) { showVault(m, vault.StateUnlocked) })
		golden("vault-add", func(m *model) { showVault(m, vault.StateAbsent); press(m, "n") })
		golden("vault-recovery", func(m *model) {
			showVault(m, vault.StateUnlocked)
			m.showRecoveryKey("AGE-SECRET-KEY-1INVENTEDINVENTEDINVENTEDINVENTEDINVENTEDINVENTEDINVENTED00")
		})
		golden("vault-header", func(m *model) {
			showVault(m, vault.StateLocked)
			m.setArea(areaOverview)
		})
	}
}

func TestVaultHeaderOnlyWhereNeeded(t *testing.T) {
	m := newStartModel(t)
	if marks := m.vaultMark(); len(marks) != 0 {
		t.Fatalf("a mark without a vault: %v", marks)
	}
	for _, c := range []struct {
		state vault.State
		edit  func(*vaultInfo)
		want  int
	}{
		{vault.StateAbsent, nil, 0}, {vault.StateUnlocked, nil, 0}, {vault.StateLocked, nil, 1},
		{vault.StateLocked, func(i *vaultInfo) { i.projects = nil }, 0},
		{vault.StateLocked, func(i *vaultInfo) { i.entries = nil }, 0},
		{vault.StateLocked, func(i *vaultInfo) { i.entries = i.entries[1:]; i.projects[0].ID = "other" }, 0},
	} {
		info := fakeVault(c.state)
		if c.edit != nil {
			c.edit(&info)
		}
		m.vault.info = info
		if got := len(m.vaultMark()); got != c.want {
			t.Errorf("%s: %d marks, want %d", c.state, got, c.want)
		}
	}
	m.vault.info = fakeVault(vault.StateLocked)
	m.openMark(openVault)
	if m.page() != onVault {
		t.Fatalf("the mark leads to %s", m.page())
	}
}

func TestVaultUpdateNotes(t *testing.T) {
	m := newStartModel(t)
	if notes := m.vaultUpdateNotes(upgrade.Outcome{Vault: vault.UpdateNone}); len(notes) != 0 {
		t.Fatal(notes)
	}
	notes := m.vaultUpdateNotes(upgrade.Outcome{Vault: vault.UpdateLocked, VaultErr: errors.New("invented")})
	if len(notes) != 2 || !strings.Contains(notes[0], "locked") {
		t.Fatal(notes)
	}
}

// vaultRig is a model on the tab Vault over a real vault of its own, whose process ends with the test.
func vaultRig(t *testing.T) *model {
	t.Helper()
	if runtime.GOOS != "windows" {
		// Short, as a socket path has about 100 bytes and the temporary directory of macOS takes half of them.
		root, err := os.MkdirTemp("/tmp", "qv")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(root) })
		t.Setenv("XDG_RUNTIME_DIR", root)
	}
	m := newStartModel(t)
	// The vault process gets its data directory from this.
	t.Setenv(core.DataDirEnv, m.dir)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), testwait.Scaled(time.Minute))
		defer cancel()
		if err := vault.New(m.dir).Lock(ctx); err != nil {
			t.Errorf("the vault process may still run: %v", err)
		}
	})
	m.setPage(areaSettings, tabVault)
	m.zone = kit.ZoneRows
	m.Update(m.readVault()())
	return m
}

// drive runs a command and what follows from it, without the ticks, and fails where a screen shows a secret.
func drive(t *testing.T, m *model, cmd tea.Cmd) {
	t.Helper()
	for queue := []tea.Cmd{cmd}; len(queue) > 0; queue = queue[1:] {
		if queue[0] == nil {
			continue
		}
		var msg tea.Msg
		done := make(chan tea.Msg, 1)
		go func(c tea.Cmd) { done <- c() }(queue[0])
		select {
		case msg = <-done:
		case <-time.After(testwait.Scaled(time.Minute)):
			t.Fatal("a command did not end")
		}
		switch msg := msg.(type) {
		case tea.BatchMsg:
			queue = append(queue, msg...)
		case vaultDoneMsg, vaultReadMsg:
			_, next := m.Update(msg)
			queue = append(queue, next)
			noSecret(t, m)
		}
	}
}

func noSecret(t *testing.T, m *model) {
	t.Helper()
	m.refresh()
	shown := screen(m) + m.toast.Text
	for _, e := range m.inbox.Entries() {
		shown += e.Title + e.Details
	}
	if strings.Contains(shown, vaultSecret) {
		t.Fatalf("a secret is shown:\n%s", shown)
	}
}

// fill types into the fields of the open form, one value per field in its order, and saves it.
func fill(t *testing.T, m *model, values map[kit.FieldID]string) {
	t.Helper()
	d := m.vault.dialog
	if d == nil {
		t.Fatalf("no form is open:\n%s", screen(m))
	}
	for id, value := range values {
		if !d.form.Focus(id) {
			t.Fatalf("no field %q", id)
		}
		m.Update(tea.PasteMsg{Content: value})
		noSecret(t, m)
	}
	drive(t, m, upd(m, ctrlS))
}

// step chooses a row of the tab and presses enter.
func step(t *testing.T, m *model, id kit.ActionID) {
	t.Helper()
	if !m.vault.list.Select(kit.ItemID(id)) {
		t.Fatalf("no row %q", id)
	}
	drive(t, m, upd(m, tea.KeyPressMsg{Code: tea.KeyEnter}))
}

func wantVault(t *testing.T, m *model, want vault.State) {
	t.Helper()
	if got := m.vault.info.status.State; got != want {
		t.Fatalf("state %s, want %s:\n%s", got, want, screen(m))
	}
}

const flowPass, flowValue = vaultSecret + "-passphrase", vaultSecret + "-value"

// TestVaultFlow creates a vault, keeps it unlocked, locks and unlocks it and resets its passphrase. It runs real
// vault processes and derives keys, so it is one test.
func TestVaultFlow(t *testing.T) {
	m := vaultRig(t)
	wantVault(t, m, vault.StateAbsent)
	key := createInForm(t, m)
	keepOnAndOff(t, m)
	unlockLockAndReset(t, m, key)

	// Closing a form overwrites what was typed.
	step(t, m, cmdVaultPassphrase)
	form := m.vault.dialog.form
	form.Focus(fieldPassphrase)
	m.Update(tea.PasteMsg{Content: flowPass})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.vault.dialog != nil || len(form.SecretBytes(fieldPassphrase)) != 0 {
		t.Fatal("the passphrase stays in the closed form")
	}
}

// createInForm makes the vault from the tab and returns the recovery key.
func createInForm(t *testing.T, m *model) string {
	t.Helper()

	press(m, "n")
	fill(t, m, map[kit.FieldID]string{fieldName: "mail", fieldVariable: "MAIL_TOKEN"})
	// Without a project the core refuses the details before anything secret is asked.
	if m.vault.dialog == nil || !strings.Contains(screen(m), "all projects") {
		t.Fatalf("no refusal:\n%s", screen(m))
	}
	m.vault.dialog.form.Focus(fieldFor)
	if err := m.vault.dialog.form.SetValue(fieldFor, kit.FormValue{Choice: forAllProjects}); err != nil {
		t.Fatal(err)
	}
	fill(t, m, nil)
	fill(t, m, map[kit.FieldID]string{fieldValue: flowValue + "\nsecond line", fieldNew: flowPass, fieldAgain: flowPass + "x"})
	if _, err := os.Stat(filepath.Join(m.dir, "vault")); !os.IsNotExist(err) {
		t.Fatalf("a vault with passphrases that differ: %v", err)
	}
	fill(t, m, map[kit.FieldID]string{fieldValue: flowValue, fieldNew: flowPass, fieldAgain: flowPass})
	recovery := topOf[kit.Dialog](m)
	if recovery == nil {
		t.Fatalf("no recovery key:\n%s", screen(m))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if topOf[kit.Dialog](m) != recovery {
		t.Fatal("enter closed the recovery key")
	}
	key := recoveryKeyOn(t, m)
	pressKey(m, tea.KeyEscape)
	if topOf[kit.Dialog](m) != nil {
		t.Fatal("the recovery key stays")
	}
	wantVault(t, m, vault.StateUnlocked)
	return key
}

// keepOnAndOff switches the permanently open vault on and off, which removes the machine key and locks.
func keepOnAndOff(t *testing.T, m *model) {
	t.Helper()
	machineKey := filepath.Join(m.dir, "vault-machine-key")
	step(t, m, cmdVaultKeepOn)
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass})
	if _, err := os.Stat(machineKey); err != nil {
		t.Fatal(err)
	}
	step(t, m, cmdVaultKeepOff)
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass})
	if _, err := os.Stat(machineKey); !os.IsNotExist(err) {
		t.Fatalf("the machine key is still there: %v", err)
	}
	wantVault(t, m, vault.StateLocked)
}

func unlockLockAndReset(t *testing.T, m *model, key string) {
	t.Helper()
	step(t, m, cmdVaultUnlock)
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass + "-wrong"})
	if m.vault.dialog == nil || !strings.Contains(screen(m), "Wrong passphrase") {
		t.Fatalf("no refusal in the form:\n%s", screen(m))
	}
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass})
	wantVault(t, m, vault.StateUnlocked)

	step(t, m, cmdVaultLock)
	drive(t, m, upd(m, tea.KeyPressMsg{Code: 'y', Text: "y"}))
	wantVault(t, m, vault.StateLocked)

	step(t, m, cmdVaultReset)
	fill(t, m, map[kit.FieldID]string{fieldRecovery: key, fieldNew: flowPass + "-2", fieldAgain: flowPass + "-2"})
	if m.vault.dialog != nil {
		t.Fatalf("the reset was refused:\n%s", screen(m))
	}
	step(t, m, cmdVaultUnlock)
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass + "-2"})
	wantVault(t, m, vault.StateUnlocked)
}

// recoveryKeyOn is the recovery key the dialog on the screen shows, which wraps over two lines.
func recoveryKeyOn(t *testing.T, m *model) string {
	t.Helper()
	lines := strings.Split(screen(m), "\n")
	for i, line := range lines {
		if _, rest, ok := strings.Cut(line, "AGE-SECRET-KEY-"); ok {
			head, _, _ := strings.Cut(rest, " ")
			tail := strings.Fields(strings.Split(lines[i+1], "║")[1])
			return "AGE-SECRET-KEY-" + head + strings.Join(tail, "")
		}
	}
	t.Fatalf("no recovery key on the screen:\n%s", screen(m))
	return ""
}

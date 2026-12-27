package tui

import (
	"context"
	"crypto/rand"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// accessRig is a model on the tab Git accesses with a runtime directory of its own for the vault process.
func accessRig(t *testing.T) *model {
	t.Helper()
	m := vaultRig(t)
	openSettings(m, tabAccess, kit.ZoneRows)
	return m
}

// wantAccess checks source and token of the access work and that no screen shows the token.
func wantAccess(t *testing.T, m *model, source core.GitSource, stored bool, tokens []string) {
	t.Helper()
	a, err := m.store.FindGitAccess(context.Background(), "work")
	if err != nil {
		t.Fatal(err, "\n", screen(m))
	}
	server, err := vault.New(m.dir).GitTokenServer(a.ID)
	if err != nil || a.Source != source || (server != "") != stored {
		t.Fatalf("source %s, server %q, %v:\n%s", a.Source, server, err, screen(m))
	}
	m.refresh()
	for _, token := range tokens {
		if strings.Contains(screen(m), token) {
			t.Fatalf("a token is shown:\n%s", screen(m))
		}
	}
}

// saveAndDrive saves the open form of the access and runs what follows.
func saveAndDrive(t *testing.T, m *model) {
	t.Helper()
	drive(t, m, upd(m, ctrlS))
}

func TestAGitAccessKeepsItsTokenInTheVault(t *testing.T) {
	m := accessRig(t)
	tokens := []string{rand.Text(), rand.Text()}
	press(m, "n")
	retype(t, m, core.GitAccessName, "work")
	retype(t, m, core.GitAccessServer, "git.example.com")
	choose(t, m, core.GitAccessSource, kit.ChoiceID(core.GitSourceVault))
	saveAndDrive(t, m)
	// Without a vault it asks first whether to keep it unlocked, then for the token and a new passphrase.
	drive(t, m, upd(m, ctrlS))
	fill(t, m, map[kit.FieldID]string{fieldToken: "", fieldNew: flowPass, fieldAgain: flowPass})
	if m.vault.dialog == nil || !strings.Contains(flat(m), "The token must be") {
		t.Fatalf("an empty token is taken:\n%s", screen(m))
	}
	fill(t, m, map[kit.FieldID]string{fieldToken: tokens[0], fieldNew: flowPass, fieldAgain: flowPass})
	pressKey(m, tea.KeyEscape)
	wantAccess(t, m, core.GitSourceVault, true, tokens)
	if !m.onAccessList() || !strings.Contains(flat(m), "vault, token stored") {
		t.Fatalf("not on the list:\n%s", screen(m))
	}

	enter(m)
	choose(t, m, fieldTokenAction, choiceTokenReplace)
	saveAndDrive(t, m)
	fill(t, m, map[kit.FieldID]string{fieldToken: tokens[1], fieldPassphrase: flowPass})
	wantAccess(t, m, core.GitSourceVault, true, tokens)

	enter(m)
	choose(t, m, fieldTokenAction, choiceTokenRemove)
	saveAndDrive(t, m)
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass})
	wantAccess(t, m, core.GitSourceVault, false, tokens)
	switchSourceAndRemove(t, m, tokens)
}

// switchSourceAndRemove goes on with the access, whose token was removed.
func switchSourceAndRemove(t *testing.T, m *model, tokens []string) {
	t.Helper()
	enter(m)
	choose(t, m, fieldTokenAction, choiceTokenReplace)
	saveAndDrive(t, m)
	fill(t, m, map[kit.FieldID]string{fieldToken: tokens[0], fieldPassphrase: flowPass})

	enter(m)
	choose(t, m, core.GitAccessSource, kit.ChoiceID(core.GitSourceHelper))
	retype(t, m, core.GitAccessHelper, "manager")
	saveAndDrive(t, m)
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass})
	wantAccess(t, m, core.GitSourceHelper, false, tokens)

	enter(m)
	choose(t, m, core.GitAccessSource, kit.ChoiceID(core.GitSourceVault))
	saveAndDrive(t, m)
	fill(t, m, map[kit.FieldID]string{fieldToken: tokens[1], fieldPassphrase: flowPass})
	wantAccess(t, m, core.GitSourceVault, true, tokens)

	press(m, "d")
	if !strings.Contains(flat(m), "Its token in the vault is deleted with it.") {
		t.Fatalf("no consequence:\n%s", screen(m))
	}
	press(m, "y")
	fill(t, m, map[kit.FieldID]string{fieldPassphrase: flowPass})
	if accessNames(t, m) != "" {
		t.Fatalf("not removed:\n%s", screen(m))
	}
}

func TestGoldenGitAccessToken(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		golden := func(name string, show func(*model, core.GitAccess)) {
			m := newTestModel(t)
			m.prefs.Language = lang.pref
			if err := m.rebuildText(); err != nil {
				t.Fatal(err)
			}
			a := addAccess(t, m, core.GitAccess{Name: "work"})
			// The IDs are random, and the helper goes with the token in the vault.
			id := strings.Repeat("a1", 16)
			if _, err := m.store.SQL().Exec(`UPDATE git_accesses SET id = ?, source = 'vault', helper = '' WHERE id = ?`, id, a.ID); err != nil {
				t.Fatal(err)
			}
			a.ID, a.Source = id, core.GitSourceVault
			openSettings(m, tabAccess, kit.ZoneRows)
			m.reloadAccesses()
			m.hush()
			show(m, a)
			m.refresh()
			checkGolden(t, name+"."+lang.code+".golden", m)
		}
		golden("access-vault", func(*model, core.GitAccess) {})
		golden("access-form-vault", func(m *model, _ core.GitAccess) {
			enter(m)
			focusField(t, m, fieldTokenAction)
		})
		golden("access-keep", func(m *model, a core.GitAccess) {
			if err := m.askAccessToken("", a, core.GitAccessChange{}); err != errAsking {
				t.Fatal(err)
			}
		})
		golden("access-token-new", func(m *model, a core.GitAccess) { m.accessTokenStep("", a, core.GitAccessChange{}, true, false) })
		golden("access-token", func(m *model, a core.GitAccess) { m.accessTokenStep(a.ID, a, core.GitAccessChange{}, false, false) })
		golden("access-token-remove", func(m *model, a core.GitAccess) { m.askAccessRemoval(a.ID) })
	}
}

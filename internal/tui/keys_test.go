package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/code"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
)

func ctrlKey(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl} }

// sent are the messages the commands of cmd return.
func sent(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		return []tea.Msg{msg}
	}
	var all []tea.Msg
	for _, c := range batch {
		all = append(all, sent(c)...)
	}
	return all
}

func quits(msgs []tea.Msg) bool {
	return slices.ContainsFunc(msgs, func(m tea.Msg) bool { _, ok := m.(tea.QuitMsg); return ok })
}

// copied is what the messages hand to the clipboard of the terminal.
func copied(msgs []tea.Msg) string {
	for _, msg := range msgs {
		if fmt.Sprintf("%T", msg) == "tea.setClipboardMsg" {
			return fmt.Sprint(msg)
		}
	}
	return ""
}

func TestCtrlSSavesAFormAndItsMarksGo(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "memory", "2048")
	f := m.form.form
	if !f.Changed() || m.saveBarRows() == 0 {
		t.Fatal("the change shows no bar to save")
	}
	m.Update(ctrlKey('s'))
	if info, _ := runs.ReadBudget(context.Background(), m.store); info.MemoryMB != 2048 {
		t.Fatalf("stored %+v", info)
	}
	if m.form.form != f || f.Changed() || m.saveBarRows() != 0 || f.Focused() != "memory" {
		t.Fatalf("same form %v, changed %v, focus %q:\n%s", m.form.form == f, f.Changed(), f.Focused(), screen(m))
	}
}

// What is stored may read differently than it was typed; the form shows the stored value without a mark.
func TestASavedFormTakesTheStoredValues(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "memory", " 0300 ")
	save(m)
	f := m.form.form
	if got := f.Values()["memory"].Text; got != "300" || f.Changed() {
		t.Fatalf("field %q, changed %v", got, f.Changed())
	}
}

func TestPasteReachesTheFieldOfAForm(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "memory", "")
	m.Update(tea.PasteMsg{Content: "512\n"})
	if got := m.form.form.Values()["memory"].Text; got != "512" {
		t.Fatalf("field %q", got)
	}
}

func TestCtrlCInATextFieldCopiesAndNeverQuits(t *testing.T) {
	m := newTestModel(t)
	openSettings(m, tabBudget, kit.ZoneRows)
	retype(t, m, "memory", "2048")
	if msgs := sent(upd(m, ctrlKey('c'))); quits(msgs) || copied(msgs) != "" || m.projects.dialog != nil {
		t.Fatalf("ctrl+c without a selection did %v", msgs)
	}
	m.Update(ctrlKey('a'))
	msgs := sent(upd(m, ctrlKey('c')))
	if quits(msgs) || copied(msgs) != "2048" {
		t.Fatalf("copied %q, quit %v", copied(msgs), quits(msgs))
	}
	if msgs = sent(upd(m, ctrlKey('x'))); copied(msgs) != "2048" || m.form.form.Values()["memory"].Text != "" {
		t.Fatalf("cut %q, field %q", copied(msgs), m.form.form.Values()["memory"].Text)
	}
	m.Update(ctrlKey('v'))
	m.Update(ctrlKey('z'))
	if got := m.form.form.Values()["memory"].Text; got != "" {
		t.Fatalf("undone, field %q", got)
	}
	m.Update(ctrlKey('y'))
	if got := m.form.form.Values()["memory"].Text; got != "2048" {
		t.Fatalf("redone, field %q", got)
	}
}

func TestCtrlCInADialogInputCopiesAndNeverQuits(t *testing.T) {
	m := newTestModel(t)
	openArea(m, areaHosts)
	press(m, "n")
	typeText(m, "build1")
	if msgs := sent(upd(m, ctrlKey('c'))); quits(msgs) || m.projects.dialog == nil {
		t.Fatalf("ctrl+c did %v", msgs)
	}
	m.Update(ctrlKey('a'))
	if got := copied(sent(upd(m, ctrlKey('c')))); got != "build1" {
		t.Fatalf("copied %q", got)
	}
	m.Update(ctrlKey('x'))
	m.Update(tea.PasteMsg{Content: "other"})
	m.Update(ctrlKey('z'))
	m.Update(ctrlKey('z'))
	if got := m.projects.dialog.Value(); got != "build1" {
		t.Fatalf("value %q", got)
	}
}

func TestCtrlCOutsideATextFieldQuits(t *testing.T) {
	m := newTestModel(t)
	if !quits(sent(upd(m, ctrlKey('c')))) {
		t.Fatal("ctrl+c did not quit")
	}
}

func TestDeleteAndDAskBeforeTheyRemove(t *testing.T) {
	keys := map[string]tea.KeyPressMsg{"delete": {Code: tea.KeyDelete}, "d": {Code: 'd', Text: "d"}}
	places := map[string]func(t *testing.T) *model{
		"project": func(t *testing.T) *model {
			m := newTestModel(t)
			addDir(t, m, "shop", nil)
			m.reloadProjects()
			m.zone = kit.ZoneRows
			m.refresh()
			return m
		},
		"host": func(t *testing.T) *model {
			m := newTestModel(t)
			if _, err := m.store.AddHost(context.Background(), "build1", "127.0.0.1:7001"); err != nil {
				t.Fatal(err)
			}
			openArea(m, areaHosts)
			m.reloadHosts()
			press(m, "down")
			return m
		},
		"service": func(t *testing.T) *model {
			m, _ := serviceModel(t, daemon.Status{Installed: true, Running: true, PID: 4242, Linger: true})
			return m
		},
		"exception": func(t *testing.T) *model {
			m := codeModel(t, inventedFiles)
			openCode(m, tabCheck)
			o, _ := m.marked()
			if _, err := code.AddException(context.Background(), m.store, o.Project, "main.go", "lines-code", "2", "sample"); err != nil {
				t.Fatal(err)
			}
			m.reloadCode()
			m.refresh()
			return m
		},
	}
	for place, build := range places {
		for name, key := range keys {
			t.Run(place+" "+name, func(t *testing.T) {
				m := build(t)
				settle(m, upd(m, key))
				if m.projects.dialog == nil {
					t.Fatalf("no question:\n%s", screen(m))
				}
			})
		}
	}
}

// A question ignores the key that opened it for a moment, so a double tap answers nothing. The keys as they ship
// answer no question; the table here binds one that does.
func TestADoubleTapOfTheKeyThatAskedDoesNotConfirm(t *testing.T) {
	m := newTestModel(t)
	table := keyTable()
	i := slices.IndexFunc(table, func(a kit.Action) bool { return a.ID == actRemove })
	table[i].DefaultKeys = []string{"y"}
	keys, err := kit.NewKeymap(table, m.charset)
	if err != nil {
		t.Fatal(err)
	}
	m.keys = keys
	if err := m.rebuildText(); err != nil {
		t.Fatal(err)
	}
	addDir(t, m, "shop", nil)
	m.reloadProjects()
	m.zone = kit.ZoneRows
	m.refresh()
	press(m, "y")
	press(m, "y")
	if m.projects.dialog == nil {
		t.Fatalf("the second tap confirmed:\n%s", screen(m))
	}
	pass(m, time.Second)
	press(m, "y")
	if m.projects.dialog != nil || strings.Contains(screen(m), "shop") {
		t.Fatalf("the key does not confirm once it was quiet:\n%s", screen(m))
	}
}

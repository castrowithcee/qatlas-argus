package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

func TestAFailureStaysInTheMessagesAfterItsToastAndASuccessDoesNot(t *testing.T) {
	m := newTestModel(t)
	m.say(kit.MessageResult, "saved the settings")
	m.say(kit.MessageWarning, "not possible on this page")
	m.fail(errors.New("database is locked"))
	pass(m, time.Minute)
	m.Update(testsTickMsg{})
	if m.toast.Active(m.now()) {
		t.Fatal("the toast still stands")
	}
	wantScreen(t, m, "1 message")
	clickMark(t, m, "1 message")
	wantScreen(t, m, "database is locked")
	for _, not := range []string{"saved the settings", "not possible on this page"} {
		if strings.Contains(screen(m), not) {
			t.Errorf("%q is among the messages:\n%s", not, screen(m))
		}
	}
}

func TestARepeatOfARefusalAtAFieldIsNoMessage(t *testing.T) {
	m := newTestModel(t)
	m.flash(kit.MessageError, "too long")
	if n := len(m.inbox.Entries()); n != 0 {
		t.Errorf("%d messages", n)
	}
}

func TestTheHeaderShowsTheRunningVersion(t *testing.T) {
	m := newTestModel(t)
	m.upd.updater = offlineUpdater(t, "v9.8.7")
	m.refresh()
	if h := headerLine(m); h != "◆ qargus  v9.8.7" {
		t.Errorf("header %q", h)
	}
}

package tui

import (
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// messagesScreen is the screen ID of the window of the messages.
const messagesScreen = "messages"

// keep puts a warning or a failure among the messages, the newest first. The same text is one message.
func (m *model) keep(kind kit.MessageKind, text string) {
	title, details, _ := strings.Cut(strings.TrimSpace(text), "\n")
	// Put only refuses an empty title, and then there is nothing to keep.
	_ = m.inbox.Put(kit.InboxEntry{ID: text, Kind: kind, Title: title, Details: details, Time: m.now()})
}

// openMessages opens the window of the messages.
func (m *model) openMessages() {
	v, err := kit.NewInboxView(&m.inbox, kit.InboxViewSpec{CloseOutside: true, Keys: kit.InboxKeys{
		Back: actBack, Up: actUp, Down: actDown, Enter: actEnter, Remove: actRemove, RemoveAll: actRemoveAll,
		PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast}}, m.keys.Page(messagesScreen), m.text)
	if err != nil {
		m.fail(err)
		return
	}
	m.windows.Open(v, nil).Screen(messagesScreen)
}

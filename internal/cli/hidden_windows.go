package cli

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

var peekConsoleInput = windows.NewLazySystemDLL("kernel32.dll").NewProc("PeekConsoleInputW")

// inputRecord is INPUT_RECORD read as a KEY_EVENT_RECORD.
type inputRecord struct {
	eventType uint16
	_         uint16
	keyDown   int32
	repeat    uint16
	key, scan uint16
	char      uint16
	state     uint32
}

const keyEvent = 1

// readHidden reads one line without echo, after prompt, and reports whether more input was waiting, which it
// discards.
func readHidden(fd int, prompt func()) (secret []byte, more bool, err error) {
	h := windows.Handle(fd)
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return nil, false, err
	}
	quiet := mode&^(windows.ENABLE_ECHO_INPUT|windows.ENABLE_LINE_INPUT) | windows.ENABLE_PROCESSED_INPUT
	if err := windows.SetConsoleMode(h, quiet); err != nil {
		return nil, false, err
	}
	defer func() { err = errors.Join(err, windows.SetConsoleMode(h, mode)) }()
	prompt()
	if secret, err = term.ReadPassword(fd); err != nil {
		return secret, false, err
	}
	for end := time.Now().Add(pasteLimit); time.Now().Before(end); {
		time.Sleep(pasteQuiet)
		if !textWaiting(h) {
			break
		}
		more = true
		_ = windows.FlushConsoleInputBuffer(h)
	}
	return secret, more, nil
}

// textWaiting reports whether a pressed key with a character waits. Releases of keys, such as that of the enter key,
// and the line feed of a pasted line ending do not count.
func textWaiting(h windows.Handle) bool {
	var n uint32
	if windows.GetNumberOfConsoleInputEvents(h, &n) != nil || n == 0 {
		return false
	}
	records := make([]inputRecord, n)
	defer clear(records)
	var read uint32
	ok, _, _ := peekConsoleInput.Call(uintptr(h), uintptr(unsafe.Pointer(&records[0])), uintptr(n),
		uintptr(unsafe.Pointer(&read)))
	if ok == 0 {
		return false
	}
	for _, r := range records[:min(read, n)] {
		if r.eventType == keyEvent && r.keyDown != 0 && r.char != 0 && r.char != '\n' {
			return true
		}
	}
	return false
}

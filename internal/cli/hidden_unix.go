//go:build unix

package cli

import (
	"errors"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// readHidden reads one line without echo, after prompt, and reports whether more input was waiting, which it
// discards. Echo and line editing stay off until that is done, so nothing of it is shown, also without a newline.
func readHidden(fd int, prompt func()) (secret []byte, more bool, err error) {
	old, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return nil, false, err
	}
	quiet := *old
	quiet.Lflag &^= unix.ECHO | unix.ICANON
	// A read returns after a tenth of a second without input.
	quiet.Cc[unix.VMIN], quiet.Cc[unix.VTIME] = 0, uint8(pasteQuiet/(100*time.Millisecond))
	if err := unix.IoctlSetTermios(fd, setTermios, &quiet); err != nil {
		return nil, false, err
	}
	defer func() { err = errors.Join(err, unix.IoctlSetTermios(fd, setTermios, old)) }()
	prompt()
	if secret, err = term.ReadPassword(fd); err != nil {
		return secret, false, err
	}
	return secret, drain(fd), nil
}

// drain discards the waiting input and reports whether there was any.
func drain(fd int) (more bool) {
	buf := make([]byte, 4096)
	defer clear(buf)
	for end := time.Now().Add(pasteLimit); time.Now().Before(end); {
		n, err := unix.Read(fd, buf)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if n <= 0 {
			break
		}
		more = true
	}
	if more {
		// What is still on its way after the limit.
		_ = flushInput(fd)
	}
	return more
}

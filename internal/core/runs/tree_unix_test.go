//go:build !windows

package runs

import (
	"errors"
	"syscall"
)

// gone reports whether the process has ended and was reaped.
func gone(pid int) bool { return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }

//go:build !windows

package provision

import (
	"os/exec"
	"syscall"
)

// detach takes the terminal of this process away from cmd, so that nothing it starts can wait for an answer there.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

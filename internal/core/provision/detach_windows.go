package provision

import "os/exec"

// detach does nothing: winget is told not to ask.
func detach(*exec.Cmd) {}
